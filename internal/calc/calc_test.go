package calc

import (
	"math"
	"testing"

	"pkp-generator/internal/model"
)

func almostEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestEvaluateReportAlbaitDesember2026(t *testing.T) {
	r := model.MonthlyReport{
		ID:    "2026-12",
		Bulan: 12,
		Tahun: 2026,
		Indikator: []model.Indikator{
			{
				Kode: "IND-1",
				Nama: "Pelaksanaan Pemeriksaan dan Penelaah Kelengkapan Berkas Permohonan Ijin Penyitaan, Penggeledahan dan Perpanjangan Penahanan",
				Kegiatan: []model.Kegiatan{
					{Kode: "K1", Target: 5, Realisasi: 0},
					{Kode: "K2", Target: 10, Realisasi: 16},
					{Kode: "K3", Target: 12, Realisasi: 12},
				},
			},
			{
				Kode: "IND-2",
				Nama: "Pelaksanaan Pemeriksaan dan Penelaah Kelengkapan Berkas Perkara Pidana",
				Kegiatan: []model.Kegiatan{
					{Kode: "K4", Target: 10, Realisasi: 13},
					{Kode: "K5", Target: 1, Realisasi: 1},
					{Kode: "K6", Target: 120, Realisasi: 114},
				},
			},
		},
	}

	s := EvaluateReport(r)
	if !almostEqual(s.Indikator[0].Subtotal, 86.66666667, 1e-5) {
		t.Fatalf("expected ind1 86.66667, got %.6f", s.Indikator[0].Subtotal)
	}
	if !almostEqual(s.Indikator[1].Subtotal, 108.33333333, 1e-5) {
		t.Fatalf("expected ind2 108.33333, got %.6f", s.Indikator[1].Subtotal)
	}
	if !almostEqual(s.NilaiAkhir, 97.5, 1e-5) {
		t.Fatalf("expected final 97.5, got %.6f", s.NilaiAkhir)
	}
	if s.Predikat != "(Sangat Baik)" || s.PredikatBersih != "Sangat Baik" {
		t.Fatalf("unexpected predikat: %q / %q", s.Predikat, s.PredikatBersih)
	}
	if s.HasWarning {
		t.Fatalf("did not expect warning for positive targets")
	}
}

func TestEvaluateReportTargetZeroSafe(t *testing.T) {
	r := model.MonthlyReport{
		ID:    "2027-01",
		Bulan: 1,
		Tahun: 2027,
		Indikator: []model.Indikator{
			{
				Kode: "IND-1",
				Kegiatan: []model.Kegiatan{
					{Kode: "K1", Target: 0, Realisasi: 5},
					{Kode: "K2", Target: 10, Realisasi: 10},
				},
			},
		},
	}
	s := EvaluateReport(r)
	if !s.HasWarning {
		t.Fatalf("expected warning for zero target")
	}
	if !almostEqual(s.Indikator[0].Subtotal, 50.0, 1e-5) {
		t.Fatalf("expected subtotal 50, got %.4f", s.Indikator[0].Subtotal)
	}
	if s.Predikat != "(Buruk)" {
		t.Fatalf("expected (Buruk) at 50.0, got %s", s.Predikat)
	}
}

func TestPredikatBoundaries(t *testing.T) {
	cases := []struct {
		score float64
		want  string
	}{
		{0, "(Buruk)"},
		{50, "(Buruk)"},
		{50.01, "(Sedang)"},
		{60, "(Sedang)"},
		{60.01, "(Cukup)"},
		{75, "(Cukup)"},
		{75.01, "(Baik)"},
		{90.99, "(Baik)"},
		{91, "(Sangat Baik)"},
		{120, "(Sangat Baik)"},
	}
	for _, tc := range cases {
		if got := Predikat(tc.score); got != tc.want {
			t.Errorf("Predikat(%.2f) = %s, want %s", tc.score, got, tc.want)
		}
	}
}

func TestDefaultTanggalTTD(t *testing.T) {
	// 31 Jan 2027 adalah Minggu -> hari kerja terakhir Jumat 29 Januari 2027
	got := DefaultTanggalTTD("Pagar Alam", 2027, 1)
	if got != "Pagar Alam, 29 Januari 2027" {
		t.Fatalf("unexpected date: %q", got)
	}
	// 31 Des 2026 adalah Kamis
	gotDec := DefaultTanggalTTD("Pagar Alam", 2026, 12)
	if gotDec != "Pagar Alam, 31 Desember 2026" {
		t.Fatalf("unexpected dec date: %q", gotDec)
	}
}

func TestDefaultTanggalPK(t *testing.T) {
	// 2 Jan 2026 adalah Jumat
	if got := DefaultTanggalPK("Pagar Alam", 2026); got != "Pagar Alam, 2 Januari 2026" {
		t.Fatalf("expected 2 Januari 2026, got %q", got)
	}
	// 2 Jan 2027 adalah Sabtu -> geser ke Senin 4 Januari 2027
	if got := DefaultTanggalPK("Pagar Alam", 2027); got != "Pagar Alam, 4 Januari 2027" {
		t.Fatalf("expected 4 Januari 2027, got %q", got)
	}
	// 2 Jan 2028 adalah Minggu -> geser ke Senin 3 Januari 2028
	if got := DefaultTanggalPK("Pagar Alam", 2028); got != "Pagar Alam, 3 Januari 2028" {
		t.Fatalf("expected 3 Januari 2028, got %q", got)
	}
}
