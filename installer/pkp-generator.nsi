; NSIS Installer Script — PKP Generator (Windows)
; Build from repo root: makensis installer/pkp-generator.nsi

Unicode True
!include "MUI2.nsh"

!define PRODUCT_NAME "PKP Generator"
!define PRODUCT_VERSION "1.5.0"
!define PRODUCT_PUBLISHER "Pengadilan Negeri Pagar Alam Kelas II"
!define PRODUCT_WEB_SITE "https://github.com/elzerl/pkp-generator-windows"
!define PRODUCT_EXE "PKP-Generator.exe"
!define PRODUCT_ICO "PKP-Generator.ico"
!define UNINSTALL_REG_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\PKPGenerator"

Name "${PRODUCT_NAME} ${PRODUCT_VERSION}"
OutFile "..\release\PKP-Generator-Setup.exe"
InstallDir "$LOCALAPPDATA\PKP Generator"
InstallDirRegKey HKCU "${UNINSTALL_REG_KEY}" "InstallLocation"
RequestExecutionLevel user
SetCompressor /SOLID lzma
ShowInstDetails show
ShowUnInstDetails show

; Modern UI configuration
!define MUI_ABORTWARNING
!define MUI_ICON "..\assets\app.ico"
!define MUI_UNICON "..\assets\app.ico"

; Welcome & Finish pages
!define MUI_WELCOMEPAGE_TITLE "Selamat Datang di Setup ${PRODUCT_NAME} v${PRODUCT_VERSION}"
!define MUI_WELCOMEPAGE_TEXT "Wizard ini akan memasang ${PRODUCT_NAME} di komputer Anda.$\r$\n$\r$\nFitur v${PRODUCT_VERSION}:$\r$\n• Multi-Profil Pegawai (kelola banyak user laporan dalam 1 aplikasi)$\r$\n• Backup Bulanan Otomatis & Vault Persisten (%APPDATA%\PKPGenerator\Backups)$\r$\n• Print Excel tinggi bebas multi-lembar + header otomatis berulang$\r$\n• Ikon aplikasi resmi Win32 & notifikasi update otomatis$\r$\n$\r$\nData laporan (pkp_data.json) dan Vault Backup tetap aman saat upgrade."

!define MUI_FINISHPAGE_RUN "$INSTDIR\${PRODUCT_EXE}"
!define MUI_FINISHPAGE_RUN_TEXT "Jalankan ${PRODUCT_NAME} sekarang"

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH

; Uninstaller pages
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "Indonesian"

; Version resource metadata
VIProductVersion "1.5.0.0"
VIAddVersionKey /LANG=${LANG_INDONESIAN} "ProductName" "${PRODUCT_NAME}"
VIAddVersionKey /LANG=${LANG_INDONESIAN} "CompanyName" "${PRODUCT_PUBLISHER}"
VIAddVersionKey /LANG=${LANG_INDONESIAN} "FileDescription" "Installer ${PRODUCT_NAME}"
VIAddVersionKey /LANG=${LANG_INDONESIAN} "FileVersion" "${PRODUCT_VERSION}.0"
VIAddVersionKey /LANG=${LANG_INDONESIAN} "ProductVersion" "${PRODUCT_VERSION}"

