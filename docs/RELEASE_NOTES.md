# Yohaku 0.1.6 preview

Yohaku is a lightweight, local-first scratchpad built with Go and MyGo Native UI.

## What's new

- In Math blocks, **Set line as variable** now places the name after a description,
  next to the calculation: `招商银行信用卡 x1 = 6,605.20`. Existing assignments
  at the start of a line still work.
- Paste a calculation into the same Math block and Yohaku gives conflicting
  variables new numbers. For example, copying `x1 = 10` and `x1 + 2` together
  produces `x2 = 10` and `x2 + 2` when `x2` is available. Each paste takes one
  undo step. Other blocks keep their own names.
- Press **Forward Delete** at the end of a block to remove the next block if
  it's empty. A block containing text or even a space stays protected.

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
