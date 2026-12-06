# Generate a Per-User Local Root CA Certificate and Private Key by Default

[简体中文](0005-local-ca-lifecycle.md)

Status: Confirmed and implemented (2026-10-20); automated checks do not install or remove system certificates, and real desktop WeChat trust-chain verification still requires manual acceptance. Root CA and private key storage paths were amended by [ADR 0015](0015-two-dir-layout-config-json-and-bounded-logs.en.md) (2026-12-02): both **Portable Mode** and **Installed Mode** now store them in the active **Data Directory**, with a degraded warning on filesystems that do not support ACLs.

By default, before starting the proxy for the first time, the tool generates an independent local root CA certificate and private key for the current Windows user, saving and reusing them in a restricted user directory. Upgrading the program or moving the executable does not rotate the certificate; switching machines or Windows users generates and installs a new trusted CA. Compared to sharing a built-in certificate or copying private keys with a portable directory, this accepts the one-time re-trust cost on a new machine to prevent publishing or redistributing private keys. The Echo proxy remained unchanged at the time.

Explicitly configured `cert.file` and `cert.key` take precedence; otherwise the tool uses its own generated certificate pair and no longer borrows mitmproxy certificates automatically (other tools' certificates can still be configured explicitly). Incomplete configuration, invalid certificate/key material, or failure to save or install the certificate aborts proxy startup rather than silently falling back to another certificate.

During migration, the tool detects the legacy shared root CA, warns that removing it may affect other proxy tools relying on that certificate, and upon explicit user confirmation deletes only the exact thumbprint `D70CD039051F77C30673B8209FC15EFA650ED52C`—never bulk-deleting by subject name. If cancelled or deletion fails, the uncleaned warning persists without claiming the legacy trust risk is resolved; installing the new certificate does not automatically revoke trust for the old one.

This decision adds a private-key exception to the portable data layout in [ADR 0002](0002-portable-runtime-data.en.md): media and other runtime data stay in the original layout, while generated private keys are kept out of the portable download directory and are never committed to the repository, release archives, or logs.
