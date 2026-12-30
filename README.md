# PKP Generator (Windows `.exe`)

Aplikasi desktop Windows portabel berbasis **Go + Offline Web UI + `excelize/v2`** untuk menghasilkan laporan bulanan **Penilaian Kinerja Pegawai (PKP)** resmi sesuai format **Lampiran Keputusan Sekretaris Mahkamah Agung RI No. 578/SEK/SK/VIII/2020** (studi kasus awal: **Pengadilan Negeri Pagar Alam Kelas II**).

## Fitur Utama

1. **Otomatisasi Penuh 3 Sheet Excel Resmi (`PK`, `REKAP`, `PCKA.SDMA`)**
   - Tata letak, font (`Antique Olive Compact` & `Arial Narrow`), warna banner (`#FAC090`, `#FFFF00`, `#F2F2F2`), border ganda, merge cell, dan print setup (Legal / A4 / Folio Landscape) tetap terjaga.
   - **Seluruh rumus Excel aktif** (bukan angka statis):
     - `PCKA.SDMA`: `=IFERROR(J/F*100,0)`, subtotal `=IFERROR(AVERAGE(...),0)`, nilai akhir `=IFERROR(AVERAGE(...),0)`, dan rumus predikat `(Buruk)` / `(Sedang)` / `(Cukup)` / `(Baik)` / `(Sangat Baik)`.
     - `REKAP`: terhubung **otomatis cross-sheet** ke `PCKA.SDMA` sehingga tidak pernah lagi tidak sinkron.
     - `PK`: dapat diedit langsung (target tahunan, sasaran kegiatan, checklist `JAN–DES`, kop SK, pejabat penilai & atasan penilai).
   - **Perbaikan 5 bug template manual**: sinkronisasi `REKAP` otomatis, pembagi indikator/kegiatan dinamis (`AVERAGE`), aman `#DIV/0!`, catatan kaki tunggal bersih tanpa duplikasi, serta label `NILAI CAPAIAN KINERJA`, nama bulan, dan tanggal TTD otomatis.

2. **Alur Prompt Master AI (Tanpa Wajib API Key)**
   - Aplikasi otomatis menyusun **Prompt Master** lengkap berisi konteks bulan aktif, daftar indikator (`IND-1`, `IND-2`, ...), kode kegiatan (`K1`..`Kn`), target, satuan, dan skema JSON wajib.
   - Cukup salin Prompt Master → kirim ke ChatGPT / Gemini / Claude → tempel balasan JSON-nya ke aplikasi → **Preview diff & skor baru** → **Terapkan ke Laporan**.
   - Mendukung pembaruan realisasi, ubah/tambah/hapus kegiatan & indikator, ganti bulan/tahun/tanggal TTD, hingga ubah profil pegawai/pejabat penilai.
   - Tersedia pula opsi **Kirim Langsung via API** (Google Gemini, OpenAI-compatible/OpenRouter, atau Ollama lokal) jika Anda ingin mengaktifkannya di menu Pengaturan.

3. **Portabel 1 File `.exe` (Tanpa Instalasi)**
   - Cukup klik dua kali `PKP-Generator.exe` di Windows 10/11 (otomatis terbuka sebagai jendela aplikasi menggunakan Microsoft Edge WebView/App Mode).
   - Data tersimpan otomatis di `pkp_data.json` dan hasil Excel dapat diunduh langsung atau disimpan ke folder `Output_Laporan/` di sebelah file `.exe`.
   - Mendukung fitur **Backup & Restore JSON** serta **single-instance** (tidak membuka server ganda jika diklik dua kali).

## Cara Menggunakan di Windows

1. Unduh **`PKP-Generator.exe`** langsung dari folder [`release/PKP-Generator.exe`](release/PKP-Generator.exe) (atau klik tombol **Download raw file**), atau melalui halaman **Releases** bila GitHub Actions diaktifkan.
2. Letakkan di folder khusus, misalnya `D:\PKP-Generator\PKP-Generator.exe`.
3. Klik dua kali **`PKP-Generator.exe`**. *(Jika muncul peringatan Windows SmartScreen untuk file `.exe` baru tanpa sertifikat komersial, klik **More info → Run anyway**.)*
4. Data awal sudah berisi contoh **Desember 2026** (Albait Asfahani Ismail — Dokumentalis Hukum, nilai akhir `97.50 (Sangat Baik)`).
5. Untuk bulan baru:
   - Klik **+ Bulan Baru** atau langsung gunakan tab **Prompt Master AI**.
   - Tulis realisasi/perubahan bebas, salin Prompt Master ke AI, tempel JSON balasannya, cek preview diff, lalu klik **Terapkan ke Laporan**.
   - Klik **Download Excel (.xlsx)** atau **Simpan ke Output**.
6. Gunakan tombol **⏻ Tutup Aplikasi** di kiri bawah saat selesai.

## Build dari Source Code

```bash
# Jalankan pengujian
go test -v ./...

# Build Windows .exe (64-bit, GUI tanpa jendela console hitam)
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -H=windowsgui" -o dist/PKP-Generator.exe .
```

## Privasi & Keamanan Data

File `pkp_data.json`, `Output_Laporan/`, dan file `.xlsx` lokal **tidak pernah dimasukkan ke Git** (`.gitignore`). Seluruh data pegawai dan API Key (jika diisi) tersimpan lokal hanya di komputer Anda.
