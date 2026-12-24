# Pre-release audit results

Baseline: `f5396ab`. The items below track the review of the first stable version. They do not announce a release.

## Reproduced and fixed defects

| Item | Expected behavior | Regression evidence |
|---|---|---|
| 1.1 | Count both read and write operation names regardless of case. | `TestDockerBlockOperationCase` uses synthetic API replies. Validate actual deltas on the new server. |
| 1.2 | Retain a live process with an empty Linux comm as `unnamed`. | `TestEmptyProcessNameInSnapshot` checks the list and frame encoding. |
| 1.3 | Separate new keys from an unterminated line. Only a complete, active matching entry prevents insertion. | `TestAddViewingKey` covers empty files, CRLF, duplicate and commented entries. |
| 1.4 | Allow rotation during systemd activation and preserve startup intent on rollback. | `TestTelegramRotationDuringStartup` uses a fake service controller. No live token is required. |
| 2.1 | Preserve malformed incident JSON privately and report recovery from empty state. Fail on I/O errors. | `TestAlertReadiness` covers invalid, partially decodable and null JSON. |
| 2.2 | Avoid toggling near 10% full memory pressure. | `TestMemoryPressureHysteresis` verifies recovery below 5% and unavailable readings. |
| 2.3 | Warn once about missing or malformed memory PSI during setup and startup. | `TestAlertMemoryPSIWarning` checks startup and repeated sampling with missing, invalid and zero readings. |
| 2.4 | Allow a failed first install to be repeated with a different name. | `TestRollbackFirstUnit` protects replaced or edited files. A Debian test with a failing service precondition left no new unit after rollback. The second installation succeeded under a different name. |
| 2.5 | Defer user creation until SSH reload succeeds and preserve concurrent edits. | `TestSetupSSHRetry` and an injected Debian SSH reload failure. The original configuration was restored and enrollment succeeded on retry. `TestSetupSSHRechecksCreatedViewer` and a Debian group-specific policy conflict confirmed that the account stays disabled without a key until the conflict is resolved. |
| 2.6 | Limit each key to four streams, with 16 total. Legacy policies share four. | `TestViewerSessionLimit`, `TestViewerPolicyCompatibility` and four live SSH sessions on Debian. A fifth failed, another key succeeded and the first key could reconnect after a slot was released. |

## Hardening and verification

| Item | Disposition | Evidence and limits |
|---|---|---|
| 3.1 | Migrated exact previous templates. Restricted devices, namespaces, personality and tasks. | `TestUnitSandbox`, `TestUnitMigration`, `TestAlertUnitRollback`. Debian reported all four collector settings and exposed other processes. The previous binary and unit served snapshots after a forced rollback. Telegram activation uses a test double. Defer CPU, memory and additional syscall limits pending workload and compatibility measurements. |
| 3.2 | Added local checks. The project requires local execution, so there is no GitHub Actions workflow or repository token. | `TestTelegramBeforeInstall` reproduced the missing directory under root with coverage. The child now writes coverage inside its temporary chroot. Run both verification modes in [readiness](readiness.md). |
| 3.3 | Added lifecycle, authorization, exporter and SSH launch coverage. | `TestSSHSession`, `TestCanceledSessionLeavesNoFiles`, `TestViewerSlotLifetime` and the installer cases above. Verified enrollment, key revocation, retries and SSH on Debian. See the coverage record below. |
| 3.4 | Ignore root-level Go executables and transient bundle directories. | `git check-ignore` before and after the change. Source packages remain visible. The bundle directory is staging space for the build script. The separately authored local packaging smoke test is tracked. |
| 3.5 | Build an explicit unsupported-platform entry point outside Linux. | `TestUnsupportedInstaller` checks the native build and nonzero exit on macOS. No native Windows run. |
| 3.6 | Correct diagnostic style and the error variable name. Use current terminal test APIs. | Staticcheck on Linux, macOS and Windows targets plus terminal rendering tests. |

## Coverage record

Debian 12 ARM64, root, Go 1.27.5, static test binaries with OpenSSH available. All ten packages ran without skips. The figures measure statements executed inside the reporting test process. They exclude separate child processes and the manual VM scenarios. Alpine omits the SSH agent restart test when OpenSSH is unavailable.

| Package | Coverage |
|---|---:|
| access | 67.9% |
| collector | 30.6% |
| exporter | 52.8% |
| health | 96.5% |
| installer | 40.9% |
| observe | 66.1% |
| protocol | 74.7% |
| pulsar | 16.8% |
| stream | 85.7% |
| terminal | 91.3% |

Client command orchestration and the collector entry point still have relatively little direct coverage. The complete interactive Windows path, live Docker and Telegram acceptance, performance trials and soak remain open. See [release readiness](readiness.md).
