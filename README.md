# PKP Generator (Windows `.exe`)

Aplikasi desktop Windows portabel berbasis **Go + Offline Web UI + `excelize/v2`** untuk menghasilkan laporan bulanan **Penilaian Kinerja Pegawai (PKP)** resmi sesuai format **Lampiran Keputusan Sekretaris Mahkamah Agung RI No. 578/SEK/SK/VIII/2020** (studi kasus awal: **Pengadilan Negeri Pagar Alam Kelas II**).

## Fitur Terbaru (v1.2.0)

- **Standar Penulisan KBBI (EYD V), Perka BKN No. 43/2007, & Peraturan ANRI No. 5/2021**:
  - **Nama & Gelar (EYD V / ANRI 5/2021)**: Title Case (bukan kapital semua), partikel nama (`bin`/`binti`/`van`/`de`) kecil, gelar dipisah koma & bertitik baku (`Herdiansah, S.H.`, `Sukadi, S.H., M.H.`).
  - **Blok Tanda Tangan (Peraturan ANRI 5/2021)**: nama penandatangan **tebal tanpa garis bawah**, jabatan diakhiri koma (`Pejabat Penilai,`, `Atasan Pejabat Penilai,`).
  - **NIP 18 Digit (Perka BKN 43/2007)**: singkatan `NIP` kapital **tanpa titik**, angka 18 digit bersambung tanpa spasi (`NIP 198405252012121010`).
  - **Pangkat/Golongan Ruang (BKN)**: format baku `<Pangkat>, <Gol>/<ruang>` (`Pengatur, II/c`), label `Pangkat/Golongan Ruang`.
  - **Judul & Ejaan Baku (EYD V / KBBI)**: Title Case pada judul indikator (kata tugas kecil: `dan, di, ke, dari, pada, yang`), koreksi otomatis (`izin`, `penelaahan`, `di atas`, `analisis`, `kualitas`, `jadwal`, `risiko`, `sistem`, `aktivitas`, `efektivitas`).
  - Dapat diubah ke mode **Input Asli (Manual)** secara persisten atau langsung diterapkan ke database lokal lewat tombol **Rapikan Data Tersimpan**.
- **Easy Input Interaktif (Notifikasi Pertanyaan & Question Wizard)**:
  - Banner notifikasi otomatis muncul jika masih ada kegiatan bernilai `0` atau saat Anda membuat bulan baru.
  - Panduan **Tanya-Jawab (Question Wizard)** per kegiatan dilengkapi tombol stepper **`−` / `+`**, **range slider**, chip jawaban cepat (`0`, `Sesuai Target`, `Bulan Lalu`, `+25% Target`), kalkulasi dampak skor & predikat secara *live*, pintasan `Enter` / `Esc`, dan halaman ringkasan klik-untuk-edit.
  - Tabel utama **Laporan Bulanan** kini memiliki **bar progres kelengkapan pengisian**, stepper **`−`/`+`** langsung per baris, tombol cepat **`=Target`**, dan bar progres mini di bawah skor.

## Fitur Inti (v1.1.0+)

- **Notifikasi Update & Sinkronisasi 1-Klik dari GitHub**: cek otomatis `version.json`, banner notifikasi & badge oranye, serta verifikasi SHA-256 & header PE sebelum memasang `.exe` terbaru (`pkp_data.json` tetap utuh).
- **Format Kertas Persisten (`Folio / F4` atau `A4`)**: `Folio / F4 (215 × 330 mm)` atau `A4 (210 × 297 mm)`, orientasi `Landscape`/`Portrait`, skala `1 Halaman Penuh`/`Lebar 1 Halaman`, tersimpan permanen dan berlaku ke 3 sheet.
- **Otomatisasi 3 Sheet Excel Resmi (`PK`, `REKAP`, `PCKA.SDMA`)**: rumus aktif (`IFERROR`, `AVERAGE`, cross-sheet `REKAP -> PCKA.SDMA`, predikat otomatis), `Arial Narrow` rapi, tanggal bulan format Indonesia, border ganda tepat, catatan kaki ter-merge penuh.
- **Alur Prompt Master AI (Tanpa Wajib API Key)** + opsi API langsung (Gemini, OpenAI-compatible, Ollama lokal) + Backup/Restore JSON.

## Cara Menggunakan di Windows

1. Unduh **`PKP-Generator.exe`** langsung dari [`release/PKP-Generator.exe`](release/PKP-Generator.exe) (atau klik tombol **Download raw file**).
2. Letakkan di folder khusus, misalnya `D:\PKP-Generator\PKP-Generator.exe`.
3. Klik dua kali **`PKP-Generator.exe`**. *(Pengguna v1.1.0 ke atas cukup klik notifikasi **Sinkronkan & Update** di dalam aplikasi.)*
4. Saat ada kegiatan bernilai `0` atau bulan baru dibuat, klik **✨ Jawab Pertanyaan (Easy Input)** untuk mengisi realisasi secara interaktif.
5. Pilih ukuran kertas (**Folio / F4** atau **A4**) dan standar penulisan (**KBBI (EYD V) & BKN** atau **Input Asli**) di tab **Laporan Bulanan**.

## Build dari Source Code

```bash
go test -v ./...
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H=windowsgui" -o release/PKP-Generator.exe .
```
