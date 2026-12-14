# Signed updates

Checks are manual. The first build with a trusted public key must be installed
manually. Only a newer release with matching update assets can then offer
**Download and install**. Windows requires a native Setup installation, not a
portable ZIP. On macOS, move the native app off the DMG into a writable location.
MyGo needs write access next to the app bundle or Windows installation folder.

## One-time release setup

1. On a trusted machine run `go run ./cmd/signupdate keygen` once. It prints
   the public key and creates `yohaku-update.key` (private, base64, 0600).
   Keep a secure backup outside the checkout. Never paste this file into chat,
   commit it, or upload it as an artifact.
2. In `topit/yohaku` Actions settings, put the file contents in the **secret**
   `YOHAKU_UPDATE_PRIVATE_KEY` and the printed value in the **variable**
   `YOHAKU_UPDATE_PUBLIC_KEY`. Restrict release tags to trusted maintainers.
   Use the same pair across releases. A lost key requires a manual reinstall.
3. Publish via the existing version-tag workflow. Local builds without the public
   variable remain manual-only. A missing key or mismatched pair fails the
   release. Check for four pairs of `*-update.json` and `*-update.tar.gz` in
   addition to the normal installers and ZIPs. These are updater inputs, not
   manual installers. Keep `Preview` in `version.go` aligned with the workflow.

The application verifies the Ed25519 signature of the manifest, including the
version, channel, platform-specific archive name, size and archive signature.
MyGo verifies the signed SHA-256 digest before extraction. This is independent
of `SHA256SUMS` and does not replace Apple notarization or Windows Authenticode.

## Before broad distribution

Exercise two successive builds on each native architecture with a disposable
library. Cancel a download, try a damaged archive and a failed save, then test
both restart choices. Confirm the latest edit and `-data-dir` survive, and on
Windows confirm the Setup entry, shortcut and uninstall still work. MyGo swaps
the Windows payload in place and stages the Mac bundle until process exit.
Restart clears undo history. There is no automatic rollback for a new version
that fails to launch. Keep the previous installer and a backup of the library.
