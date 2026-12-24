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
			var effective strings.Builder
			for _, line := range strings.Split(policy, "\n") {
				if strings.HasPrefix(line, "    ") {
					k, v, _ := strings.Cut(strings.TrimSpace(line), " ")
					effective.WriteString(strings.ToLower(k) + " " + v + "\n")
				}
			}
			put(filepath.Join(dir, "sshd"), "#!/bin/sh\nif [ \"$1\" = -T ]; then printf '%s' '"+effective.String()+"'; fi\n", 0700)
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
