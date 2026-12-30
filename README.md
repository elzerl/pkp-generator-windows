# PKP Generator (Windows Setup & Portabel `.exe`)

Aplikasi desktop Windows berbasis **Go + Offline Web UI + `excelize/v2`** untuk menghasilkan laporan bulanan **Penilaian Kinerja Pegawai (PKP)** resmi sesuai format **Lampiran Keputusan Sekretaris Mahkamah Agung RI No. 578/SEK/SK/VIII/2020** (studi kasus awal: **Pengadilan Negeri Pagar Alam Kelas II**).

## Unduh Cepat (v1.4.0)

| Paket | Ukuran | Keterangan | Tautan Unduh |
| :--- | :--- | :--- | :--- |
| **`PKP-Generator-Setup.exe`** *(Disarankan)* | **~4,0 MB** | Installer resmi Windows (NSIS Bahasa Indonesia, shortcut Desktop & Start Menu berikon resmi, tidak butuh hak Administrator, aman untuk upgrade) | [Download Setup Installer](release/PKP-Generator-Setup.exe) |
| **`PKP-Generator.exe`** | **~12,6 MB** | Versi portabel satu file (langsung jalankan tanpa instalasi) | [Download Portable EXE](release/PKP-Generator.exe) |

## Fitur Terbaru (v1.4.0)

- **Windows Setup Installer (`PKP-Generator-Setup.exe`)**:
  - Memasang ke `%LOCALAPPDATA%\PKP Generator` (tanpa meminta hak Administrator).
  - Membuat shortcut **Desktop** & **Start Menu** dengan ikon resmi, entri *Apps & Features* (`HKCU\...\Uninstall`), dan menyegarkan cache ikon Windows Explorer otomatis (`SHChangeNotify`).
  - Saat upgrade maupun uninstall, database lokal **`pkp_data.json`** dan folder **`Output_Laporan`** tetap terlindungi.
- **Perbaikan Ikon Aplikasi Windows (Win32 BMP DIB + PNG)**:
  - File `app.ico` kini dikodekan sesuai standar Win32: **6 frame BMP DIB 32-bit BGRA bottom-up + AND mask** (`16×16` sampai `128×128`, `planes=1`) + **PNG `256×256`**, sehingga tampil tajam di Windows Explorer, Desktop, Taskbar, dan title bar jendela.
  - Dilengkapi fallback `LoadImageW`, pengiriman `ICON_SMALL2`, dan penerapan ulang ikon setelah halaman Edge selesai dimuat.
- **Notifikasi Update Lebih Jelas & Anti-Cache**:
  - **Pill status update di Topbar** selalu tampil (`⏳ Cek Update...` / `✓ v1.4.0 Terbaru` / **`🔔 Update vX.Y.Z!`** berdenyut / `⚠️ Update Offline`).
  - **Modal notifikasi pembaruan otomatis** menampilkan perbandingan versi, changelog lengkap, tombol **Sinkronkan & Update Otomatis**, dan **Unduh Setup Installer (.exe)**.
  - Pengecekan otomatis memakai 3 jalur fallback (`raw.githubusercontent.com` → `api.github.com` tanpa cache CDN → `cdn.jsdelivr.net`), dicek saat startup & setiap 30 menit.
  - Pengambilalihan otomatis apabila masih ada server `PKP-Generator.exe` versi lama aktif di port `18420`, serta header `no-cache` untuk seluruh file UI/ikon.
- **Perbaikan Kolom Sheet `PK` & Tema Warna Excel Baru**:
  - Sheet **`PK`**: identitas pegawai rapi di `A1:G5` (tidak meluber ke kolom `JAN`), kop SK di `O1:T4`, spacer baris 6, merge `T10:T11` (`PAGU ANGGARAN (dalam rupiah)`), merge `C12:D12` (`(3)`), label bulan 3 huruf baku `JAN–DES`, format `0"%"` pada Target Mutu & `#,##0` pada Target Kuantitas, simbol `✓`/`–`, tanda tangan simetris `B:D` vs `L:T`, serta tombol **⚡ Hitung Target dari Kegiatan**.
  - Font **`Calibri`** dengan **2 tema persisten** (dapat dipilih di tab Laporan Bulanan):
    - **Modern Navy & Emas** *(default)*: header Deep Navy `#1B365D`, nomor kolom `#D9E2EC`, banner Warm Gold `#FEF3C7` / `#FDE68A`, subtotal `#EBF4FF`, predikat & centang Emerald `#DCFCE7`, zebra striping halus `#F8FAFC`.
    - **Klasik Hemat Tinta**: monokrom bersih untuk cetak hitam-putih.

## Panduan Singkat: Kolom `AK` & Tanggal Sheet `PK`

- **Kolom `AK` (Angka Kredit)**: khusus PNS pemangku **Jabatan Fungsional Tertentu (JFT)**. Untuk **Jabatan Pelaksana / JFU** (termasuk *Dokumentalis Hukum*) maupun Struktural, cukup diisi **`0`**. *(Tidak memengaruhi skor capaian bulanan.)*
- **Tanggal Sheet `PK`**: **bersifat tahunan** (bukan tiap bulan) — dibuat 1 kali di awal tahun anggaran (mis. `Pagar Alam, 2 Januari 2026`). Ubah hanya apabila ada revisi PK, mutasi jabatan, atau pergantian pejabat penilai. Sebaliknya, `PCKA.SDMA` dan `REKAP` dibuat setiap bulan.

## Fitur Sebelumnya (v1.1.0 – v1.3.0)

- Standar penulisan **KBBI (EYD V), Perka BKN No. 43/2007, & Peraturan ANRI No. 5/2021** (Title Case, gelar bertitik, tanda tangan tanpa garis bawah, `NIP 198405252012121010`, `Pengatur, II/c`).
- Catatan kaki resmi bersih bebas `#DIV/0!` (termasuk penjelasan kolom `(8)` pada sheet `PK`).
- **Easy Input Question Wizard** interaktif, **Folio (F4) / A4** persisten, jendela otomatis di tengah layar (`PerMonitorV2`), dan alur **Prompt Master AI**.

## Build dari Source Code

```bash
python3 scripts/gen_icons.py
go run github.com/akavel/rsrc@latest -arch amd64 -ico assets/app.ico -manifest assets/app.manifest -o rsrc_windows_amd64.syso
go test -v ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H=windowsgui" -o release/PKP-Generator.exe .
makensis installer/pkp-generator.nsi
```
