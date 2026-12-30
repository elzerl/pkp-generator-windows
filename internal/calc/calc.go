package calc

import (
	"fmt"
	"math"
	"strings"
	"time"

	"pkp-generator/internal/model"
)

var bulanIndonesia = [13]string{
	"",
	"Januari",
	"Februari",
	"Maret",
	"April",
	"Mei",
	"Juni",
	"Juli",
	"Agustus",
	"September",
	"Oktober",
	"November",
	"Desember",
}

var terbilangAngka = map[int]string{
	1: "SATU", 2: "DUA", 3: "TIGA", 4: "EMPAT", 5: "LIMA",
	6: "ENAM", 7: "TUJUH", 8: "DELAPAN", 9: "SEMBILAN", 10: "SEPULUH",
	11: "SEBELAS", 12: "DUA BELAS", 13: "TIGA BELAS", 14: "EMPAT BELAS", 15: "LIMA BELAS",
	16: "ENAM BELAS", 17: "TUJUH BELAS", 18: "DELAPAN BELAS", 19: "SEMBILAN BELAS", 20: "DUA PULUH",
}

// MonthName mengembalikan nama bulan Bahasa Indonesia (1..12).
func MonthName(bulan int) string {
	if bulan < 1 || bulan > 12 {
		return "Januari"
	}
	return bulanIndonesia[bulan]
}

// MonthNameUpper mengembalikan nama bulan huruf kapital.
func MonthNameUpper(bulan int) string {
	return strings.ToUpper(MonthName(bulan))
}

// NumberWordUpper mengembalikan teks kata bilangan kapital (1..20), fallback ke angka.
func NumberWordUpper(n int) string {
	if w, ok := terbilangAngka[n]; ok {
		return w
	}
	if n <= 0 {
		return "NOL"
	}
	return fmt.Sprintf("%d", n)
}

// MakeReportID membentuk ID laporan "YYYY-MM".
func MakeReportID(tahun, bulan int) string {
	return fmt.Sprintf("%04d-%02d", tahun, bulan)
}

// DefaultTanggalTTD menghitung hari kerja terakhir (Senin-Jumat) di bulan dan tahun tertentu.
func DefaultTanggalTTD(kota string, tahun, bulan int) string {
	if kota == "" {
		kota = "Pagar Alam"
	}
	if bulan < 1 || bulan > 12 {
		bulan = 1
	}
	if tahun < 2000 {
		tahun = time.Now().Year()
	}
	// Hari terakhir bulan = tanggal 0 bulan berikutnya
	lastDay := time.Date(tahun, time.Month(bulan)+1, 0, 0, 0, 0, 0, time.UTC)
	for lastDay.Weekday() == time.Saturday || lastDay.Weekday() == time.Sunday {
		lastDay = lastDay.AddDate(0, 0, -1)
	}
	return fmt.Sprintf("%s, %d %s %d", strings.TrimSpace(kota), lastDay.Day(), MonthName(bulan), tahun)
}

// DefaultTanggalPK menghitung hari kerja pertama awal tahun (dimulai 2 Januari, melewati Sabtu/Minggu).
func DefaultTanggalPK(kota string, tahun int) string {
	if strings.TrimSpace(kota) == "" {
		kota = "Pagar Alam"
	}
	if tahun < 2000 {
		tahun = time.Now().Year()
	}
	d := time.Date(tahun, time.January, 2, 0, 0, 0, 0, time.UTC)
	for d.Weekday() == time.Saturday || d.Weekday() == time.Sunday {
		d = d.AddDate(0, 0, 1)
	}
	return fmt.Sprintf("%s, %d Januari %d", strings.TrimSpace(kota), d.Day(), tahun)
}

// Predikat mengembalikan predikat capaian kinerja sesuai rumus resmi Excel MA RI.
func Predikat(nilai float64) string {
	switch {
	case nilai <= 50:
		return "(Buruk)"
	case nilai <= 60:
		return "(Sedang)"
	case nilai <= 75:
		return "(Cukup)"
	case nilai <= 90.99:
		return "(Baik)"
	default:
		return "(Sangat Baik)"
	}
}

// StripParens menghapus tanda kurung dari string predikat (mis. "(Sangat Baik)" -> "Sangat Baik").
func StripParens(s string) string {
	s = strings.TrimSpace(s)
	s = strings.TrimPrefix(s, "(")
	s = strings.TrimSuffix(s, ")")
	return strings.TrimSpace(s)
}

// Round2 membulatkan angka ke 2 desimal.
func Round2(v float64) float64 {
	return math.Round(v*100) / 100
}

// EvaluateReport menghitung seluruh nilai kegiatan, subtotal indikator, nilai akhir, dan predikat.
func EvaluateReport(r model.MonthlyReport) model.ReportSummary {
	summary := model.ReportSummary{
		ReportID:        r.ID,
		JumlahIndikator: len(r.Indikator),
	}

	var totalSubtotal float64
	validIndikator := 0

	for _, ind := range r.Indikator {
		indSum := model.IndikatorSummary{
			Kode: ind.Kode,
			Nama: ind.Nama,
		}
		var sumKeg float64
		for _, k := range ind.Kegiatan {
			summary.JumlahKegiatan++
			ks := model.KegiatanSummary{Kode: k.Kode}
			if k.Target > 0 {
				ks.KualRealisasi = k.Realisasi / k.Target * 100.0
				ks.NilaiCapaian = ks.KualRealisasi
			} else {
				ks.TargetZero = true
				summary.HasWarning = true
			}
			sumKeg += ks.NilaiCapaian
			indSum.Kegiatan = append(indSum.Kegiatan, ks)
		}
		if len(ind.Kegiatan) > 0 {
			indSum.Subtotal = sumKeg / float64(len(ind.Kegiatan))
		}
		totalSubtotal += indSum.Subtotal
		validIndikator++
		summary.Indikator = append(summary.Indikator, indSum)
	}

	if validIndikator > 0 {
		summary.NilaiAkhir = totalSubtotal / float64(validIndikator)
	}
	summary.Predikat = Predikat(summary.NilaiAkhir)
	summary.PredikatBersih = StripParens(summary.Predikat)
	return summary
}

// CloneReport membuat salinan mendalam dari MonthlyReport.
func CloneReport(r model.MonthlyReport) model.MonthlyReport {
	out := r
	out.Indikator = CloneIndikatorSlice(r.Indikator)
	if r.RekapExtra != nil {
		out.RekapExtra = make([]model.RekapExtraPegawai, len(r.RekapExtra))
		copy(out.RekapExtra, r.RekapExtra)
	}
	return out
}

// CloneIndikatorSlice membuat salinan mendalam dari slice Indikator.
func CloneIndikatorSlice(src []model.Indikator) []model.Indikator {
	if src == nil {
		return nil
	}
	out := make([]model.Indikator, len(src))
	for i, ind := range src {
		indCopy := ind
		if ind.Kegiatan != nil {
			indCopy.Kegiatan = make([]model.Kegiatan, len(ind.Kegiatan))
			copy(indCopy.Kegiatan, ind.Kegiatan)
		}
		out[i] = indCopy
	}
	return out
}
