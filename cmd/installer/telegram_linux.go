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
	if err = write(alertPath, []byte(alertUnit), 0644); err != nil {
		return err
	}
	if err = activateTelegram(tokenPath, data, old); err != nil {
		return err
	}
	fmt.Println("Telegram alerts enabled. Check systemctl status pulsar-alerts.")
	return nil
}

func activateTelegram(path string, data, old []byte) error {
	var err error
	if err = write(path, data, 0600); err != nil {
		return err
	}
	if err = command("systemctl", "daemon-reload"); err == nil {
		err = command("systemctl", "restart", alertService)
	}
	if err == nil {
		err = command("systemctl", "enable", alertService)
	}
	if err != nil {
		if len(old) > 0 {
			return errors.Join(err, write(path, old, 0600), command("systemctl", "restart", alertService))
		}
		return errors.Join(err, command("systemctl", "stop", alertService), os.Remove(path))
	}
	return nil
}
