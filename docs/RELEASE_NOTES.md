# Yohaku 0.1.8 preview · 余白预览版

Yohaku is a lightweight, local-first scratchpad built with Go and MyGo Native UI.

## What's new

- Typing in a neighboring block no longer clears Math results across the note.
  Editing a formula starts recalculation immediately, including variables and `prev`.
- Choose **File → Reopen Closed Tab** or right-click a tab to bring back the most
  recently closed note. Repeat with **⌘⇧T** (Windows: **Ctrl+Shift+T**).

On v0.1.7, use **Settings → Updates → Check for updates**. On v0.1.6 or earlier,
install v0.1.8 manually. Yohaku never checks in the background.

On supported Mac and Windows Setup installations, choose **Download and install**
for a newer signed release. You can cancel the download. Yohaku saves your notes
and verifies the update before replacing files. Restart now or keep writing and
use the update next time. Windows ZIP copies still update manually.

## 本次更新

- 在相邻块输入时，其他 Math 块的结果不再一起消失。修改算式后立即重算，变量和 `prev` 会跟着更新。
- 在「文件」菜单或标签右键菜单中选择「重新打开关闭的标签」，即可找回最近关闭的笔记。
  连按 **⌘⇧T**（Windows：**Ctrl+Shift+T**）可按关闭顺序从近到远逐个恢复。

v0.1.7 用户可在「设置 → 更新」中点击「检查更新」。v0.1.6 及更早版本请手动安装 v0.1.8。
余白不会在后台检查。

支持应用内更新的 Mac 和 Windows 安装版可点击「下载并安装」，下载中可以取消。
余白会先保存笔记并验证更新签名，保存或验证失败就停止安装。更新就绪后可立即重启，
也可继续写作，下次启动时生效。重启会清空撤销历史，请提前备份重要笔记。

Mac 请按 ⌘Q 退出旧版，从 DMG 将余白拖入「应用程序」。Windows 请退出后运行对应架构的
Setup，ZIP 便携版仍需手动更新。Mac 版本未经公证，Windows 版本未做系统代码签名，
系统可能提示风险。请勿手动安装 `*-update.tar.gz` 或 `*-update.json`。

## Download and install

- **Apple Silicon:** `macos-arm64.dmg` or `macos-arm64.zip`.
- **Intel Mac:** `macos-amd64.dmg` or `macos-amd64.zip`.
- **Windows x64:** `windows-amd64-setup.exe` or `windows-amd64.zip`.
- **Windows on Arm:** `windows-arm64-setup.exe` or `windows-arm64.zip`.
- `SHA256SUMS` covers all release files. The updater uses `*-update.json` and
  `*-update.tar.gz` internally. Do not install these files manually.

Quit an older Yohaku with **⌘Q**, open the DMG and drag `Yohaku.app` to
Applications. For the ZIP, extract it and move the app to Applications yourself.
The red window button only hides the editor; it does not quit.

These builds are **ad-hoc signed, not Developer ID signed or notarized**.
macOS may block the first launch. After verifying the download's origin, use
System Settings → Privacy & Security → Open Anyway if macOS offers it.
Do not disable Gatekeeper globally.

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
