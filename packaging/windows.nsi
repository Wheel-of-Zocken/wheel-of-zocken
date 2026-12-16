Unicode true
Name "Zockrad"
OutFile "${OUTPUT}"
InstallDir "$LOCALAPPDATA\Programs\Zockrad"
RequestExecutionLevel user
Icon "mark.ico"
SetCompressor /SOLID lzma
Page instfiles
UninstPage uninstConfirm
UninstPage instfiles

Section
 SetOutPath "$INSTDIR"
 File /r "files\*.*"
 WriteUninstaller "$INSTDIR\Uninstall.exe"
 CreateShortcut "$SMPROGRAMS\Zockrad.lnk" "$INSTDIR\zockrad.exe"
 WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Zockrad" "DisplayName" "Zockrad"
 WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Zockrad" "DisplayVersion" "${VERSION}"
 WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Zockrad" "UninstallString" '"$INSTDIR\Uninstall.exe"'
SectionEnd

Section "Uninstall"
 Delete "$SMPROGRAMS\Zockrad.lnk"
 DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Zockrad"
 !include "files.nsh"
 Delete "$INSTDIR\Uninstall.exe"
 RMDir "$INSTDIR"
SectionEnd
