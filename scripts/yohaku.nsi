Unicode true
!include "MUI2.nsh"
!include "x64.nsh"

Name "Yohaku"
OutFile "${OUTPUT}"
InstallDir "$LOCALAPPDATA\Programs\Yohaku"
RequestExecutionLevel user
SetCompressor /SOLID lzma
SetDateSave off ; build staging timestamps are not part of the payload

VIProductVersion "${VERSION}.0"
VIAddVersionKey /LANG=1033 "ProductName" "Yohaku"
VIAddVersionKey /LANG=1033 "FileDescription" "Yohaku Setup (${ARCH})"
VIAddVersionKey /LANG=1033 "FileVersion" "${VERSION}"
VIAddVersionKey /LANG=1033 "LegalCopyright" "Yohaku contributors"

!define UNINSTALL_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\Yohaku"
!define MUI_ABORTWARNING
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "SimpChinese"

LangString WrongArchitecture ${LANG_ENGLISH} "Choose the Yohaku Setup matching your Windows architecture (x64 or ARM64)."
LangString WrongArchitecture ${LANG_SIMPCHINESE} "请选择与当前 Windows 架构匹配的余白安装包（x64 或 ARM64）。"
LangString UninstallBlocked ${LANG_ENGLISH} "Could not remove Yohaku.exe. Close Yohaku and try again."
LangString UninstallBlocked ${LANG_SIMPCHINESE} "无法删除 Yohaku.exe。请退出余白后重试。"

Function .onInit
    !if "${ARCH}" == "arm64"
        ${If} ${IsNativeARM64}
    !else
        ${If} ${IsNativeAMD64}
    !endif
        Return
    ${EndIf}
    MessageBox MB_ICONSTOP|MB_OK "$(WrongArchitecture)" /SD IDOK
    SetErrorLevel 1
    Abort
FunctionEnd

Section "Yohaku"
    SetOutPath "$INSTDIR"
    File /r "${PAYLOAD}/*"
    WriteUninstaller "$INSTDIR\Uninstall.exe"
    CreateShortCut "$SMPROGRAMS\Yohaku.lnk" "$INSTDIR\Yohaku.exe"
    WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayName" "Yohaku"
    WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayVersion" "${VERSION}"
    WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayIcon" "$INSTDIR\Yohaku.exe"
    WriteRegStr HKCU "${UNINSTALL_KEY}" "InstallLocation" "$INSTDIR"
    WriteRegStr HKCU "${UNINSTALL_KEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
    WriteRegDWORD HKCU "${UNINSTALL_KEY}" "NoModify" 1
    WriteRegDWORD HKCU "${UNINSTALL_KEY}" "NoRepair" 1
SectionEnd

Section "Uninstall"
    ; Leave %APPDATA%\Yohaku (drafts, settings and assets) untouched.
    ClearErrors
    Delete "$INSTDIR\Yohaku.exe"
    ${If} ${Errors}
        ; Keep the shortcut and uninstall entry if the executable is locked.
        MessageBox MB_ICONSTOP|MB_OK "$(UninstallBlocked)" /SD IDOK
        SetErrorLevel 1
        Abort
    ${EndIf}
    Delete "$SMPROGRAMS\Yohaku.lnk"
    Delete "$INSTDIR\.mygo-files"
    Delete "$INSTDIR\LICENSE"
    Delete "$INSTDIR\THIRD_PARTY_NOTICES.md"
    RMDir /r "$INSTDIR\licenses"
    Delete "$INSTDIR\Uninstall.exe"
    RMDir "$INSTDIR"
    DeleteRegKey HKCU "${UNINSTALL_KEY}"
SectionEnd
