# PKP Generator (Windows `.exe`)

Aplikasi desktop Windows portabel berbasis **Go + Offline Web UI + `excelize/v2`** untuk menghasilkan laporan bulanan **Penilaian Kinerja Pegawai (PKP)** resmi sesuai format **Lampiran Keputusan Sekretaris Mahkamah Agung RI No. 578/SEK/SK/VIII/2020** (studi kasus awal: **Pengadilan Negeri Pagar Alam Kelas II**).

## Fitur Terbaru (v1.3.0)

- **Ikon Resmi Tertanam di Aplikasi**: ikon squircle biru–emas dengan simbol dokumen & centang hijau tertanam langsung di resource Windows `PKP-Generator.exe` (`16×16` sampai `256×256` px), title bar/taskbar, favicon (`SVG`/`ICO`), logo sidebar, dan web app manifest offline.
- **Tampil Otomatis di Tengah Layar**: saat pertama kali dijalankan di Windows, aplikasi otomatis menghitung area kerja layar (memperhitungkan taskbar & penskalaan DPI `PerMonitorV2`) agar jendela tampil presisi di tengah layar.
- **Catatan Kaki Resmi Bersih (Bebas `#DIV/0!`)**: catatan nomor 10 pada `PCKA.SDMA` serta catatan pada `REKAP` dan `PK` telah dirapikan ke bahasa dinas resmi tanpa istilah teknis Excel (`#DIV/0!` maupun `terhubung otomatis`), ditambah catatan kolom `(8)` (`Pagu Anggaran`) pada sheet `PK`.
- **Panduan In-App `AK` & Tanggal `PK`**: kartu panduan ringkas di tab **Laporan Bulanan**, tooltip `ⓘ` pada kolom `AK`, petunjuk di **Easy Input Wizard**, serta tombol **📅 Awal Tahun** dan catatan jadwal tahunan pada tab **Profil & PK Tahunan**.

## Panduan Singkat: Kolom `AK` & Tanggal Sheet `PK`

- **Kolom `AK` (Angka Kredit)**:
  - Diisi khusus bagi PNS yang memangku **Jabatan Fungsional Tertentu (JFT)** (mis. Arsiparis, Pranata Komputer, Pustakawan, Analis SDM Aparatur) apabila unit kerja masih mencatat AK per kegiatan.
  - Untuk **Jabatan Pelaksana / JFU** (termasuk *Dokumentalis Hukum*) maupun **Jabatan Struktural**, cukup diisi **`0`**. Nilai AK tidak memengaruhi skor capaian bulanan.
  - *(Sejak PermenPANRB No. 1/2023, konversi Angka Kredit JFT dihitung secara tahunan dari predikat SKP sehingga dalam praktik form bulanan umumnya juga bernilai `0`.)*
- **Tanggal Sheet `PK` (Perjanjian Kinerja Individu)**:
  - **Bersifat tahunan, bukan tiap bulan.** Dibuat **1 kali di awal tahun anggaran** (mis. `Pagar Alam, 2 Januari 2026` — hari kerja pertama Januari).
  - Target kuantitas pada sheet `PK` adalah target **1 tahun** sesuai bulan yang dicentang (`JAN–DES`).
  - Tanggal `PK` hanya diubah di tengah tahun apabila ada **revisi/perubahan PK**, mutasi jabatan, atau pergantian pejabat penilai.
  - Sebaliknya, sheet **`PCKA.SDMA`** dan **`REKAP`** dibuat **setiap bulan** dengan tanggal tanda tangan pada hari kerja terakhir bulan bersangkutan.

## Fitur Sebelumnya (v1.1.0 – v1.2.0)

- **Standar Penulisan KBBI (EYD V), Perka BKN No. 43/2007, & Peraturan ANRI No. 5/2021** (Title Case nama & gelar bertitik, tanda tangan tebal tanpa garis bawah, `NIP 198405252012121010`, `Pengatur, II/c`, ejaan baku KBBI; tersedia juga opsi `Input Asli (Manual)`).
- **Easy Input Interaktif (Notifikasi Pertanyaan & Question Wizard)** dengan stepper **`−` / `+`**, slider, chip cepat (`0`, `Sesuai Target`, `Bulan Lalu`, `+25%`), dan dampak skor *live*.
- **Notifikasi Update & Sinkronisasi 1-Klik dari GitHub** dengan verifikasi SHA-256 & header PE (`pkp_data.json` tetap utuh).
- **Format Kertas Persisten (`Folio / F4` atau `A4`)**, orientasi `Landscape`/`Portrait`, skala `1 Halaman Penuh`/`Lebar 1 Halaman`, berlaku ke ketiga sheet.
- **Alur Prompt Master AI (Tanpa Wajib API Key)** + opsi API langsung (Gemini, OpenAI-compatible, Ollama lokal) + Backup/Restore JSON.

## Cara Menggunakan di Windows

1. Unduh **`PKP-Generator.exe`** langsung dari [`release/PKP-Generator.exe`](release/PKP-Generator.exe) (atau klik tombol **Download raw file**).
2. Letakkan di folder khusus, misalnya `D:\PKP-Generator\PKP-Generator.exe`.
3. Klik dua kali **`PKP-Generator.exe`**. *(Pengguna v1.1.0 / v1.2.0 cukup klik notifikasi **🔄 Cek Update → ⬇ Sinkronkan & Update** di dalam aplikasi.)*
4. Saat ada kegiatan bernilai `0` atau bulan baru dibuat, klik **✨ Jawab Pertanyaan (Easy Input)** untuk mengisi realisasi secara interaktif.
5. Pilih ukuran kertas (**Folio / F4** atau **A4**) dan standar penulisan (**KBBI (EYD V) & BKN** atau **Input Asli**) di tab **Laporan Bulanan**.

## Build dari Source Code

```bash
python3 scripts/gen_icons.py
go run github.com/akavel/rsrc@latest -arch amd64 -ico assets/app.ico -manifest assets/app.manifest -o rsrc_windows_amd64.syso
go test -v ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H=windowsgui" -o release/PKP-Generator.exe .
```
