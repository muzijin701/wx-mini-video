# Run the Windows Main Program as Current User and Elevate Only Certificate Operations

[简体中文](0009-user-scoped-windows-runtime.md)

Status: Confirmed (2026-10-25). Amends [ADR 0004](0004-windows-terminal-startup.en.md). The Windows Terminal relaunch boundary was further amended by [ADR 0016](0016-windows-terminal-reuse.en.md) (2026-12-02).

## Context

[ADR 0004](0004-windows-terminal-startup.en.md) elevated the entire process via UAC at startup before launching an elevated Windows Terminal. This worked on machines where the signed-in user is already an administrator (same-account UAC consent): `HKCU` stays identical, so the system proxy, user certificate, and WeChat share one user context.

However, on machines where a standard user runs WeChat and enters a separate administrator account's credentials at the UAC prompt, the elevated process runs under the administrator account:

- System proxy settings are written to the administrator's `HKCU`, so WeChat running under the standard user never routes through the proxy;
- Even if the certificate installs into the Local Machine root store, no traffic reaches the proxy;
- The administrator account's `HKCU` might lack `ProxyEnable`, which older read logic misclassified as a fatal error.

After confirming this scenario, the user requested removing whole-process elevation.

## Decision

- Always run the Windows main program as the current user. `PrepareConsole` only handles Windows Terminal selection and no longer requests UAC; reading, enabling, disabling, and restoring the system proxy operate on the current user's `HKCU`.
- Keep installing the root CA into the Windows Local Machine root trust store to preserve the existing trust model without broadening or narrowing it. When installing the root CA or cleaning up the legacy shared root CA, launch **an elevated child instance of this executable** on demand via `ShellExecuteExW` (`runas`) with `SEE_MASK_NOCLOSEPROCESS`, capturing and closing the process handle properly.
- Identify elevated helper runs via `--wx-mini-video-install-cert=<base64>` or `--wx-mini-video-remove-legacy-root`, handled by `certificate.RunHelper` before the TUI starts. Passing certificate bytes as base64 avoids cross-account temp-directory permission issues.
- After UAC approval, the parent waits up to 2 minutes for the helper to exit, inspects its exit code, and verifies actual certificate store state (new certificate present or legacy certificate removed) rather than trusting the exit code alone. Non-zero exit or mismatched store state errors immediately without polling until timeout; UAC cancellation produces a dedicated prompt. The 2-minute cap excludes time waiting on the UAC prompt itself.
- Helper failures display the exact error via a system dialog while the parent retains the exit code and final state error. If a legacy certificate is already absent from one store but verification confirms all legacy entries are gone, no failure dialog is shown.
- Keep private key location and ACLs unchanged: private keys stay in the current user's restricted directory, while the elevated helper receives only the public certificate to install into the machine trust store.
- macOS behavior stays unchanged: the TUI runs unprivileged and triggers OS authorization prompts for proxy/trust actions.

## Alternatives Considered

- **Install root CA into `CurrentUser\Root` (no UAC at all)**: Minimal change and elevation-free, but unverified whether desktop WeChat trusts `CurrentUser\Root`; rejected to avoid mistaking "installed" for "trusted by WeChat."
- **Keep whole-process elevation and impersonate the original user**: Requires editing another user's `HKCU` via SID/credentials or hive loading, adding complexity and proxy-restoration risk. Rejected.
- **Require running under the same administrator account as WeChat**: Locks out standard users instead of fixing the root cause. Rejected.

## Consequences

- Standard users with a separate administrator account can run the tool normally: the proxy applies to WeChat's user session, and UAC appears only during initial certificate installation or legacy cleanup.
- Same-account administrators continue working, needing UAC only once for initial certificate setup.
- Elevated helpers need no visible console, report concrete errors via system dialogs, and notify the parent promptly via process handles; true timeouts explicitly warn that the helper may still be running.
- Automated tests cover startup orchestration (Terminal-only safe relaunch), helper argument parsing, legacy removal dispatch, real non-elevated child success/failure/timeout paths, simulated UAC cancellation, and final store checks. Real UAC prompts, error dialogs, standard-user sessions, and WeChat traffic still require manual acceptance on target machines.
- Windows docs and `AGENTS.md` replace "requests admin privileges on startup" with "requests elevation only for certificate install/cleanup."
