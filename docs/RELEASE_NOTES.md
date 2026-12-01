# Yohaku 0.1.4 preview

Yohaku is a lightweight, local-first scratchpad built with Go and MyGo Native UI.
This preview upgrades MyGo to v0.10.0 and adds macOS DMGs and Windows Setup
installers alongside the ZIPs. Window controls align with the settings gear on
Windows, and the caret indicator stays clear of the scrollbar thumb.

Language-aware comment shortcuts from 0.1.3 are still available:

- **⌘/** toggles line comments on the current line or selected lines. A
  selection across blocks uses each block's language and skips dividers.
- **⌥⇧A** toggles a block comment around selected text in a single block,
  matching the VS Code macOS shortcut. Press it again to remove the delimiters.
- Both commands skip languages that lack the requested comment syntax and can
  be undone in one step with **⌘Z**.

## Download and install

- **Apple Silicon:** `macos-arm64.dmg` or `macos-arm64.zip`.
- **Intel Mac:** `macos-amd64.dmg` or `macos-amd64.zip`.
- **Windows x64:** `windows-amd64-setup.exe` or `windows-amd64.zip`.
- **Windows on Arm:** `windows-arm64-setup.exe` or `windows-arm64.zip`.
- `SHA256SUMS` contains checksums for all eight packages.

Quit an older Yohaku with **⌘Q**, open the DMG and drag `Yohaku.app` to
Applications. For the ZIP, extract it and move the app to Applications yourself.
The red window button only hides the editor; it does not quit.

These builds are **ad-hoc signed, not Developer ID signed or notarized**.
macOS may block the first launch. After verifying the download's origin, use
System Settings → Privacy & Security → Open Anyway if macOS offers it.
Do not disable Gatekeeper globally. There is no automatic updater.

On Windows, verify the package and close any running Yohaku before running
Setup. It installs for the current user and adds a Start menu shortcut.
Uninstalling from Settings → Apps keeps drafts and settings in `%APPDATA%\Yohaku`.
For the ZIP, extract it and run `Yohaku/Yohaku.exe` instead. Both Windows packages
are unsigned and SmartScreen may warn or block them. Use Ctrl instead of Command.
Closing the window saves and closes rather than hiding the app in the Dock.

## Preview limitations

- Back up important notes before upgrading. Autosave is not a substitute for a backup.
- Interactive acceptance has focused on Apple Silicon macOS; Intel builds have CI
  tests, not equivalent manual UI/IME coverage. Windows packages are cross-built;
  native Windows launch, IME, shortcuts, clipboard and save/reopen remain to be checked.
  No Linux packages ship.
- Text blocks and image & text notes remain separate editor types.
- Edits that damage a block delimiter are rejected as a whole.
- Plugins run trusted local code in-process; this is not an OS security sandbox.
- Undo history survives hiding and tab changes, but not an application restart.

See the English and Chinese READMEs for storage, recovery, build instructions,
measured performance limits and third-party acknowledgments.
