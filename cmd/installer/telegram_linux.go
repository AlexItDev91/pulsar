package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/AlexItDev91/pulsar/internal/health"
	"golang.org/x/term"
)

const (
	alertService = "pulsar-alerts.service"
	alertPath    = "/etc/systemd/system/" + alertService
	tokenPath    = config + "/telegram.json"
	alertUnit    = `[Unit]
Description=Pulsar host health alerts
After=network.target

[Service]
Type=notify
TimeoutStartSec=15
DynamicUser=yes
StateDirectory=pulsar-alerts
StateDirectoryMode=0700
LoadCredential=telegram:/etc/pulsar/telegram.json
ExecStart=/opt/pulsar/current/installer alerts
Restart=on-failure
RestartSec=30
NoNewPrivileges=yes
ProtectSystem=strict
ProtectHome=yes
PrivateTmp=yes
ProtectKernelTunables=yes
ProtectKernelModules=yes
ProtectControlGroups=yes
RestrictAddressFamilies=AF_UNIX AF_INET AF_INET6
CapabilityBoundingSet=
UMask=0077
LimitCORE=0

[Install]
WantedBy=multi-user.target
`
)

func runningInstaller(path string) bool {
	self, err := os.Stat("/proc/self/exe")
	if err != nil {
		return false
	}
	installed, err := os.Stat(path)
	return err == nil && os.SameFile(self, installed)
}

func configureTelegram() error {
	if len(os.Args) != 2 || !term.IsTerminal(int(os.Stdin.Fd())) {
		return errors.New("run installer telegram interactively without arguments")
	}
	if err := validateDirectory(root); os.IsNotExist(err) {
		return errors.New("install Pulsar first")
	} else if err != nil {
		return err
	}
	if marker := readCounter(root + "/.managed"); marker != "pulsar-v1" || !exists(root+"/current/installer") {
		return errors.New("install Pulsar first")
	}
	if !runningInstaller(root + "/current/installer") {
		return errors.New("run /opt/pulsar/current/installer telegram from the installed release")
	}
	if err := ensureDirectory(config); err != nil {
		return err
	}
	previous, err := os.ReadFile(alertPath)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if exists(alertPath) {
		if string(previous) != alertUnit {
			return errors.New("unmanaged alerts unit")
		}
	} else if exists(tokenPath) || exec.Command("systemctl", "cat", alertService).Run() == nil || exists("/var/lib/pulsar-alerts") {
		return errors.New("existing alerts configuration or service")
	}
	old, err := os.ReadFile(tokenPath)
	if err != nil && !os.IsNotExist(err) {
		return err
	}
	if exists(tokenPath) && len(old) == 0 {
		return errors.New("invalid existing configuration")
	}
	v, err := exec.Command("systemctl", "--version").Output()
	var major int
	if _, e := fmt.Sscanf(string(v), "systemd %d", &major); err != nil || e != nil || major < 247 {
		return errors.New("Telegram requires systemd 247 or newer")
	}
	host, err := os.Hostname()
	if err != nil {
		return err
	}
	warnMissingMemoryPSI()
	var bot health.Telegram
	fmt.Println("Create a bot with @BotFather and grant it permission to post in your channel.")
	fmt.Print("Channel ID (-100...) or @channel: ")
	if _, err = fmt.Scanln(&bot.Chat); err != nil {
		return errors.New("channel required")
	}
	fmt.Print("Bot token (hidden): ")
	secret, err := term.ReadPassword(int(os.Stdin.Fd()))
	fmt.Println()
	if err != nil {
		return errors.New("cannot read bot token")
	}
	bot.Token = strings.TrimSpace(string(secret))
	if !bot.Valid() {
		return errors.New("invalid token or channel format")
	}
	fmt.Printf("Send a test with hostname %s to %s? Type TEST: ", host, bot.Chat)
	var answer string
	if _, err = fmt.Scanln(&answer); err != nil || answer != "TEST" {
		return errors.New("setup canceled")
	}
	if err = bot.Send(context.Background(), "Pulsar · "+host+" · Telegram delivery test"); err != nil {
		return err
	}
	fmt.Print("Verify the test in your channel. Type ENABLE to activate alerts: ")
	if _, err = fmt.Scanln(&answer); err != nil || answer != "ENABLE" {
		return errors.New("setup canceled")
	}
	data, err := json.Marshal(bot)
	if err != nil {
		return err
	}
	if err = activateAlertsUnit(alertPath, tokenPath, data, old); err != nil {
		return err
	}
	fmt.Println("Telegram alerts enabled. Check systemctl status pulsar-alerts.")
	return nil
}

func alertStatus(query, yes, no string) (bool, error) {
	out, err := exec.Command("systemctl", query, alertService).Output()
	status := strings.TrimSpace(string(out))
	// systemctl exits with 3 while a service is still trying to start.
	if query == "is-active" && status == "activating" {
		exit, ok := err.(*exec.ExitError)
		if err == nil || ok && exit.ExitCode() == 3 {
			return true, nil
		}
	}
	if status == yes && err == nil {
		return true, nil
	}
	if status == no || query == "is-active" && status == "failed" {
		return false, nil
	}
	return false, fmt.Errorf("cannot determine prior alerts state with systemctl %s", query)
}

func activateTelegram(path string, data, old []byte) error {
	if err := command("systemctl", "daemon-reload"); err != nil {
		return err
	}
	active, err := alertStatus("is-active", "active", "inactive")
	if err != nil {
		return err
	}
	enabled, err := alertStatus("is-enabled", "enabled", "disabled")
	if err != nil {
		return err
	}
	if err = write(path, data, 0600); err != nil {
		return err
	}

	// Activate only after boot registration succeeds.
	if err = command("systemctl", "enable", alertService); err == nil {
		err = command("systemctl", "restart", alertService)
	}
	if err == nil {
		return nil
	}
	stopErr := command("systemctl", "stop", alertService)
	var restoreErr error
	if len(old) > 0 {
		restoreErr = write(path, old, 0600)
	} else {
		restoreErr = os.Remove(path)
	}
	err = errors.Join(err, stopErr, restoreErr)
	if !enabled || restoreErr != nil {
		err = errors.Join(err, command("systemctl", "disable", alertService))
	}
	if active && len(old) > 0 && restoreErr == nil && stopErr == nil {
		err = errors.Join(err, command("systemctl", "restart", alertService))
	}
	return err
}

func activateAlertsUnit(path, token string, data, old []byte) error {
	if err := write(path, []byte(alertUnit), 0644); err != nil {
		return err
	}
	return activateTelegram(token, data, old)
}
