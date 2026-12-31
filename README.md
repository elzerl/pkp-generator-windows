# PKP Generator (Windows Setup & Portabel `.exe`)

Aplikasi desktop Windows berbasis **Go + Offline Web UI + `excelize/v2`** untuk menghasilkan laporan bulanan **Penilaian Kinerja Pegawai (PKP)** resmi sesuai format **Lampiran Keputusan Sekretaris Mahkamah Agung RI No. 578/SEK/SK/VIII/2020** (studi kasus awal: **Pengadilan Negeri Pagar Alam Kelas II**).

## Unduh Cepat (v1.5.0)

| Paket | Ukuran | Keterangan | Tautan Unduh |
| :--- | :--- | :--- | :--- |
| **`PKP-Generator-Setup.exe`** *(Disarankan)* | **~4,1 MB** | Installer resmi Windows (NSIS Bahasa Indonesia, shortcut Desktop & Start Menu berikon resmi, tidak butuh hak Administrator, data & Backup Vault aman saat upgrade) | [Download Setup Installer](release/PKP-Generator-Setup.exe) |
| **`PKP-Generator.exe`** | **~12,7 MB** | Versi portabel satu file (langsung jalankan tanpa instalasi) | [Download Portable EXE](release/PKP-Generator.exe) |

## Fitur Terbaru (v1.5.0)

- **Multi-Profil Pegawai (Beda User Laporan)**:
  - Satu aplikasi kini dapat mengelola banyak pegawai sekaligus dengan *workspace* terpisah: identitas pegawai, pejabat penilai, atasan penilai, kop SK, master kegiatan/indikator, dan riwayat laporan bulanan masing-masing.
  - **Pemilih Profil Cepat di Sidebar** + badge profil aktif di Topbar.
  - Di tab **Profil & Data PK**: tambah pegawai baru (mulai kosong atau salin template kegiatan dari pegawai lain), duplikasi profil, pindah profil aktif, atau hapus profil.
- **Backup Bulanan Otomatis & Vault Persisten Lintas Update**:
  - Setiap kali data disimpan, aplikasi otomatis mencadangkan snapshot ke folder lokal dan **Vault Persisten Windows** (`%APPDATA%\PKPGenerator\Backups`) dalam format **`latest_auto_backup.json`** dan **`monthly_YYYY-MM.json`**.
  - Saat melakukan pembaruan aplikasi otomatis, snapshot **`pre-update`** dibuat terlebih dahulu; saat memulihkan backup, snapshot **`pre-restore`** dibuat otomatis agar tidak ada data yang hilang.
  - Jika aplikasi dipindah folder atau diinstal ulang lalu `pkp_data.json` belum ada, aplikasi **memulihkan otomatis seluruh profil & laporan dari Vault Persisten**.
  - Kelola snapshot langsung dari tab **Backup & Update**: buat backup bulanan manual, unduh `.json` per snapshot, pulihkan (1 klik), atau hapus snapshot lama. Mendukung format `BackupEnvelope` baru maupun file backup mentah versi lama (`v1`/`v2`).
- **Pengaturan Cetak Excel Multi-Lembar (Tinggi Tidak Di-Lock)**:
  - Mode cetak default kini **`fit_width`** (`FitToWidth = 1`, **`FitToHeight = 0`**): lebar kolom pas 1 halaman kertas, sementara tinggi halaman **bebas mengikuti jumlah baris** ke beberapa lembar.
  - Tersedia pula opsi **`auto`** (skala bebas 100%) dan opsi **`fit_one_page`** bila memang ingin memadatkan laporan pendek ke 1 lembar.
  - Menambahkan **`Print_Titles`** otomatis sehingga judul kolom tabel terulang rapi di setiap lembar cetak pada sheet **`PK`** (baris 10–12) dan **`REKAP`** (baris 8–9).
- **Panduan Perhitungan Target Tahunan & Bulanan**:
  - Ditambahkan ringkasan panduan langsung di tab **Profil & Data PK** mengenai penentuan target di awal tahun dalam Perjanjian Kinerja (`PK`) dan pembagiannya ke target bulanan (`PCKA.SDMA`).

## Panduan Singkat: Target Tahunan, `AK`, & Tanggal Sheet `PK`

- **Penentuan Target Tahunan vs Bulanan**: Target idealnya ditentukan **1 kali di awal tahun anggaran** bersama Pejabat Penilai dalam dokumen **Perjanjian Kinerja (`PK`)** (berdasarkan realisasi historis tahun sebelumnya, ABK, atau renstra/IKU). Target bulanan (`PCKA.SDMA`) dapat dibagi rata (`Target Tahunan ÷ Jumlah Bulan Aktif`) untuk kegiatan rutin, atau disesuaikan musiman untuk kegiatan fluktuatif (mis. perkara lalu lintas).
- **Kolom `AK` (Angka Kredit)**: khusus PNS pemangku **Jabatan Fungsional Tertentu (JFT)**. Untuk **Jabatan Pelaksana / JFU** (termasuk *Dokumentalis Hukum*) maupun Struktural, cukup diisi **`0`**.
- **Tanggal Sheet `PK`**: bersifat **tahunan** (dibuat 1 kali di awal tahun anggaran, mis. `Pagar Alam, 2 Januari 2026`). Ubah hanya bila ada revisi PK, mutasi, atau pergantian pejabat penilai.

## Fitur Sebelumnya (v1.1.0 – v1.4.0)

- **Windows Setup Installer (`PKP-Generator-Setup.exe`)** + ikon Win32 tajam (6 frame BMP DIB 32-bit BGRA `16×16..128×128` + PNG `256×256`).
- **Notifikasi Update UI & 3-Source Fallback**: pill status di Topbar + modal notifikasi otomatis dengan pengecekan tiap 30 menit (`raw.githubusercontent.com` → `api.github.com` → `cdn.jsdelivr.net`).
- **Sheet `PK` & Tema Excel**: tata letak `PK` presisi, font `Calibri`, 2 tema persisten (**Modern Navy & Emas** default dan **Klasik Hemat Tinta**).
- **Standar KBBI (EYD V), Perka BKN No. 43/2007, & Peraturan ANRI No. 5/2021**, catatan kaki bebas `#DIV/0!`, **Easy Input Question Wizard**, **Folio (F4) / A4**, jendela otomatis di tengah layar (`PerMonitorV2`), dan **Prompt Master AI**.

## Build dari Source Code

```bash
python3 scripts/gen_icons.py
go run github.com/akavel/rsrc@latest -arch amd64 -ico assets/app.ico -manifest assets/app.manifest -o rsrc_windows_amd64.syso
go test -v ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H=windowsgui" -o release/PKP-Generator.exe .
makensis installer/pkp-generator.nsi
```