Section "Program Utama (Wajib)" SecMain
  SectionIn RO
  SetOutPath "$INSTDIR"

  ; Hentikan proses lama jika sedang berjalan agar upgrade menimpa file dengan bersih
  nsExec::Exec 'taskkill /F /IM ${PRODUCT_EXE}'
  Sleep 400

  File /oname=${PRODUCT_EXE} "..\release\PKP-Generator.exe"
  File /oname=${PRODUCT_ICO} "..\assets\app.ico"
  File "..\README.md"

  WriteUninstaller "$INSTDIR\Uninstall.exe"

  ; Shortcut Start Menu
  CreateDirectory "$SMPROGRAMS\${PRODUCT_NAME}"
  CreateShortCut "$SMPROGRAMS\${PRODUCT_NAME}\${PRODUCT_NAME}.lnk" "$INSTDIR\${PRODUCT_EXE}" "" "$INSTDIR\${PRODUCT_ICO}" 0
  CreateShortCut "$SMPROGRAMS\${PRODUCT_NAME}\Uninstall ${PRODUCT_NAME}.lnk" "$INSTDIR\Uninstall.exe" "" "$INSTDIR\${PRODUCT_ICO}" 0

  ; Registry Uninstall (HKCU - tanpa hak Administrator)
  WriteRegStr HKCU "${UNINSTALL_REG_KEY}" "DisplayName" "${PRODUCT_NAME}"
  WriteRegStr HKCU "${UNINSTALL_REG_KEY}" "DisplayVersion" "${PRODUCT_VERSION}"
  WriteRegStr HKCU "${UNINSTALL_REG_KEY}" "Publisher" "${PRODUCT_PUBLISHER}"
  WriteRegStr HKCU "${UNINSTALL_REG_KEY}" "URLInfoAbout" "${PRODUCT_WEB_SITE}"
  WriteRegStr HKCU "${UNINSTALL_REG_KEY}" "DisplayIcon" "$INSTDIR\${PRODUCT_ICO}"
  WriteRegStr HKCU "${UNINSTALL_REG_KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${UNINSTALL_REG_KEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegDWORD HKCU "${UNINSTALL_REG_KEY}" "NoModify" 1
  WriteRegDWORD HKCU "${UNINSTALL_REG_KEY}" "NoRepair" 1
  WriteRegDWORD HKCU "${UNINSTALL_REG_KEY}" "EstimatedSize" 12600

  ; Segarkan cache ikon Windows Explorer (SHCNE_ASSOCCHANGED)
  System::Call 'shell32.dll::SHChangeNotify(i 0x08000000, i 0, i 0, i 0)'
SectionEnd

Section "Shortcut Desktop" SecDesktop
  CreateShortCut "$DESKTOP\${PRODUCT_NAME}.lnk" "$INSTDIR\${PRODUCT_EXE}" "" "$INSTDIR\${PRODUCT_ICO}" 0
  System::Call 'shell32.dll::SHChangeNotify(i 0x08000000, i 0, i 0, i 0)'
SectionEnd

!insertmacro MUI_FUNCTION_DESCRIPTION_BEGIN
  !insertmacro MUI_DESCRIPTION_TEXT ${SecMain} "Memasang aplikasi ${PRODUCT_NAME}, ikon resmi, dan shortcut Start Menu."
  !insertmacro MUI_DESCRIPTION_TEXT ${SecDesktop} "Membuat shortcut ${PRODUCT_NAME} dengan ikon resmi di layar Desktop."
!insertmacro MUI_FUNCTION_DESCRIPTION_END

Section "Uninstall"
  nsExec::Exec 'taskkill /F /IM ${PRODUCT_EXE}'
  Sleep 400

  Delete "$DESKTOP\${PRODUCT_NAME}.lnk"
  Delete "$SMPROGRAMS\${PRODUCT_NAME}\${PRODUCT_NAME}.lnk"
  Delete "$SMPROGRAMS\${PRODUCT_NAME}\Uninstall ${PRODUCT_NAME}.lnk"
  RMDir "$SMPROGRAMS\${PRODUCT_NAME}"

  Delete "$INSTDIR\${PRODUCT_EXE}"
  Delete "$INSTDIR\${PRODUCT_ICO}"
  Delete "$INSTDIR\README.md"
  Delete "$INSTDIR\Uninstall.exe"

  ; Tanya pengguna sebelum menghapus data laporan lokal
  MessageBox MB_YESNO|MB_ICONQUESTION "Apakah Anda juga ingin menghapus data laporan lokal (pkp_data.json dan folder Output_Laporan)?$\r$\n$\r$\nPilih 'No' (disarankan) agar riwayat laporan tetap tersimpan." IDNO keep_data
  Delete "$INSTDIR\pkp_data.json"
  Delete "$INSTDIR\pkp_data.json.tmp"
  RMDir /r "$INSTDIR\Output_Laporan"
  RMDir "$INSTDIR"
  Goto done_uninstall

keep_data:
  RMDir "$INSTDIR"

done_uninstall:
  DeleteRegKey HKCU "${UNINSTALL_REG_KEY}"
  System::Call 'shell32.dll::SHChangeNotify(i 0x08000000, i 0, i 0, i 0)'
SectionEnd
