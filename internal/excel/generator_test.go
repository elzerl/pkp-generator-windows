package excel

import (
	"math"
	"strconv"
	"strings"
	"testing"

	"pkp-generator/internal/model"
	"pkp-generator/internal/store"
)

func TestGenerateWorkbookAlbaitDesember2026(t *testing.T) {
	data := store.DefaultAppData()
	rep := data.Reports[0]

	f, err := GenerateWorkbook(rep)
	if err != nil {
		t.Fatalf("GenerateWorkbook failed: %v", err)
	}
	defer func() { _ = f.Close() }()

	// Pastikan urutan 3 sheet tepat
	sheets := f.GetSheetList()
	if len(sheets) != 3 || sheets[0] != "PK" || sheets[1] != "REKAP" || sheets[2] != "PCKA.SDMA" {
		t.Fatalf("unexpected sheet list: %v", sheets)
	}

	// Verifikasi nilai rumus PCKA.SDMA
	checkFloat := func(sheet, cell string, want float64) {
		valStr, err := f.CalcCellValue(sheet, cell)
		if err != nil {
			t.Fatalf("CalcCellValue(%s!%s) error: %v", sheet, cell, err)
		}
		got, err := strconv.ParseFloat(valStr, 64)
		if err != nil {
			t.Fatalf("ParseFloat(%s!%s=%q) error: %v", sheet, cell, valStr, err)
		}
		if math.Abs(got-want) > 0.01 {
			t.Fatalf("%s!%s = %.6f, want %.6f", sheet, cell, got, want)
		}
	}

	checkFloat("PCKA.SDMA", "M18", 86.67)
	checkFloat("PCKA.SDMA", "M26", 108.33)
	checkFloat("PCKA.SDMA", "M32", 97.5)
	checkFloat("REKAP", "G10", 97.5)

	// Verifikasi rumus predikat & cross-sheet
	predFormula, _ := f.GetCellFormula("PCKA.SDMA", "M33")
	if !strings.Contains(predFormula, "(Sangat Baik)") {
		t.Fatalf("unexpected predikat formula: %q", predFormula)
	}
	predVal, err := f.CalcCellValue("PCKA.SDMA", "M33")
	if err != nil {
		t.Fatalf("CalcCellValue predikat error: %v", err)
	}
	if predVal != "(Sangat Baik)" {
		t.Fatalf("expected (Sangat Baik), got %q", predVal)
	}

	h10Formula, _ := f.GetCellFormula("REKAP", "H10")
	if !strings.Contains(h10Formula, "PCKA.SDMA") || !strings.Contains(h10Formula, "SUBSTITUTE") {
		t.Fatalf("expected cross-sheet SUBSTITUTE formula in REKAP!H10, got %q", h10Formula)
	}
	h10Val, err := f.CalcCellValue("REKAP", "H10")
	if err == nil && h10Val != "Sangat Baik" {
		t.Fatalf("expected REKAP!H10='Sangat Baik', got %q", h10Val)
	}

	// Pastikan A18 punya label NILAI CAPAIAN KINERJA
	a18, _ := f.GetCellValue("PCKA.SDMA", "A18")
	if a18 != "NILAI CAPAIAN KINERJA" {
		t.Fatalf("expected A18='NILAI CAPAIAN KINERJA', got %q", a18)
	}

	// Pastikan catatan kaki tidak duplikat (hanya 1 "Catatan :")
	catatanCount := 0
	pckaRows, _ := f.GetRows("PCKA.SDMA")
	for _, r := range pckaRows {
		for _, c := range r {
			if strings.TrimSpace(c) == "Catatan :" {
				catatanCount++
			}
		}
	}
	if catatanCount != 1 {
		t.Fatalf("expected exactly 1 'Catatan :' block in PCKA.SDMA, got %d", catatanCount)
	}

	// Pastikan Print Area ketiga sheet ada
	defined := f.GetDefinedName()
	if len(defined) < 3 {
		t.Fatalf("expected 3 print area defined names, got %d (%+v)", len(defined), defined)
	}
}

func TestGenerateWorkbookTargetZeroAndDynamicIndicators(t *testing.T) {
	data := store.DefaultAppData()
	rep := data.Reports[0]
	rep.Bulan = 1
	rep.Tahun = 2027
	rep.ID = "2027-01"
	// Set target 0 pada K1 dan tambah indikator ke-3
	rep.Indikator[0].Kegiatan[0].Target = 0
	rep.Indikator[0].Kegiatan[0].Realisasi = 5
	rep.Indikator = append(rep.Indikator, model.Indikator{
		Kode:            "IND-3",
		Nama:            "Pengelolaan Arsip Elektronik Perkara",
		SasaranKegiatan: rep.Indikator[0].SasaranKegiatan,
		PKTargetMutu:    100,
		PKSatuan:        "Berkas",
		Kegiatan: []model.Kegiatan{
			{Kode: "K7", Uraian: "Scanning berkas perkara", Target: 10, Satuan: "berkas", Realisasi: 10},
		},
	})

	f, err := GenerateWorkbook(rep)
	if err != nil {
		t.Fatalf("GenerateWorkbook failed: %v", err)
	}
	defer func() { _ = f.Close() }()

	// Pastikan rumus K1 di L15 memakai IFERROR dan evaluasi = 0
	l15Formula, _ := f.GetCellFormula("PCKA.SDMA", "L15")
	if !strings.HasPrefix(l15Formula, "IFERROR(") {
		t.Fatalf("expected IFERROR formula, got %q", l15Formula)
	}
	l15Val, err := f.CalcCellValue("PCKA.SDMA", "L15")
	if err != nil {
		t.Fatalf("CalcCellValue L15 error: %v", err)
	}
	if l15Val != "0" && l15Val != "0.00" {
		t.Fatalf("expected 0/0.00 from IFERROR, got %q", l15Val)
	}
	// Pastikan header rekap memuat kata "TIGA"
	foundTiga := false
	rows, _ := f.GetRows("PCKA.SDMA")
	for _, row := range rows {
		for _, cell := range row {
			if strings.Contains(cell, "DIBAGI TIGA") {
				foundTiga = true
			}
		}
	}
	if !foundTiga {
		t.Fatalf("expected dynamic header containing 'DIBAGI TIGA' for 3 indicators")
	}
}
