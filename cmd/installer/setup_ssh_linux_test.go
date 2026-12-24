package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSetupSSHRetry(t *testing.T) {
	for _, failure := range []string{"reload", "useradd", "config-edited", "backup-edited", "existing-backup"} {
		t.Run(failure, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("PATH", dir)
			t.Setenv("QA", dir)
			t.Setenv("FAILURE", failure)
			paths := sshFiles{filepath.Join(dir, "sshd_config"), filepath.Join(dir, "backup")}
			original := []byte("# original\n")
			put := func(path, content string, mode os.FileMode) {
				t.Helper()
				if err := os.WriteFile(path, []byte(content), mode); err != nil {
					t.Fatal(err)
				}
			}
			assertContent := func(path, want string) {
				t.Helper()
				got, err := os.ReadFile(path)
				if err != nil || string(got) != want {
					t.Errorf("%s contents differ from expected: %v", filepath.Base(path), err)
				}
			}
			put(paths.path, string(original), 0644)
			if failure == "existing-backup" {
				put(paths.backup, "previous", 0600)
			}
			fakeSSHPolicy(t, dir, policy)
			put(filepath.Join(dir, "useradd"), `#!/bin/sh
[ "$FAILURE" != useradd ] || exit 1
[ ! -e "$QA/account" ] || exit 1
echo created > "$QA/account"
`, 0700)
			put(filepath.Join(dir, "systemctl"), `#!/bin/sh
if [ -e "$QA/reloaded" ]; then exit 0; fi
echo attempted > "$QA/reloaded"
case "$FAILURE" in
 reload) exit 1 ;;
 config-edited) echo changed > "$QA/sshd_config"; exit 1 ;;
 backup-edited) echo changed > "$QA/backup"; exit 1 ;;
esac
exit 0
`, 0700)
			if err := paths.setup(original, "ssh.service", 0644); err == nil {
				t.Fatal("failed setup reported success")
			}
			if exists(filepath.Join(dir, "account")) {
				t.Error("account created before SSH policy was active")
			}
			if failure == "config-edited" {
				assertContent(paths.path, "changed\n")
				assertContent(paths.backup, string(original))
				return
			}
			assertContent(paths.path, string(original))
			if failure == "backup-edited" {
				assertContent(paths.backup, "changed\n")
				return
			}
			if failure == "existing-backup" {
				assertContent(paths.backup, "previous")
				return
			}
			if exists(paths.backup) {
				t.Error("backup blocks retry")
			}
			t.Setenv("FAILURE", "")
			if err := paths.setup(original, "ssh.service", 0644); err != nil {
				t.Fatal("retry failed", err)
			}
			assertContent(paths.path, string(original)+policy)
			assertContent(paths.backup, string(original))
			assertContent(filepath.Join(dir, "account"), "created\n")
		})
	}
}

func TestViewerPolicyCompatibility(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	for _, block := range []string{legacyPolicy, policy} {
		if installedPolicy([]byte("# server\n"+block)) != block {
			t.Fatal("managed block rejected")
		}
		if installedPolicy([]byte(strings.Replace(block, "PermitTTY no", "PermitTTY yes", 1))) != "" {
			t.Fatal("edited block accepted")
		}
		fakeSSHPolicy(t, dir, block)
		if err := verifyPolicy("config", block); err != nil {
			t.Fatal(err)
		}
		if block == legacyPolicy && verifyPolicy("config", policy) == nil {
			t.Fatal("missing auth info accepted for new policy")
		}
		fakeSSHPolicy(t, dir, strings.Replace(block, "DisableForwarding yes", "DisableForwarding no", 1))
		if verifyPolicy("config", block) == nil {
			t.Fatal("forwarding enabled")
		}
	}
}

func fakeSSHPolicy(t *testing.T, dir, block string) {
	t.Helper()
	var effective strings.Builder
	for _, line := range strings.Split(block, "\n") {
		if strings.HasPrefix(line, "    ") {
			key, value, _ := strings.Cut(strings.TrimSpace(line), " ")
			effective.WriteString(strings.ToLower(key) + " " + value + "\n")
		}
	}
	script := "#!/bin/sh\nif [ \"$1\" = -T ]; then printf '%s' '" + effective.String() + "'; fi\n"
	if err := os.WriteFile(filepath.Join(dir, "sshd"), []byte(script), 0700); err != nil {
		t.Fatal(err)
	}
}

func TestSetupSSHRechecksCreatedViewer(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("PATH", dir)
	t.Setenv("QA", dir)
	paths := sshFiles{filepath.Join(dir, "sshd_config"), filepath.Join(dir, "backup")}
	original := []byte("# original\n")
	if err := os.WriteFile(paths.path, original, 0644); err != nil {
		t.Fatal(err)
	}
	fakeSSHPolicy(t, dir, policy)
	files := []struct{ name, script string }{
		{"systemctl", "exit 0"},
		{"useradd", `printf '%s\n' "$@" > "$QA/account"
printf '%s\n' '#!/bin/sh' 'echo "authenticationmethods any"' > "$QA/sshd"`},
	}
	for _, f := range files {
		if err := os.WriteFile(filepath.Join(dir, f.name), []byte("#!/bin/sh\n"+f.script+"\n"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	err := paths.setup(original, "ssh.service", 0644)
	if err == nil || !strings.Contains(err.Error(), "AuthenticationMethods") {
		t.Fatalf("expected changed effective policy to block enrollment, got %v", err)
	}
	args, err := os.ReadFile(filepath.Join(dir, "account"))
	if err != nil || !strings.Contains(string(args), "--shell\n/usr/sbin/nologin\n") {
		t.Fatal("viewer must remain disabled", err)
	}
	active, err := os.ReadFile(paths.path)
	if err != nil || installedPolicy(active) != policy {
		t.Fatal("expected managed policy for retry", err)
	}
	saved, err := os.ReadFile(paths.backup)
	if err != nil || string(saved) != string(original) {
		t.Fatal("expected original backup", err)
	}
}
