# PKP Generator (Windows `.exe`)

Aplikasi desktop Windows portabel berbasis **Go + Offline Web UI + `excelize/v2`** untuk menghasilkan laporan bulanan **Penilaian Kinerja Pegawai (PKP)** resmi sesuai format **Lampiran Keputusan Sekretaris Mahkamah Agung RI No. 578/SEK/SK/VIII/2020** (studi kasus awal: **Pengadilan Negeri Pagar Alam Kelas II**).

## Fitur Terbaru (v1.1.0)

- **Notifikasi Update & Sinkronisasi 1-Klik dari GitHub**: aplikasi otomatis mengecek `version.json` saat dibuka, menampilkan banner & badge notifikasi bila ada versi baru, serta menyediakan tombol **Sinkronkan & Update** (verifikasi SHA-256 & header PE, rollback otomatis jika gagal, dan data `pkp_data.json` tetap utuh).
- **Format Kertas Persisten (`Folio / F4` atau `A4`)**: pilih **Folio / F4 (215 × 330 mm)** atau **A4 (210 × 297 mm)**, **Orientasi** (`Landscape` / `Portrait`), dan **Skala Cetak** (`1 Halaman Penuh` / `Lebar 1 Halaman`). Tersimpan permanen di `pkp_data.json` dan berlaku ke ketiga sheet Excel.
- **Template Output Excel Lebih Rapi & Siap Cetak**:
  - Tipografi seragam `Arial Narrow` (terjamin tersedia di seluruh PC Windows).
  - Border ganda rapi tepat di bawah baris penomoran kolom, `Indent` pada teks kiri agar tidak mepet garis, serta border penuh pada banner indikator/rekap.
  - Format tanggal bulan berbahasa Indonesia (`[$-id-ID]mmmm yyyy`), tanda tangan tebal bergaris bawah, dan catatan kaki di-merge penuh dengan `WrapText`.
  - Perbaikan tata letak sheet `PK` (`A:B` di-merge agar label *Pangkat/Gol.Ruang* tidak terpotong, serta distribusi tinggi baris otomatis pada *Sasaran Kegiatan*).
- **Sinkronisasi Profil & Master**: tombol **Sinkronkan Profil** (bulan aktif) dan **Sinkronkan ke Semua Laporan** (tanpa menghapus angka realisasi dengan kode yang sama).

## Fitur Utama

1. **Otomatisasi Penuh 3 Sheet Excel Resmi (`PK`, `REKAP`, `PCKA.SDMA`)**
   - Seluruh rumus Excel tetap aktif (`IFERROR`, `AVERAGE`, cross-sheet `REKAP -> PCKA.SDMA`, dan rumus predikat `(Buruk)`–`(Sangat Baik)`).
   - `FitToPage` aktif dengan `Print_Area` tepat per sheet.
2. **Alur Prompt Master AI (Tanpa Wajib API Key)**
   - Otomatis menyusun Prompt Master lengkap berisi konteks bulan aktif, indikator (`IND-1`, `IND-2`, ...), kode kegiatan (`K1`..`Kn`), target, satuan, dan skema JSON wajib.
   - Salin ke ChatGPT / Gemini / Claude → tempel balasan JSON-nya → **Preview diff & nilai baru** → **Terapkan ke Laporan**.
   - Tersedia pula opsi **Kirim Langsung via API** (Google Gemini, OpenAI-compatible/OpenRouter, atau Ollama lokal).
3. **Portabel 1 File `.exe` (Tanpa Instalasi)**
   - Database lokal tersimpan di `pkp_data.json` dan hasil Excel bisa langsung diunduh atau disimpan ke folder `Output_Laporan/` di sebelah file `.exe`.
   - Mendukung **Backup & Restore JSON** serta **single-instance**.

## Cara Menggunakan di Windows

1. Unduh **`PKP-Generator.exe`** langsung dari [`release/PKP-Generator.exe`](release/PKP-Generator.exe) (atau klik tombol **Download raw file**).
2. Letakkan di folder khusus, misalnya `D:\PKP-Generator\PKP-Generator.exe`.
3. Klik dua kali **`PKP-Generator.exe`**. *(Jika muncul peringatan Windows SmartScreen untuk file `.exe` baru tanpa sertifikat komersial, klik **More info → Run anyway**.)*
4. Data awal sudah berisi contoh **Desember 2026** (*Albait Asfahani Ismail — Dokumentalis Hukum*, nilai akhir `97.50 (Sangat Baik)`).
5. Pilih ukuran kertas (**Folio / F4** atau **A4**), orientasi, dan skala cetak langsung di tab **Laporan Bulanan** — pilihan otomatis tersimpan permanen.
6. Saat ada pembaruan versi baru di GitHub, notifikasi akan muncul di bagian atas aplikasi beserta tombol **Sinkronkan & Update**.
7. Tutup aplikasi melalui tombol **⏻ Tutup Aplikasi** di kiri bawah.

## Build dari Source Code

```bash
go test -v ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H=windowsgui" -o release/PKP-Generator.exe .
```

## Privasi & Keamanan Data

File `pkp_data.json`, `Output_Laporan/`, dan file `.xlsx` lokal **tidak pernah dimasukkan ke Git** (`.gitignore`). Seluruh data pegawai dan API Key (jika diisi) tersimpan lokal hanya di komputer Anda.
