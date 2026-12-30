package excel

import (
	"math"
	"strconv"
	"strings"
	"testing"

	"pkp-generator/internal/model"
	"pkp-generator/internal/store"
)

func TestGenerateWorkbookAlbaitDesember2026FolioKBBIBKN(t *testing.T) {
	data := store.DefaultAppData()
	rep := data.Reports[0]
	// Simulasi input non-baku agar teruji normalisasi otomatis KBBI/EYD V & BKN
	rep.Pegawai.NIP = "19910511 2025 06 1005"
	rep.Pegawai.PangkatGol = "Pengatur  (II/c)"
	rep.PejabatPenilai.Nama = "HERDIANSAH, S.H."
	rep.PejabatPenilai.NIP = "19840525 201212 1 010"
	rep.Indikator[0].Nama = "Pelaksanaan Pemeriksaan dan Penelaah Kelengkapan Berkas Permohonan Ijin Penyitaan"

	cfg := model.PrintConfig{PaperSize: "folio", Orientation: "landscape", FitMode: "fit_one_page", WritingStandard: "kbbi_bkn"}

	f, err := GenerateWorkbook(rep, cfg)
	if err != nil {
		t.Fatalf("GenerateWorkbook failed: %v", err)
	}
	defer func() { _ = f.Close() }()

	// Pastikan urutan 3 sheet tepat
	sheets := f.GetSheetList()
	if len(sheets) != 3 || sheets[0] != "PK" || sheets[1] != "REKAP" || sheets[2] != "PCKA.SDMA" {
		t.Fatalf("unexpected sheet list: %v", sheets)
	}

	// Verifikasi FitToPage & PaperSize = 14 (Folio/F4) pada ketiga sheet
	for _, sh := range sheets {
		props, err := f.GetSheetProps(sh)
		if err != nil || props.FitToPage == nil || !*props.FitToPage {
			t.Fatalf("%s expected FitToPage=true", sh)
		}
		layout, err := f.GetPageLayout(sh)
		if err != nil || layout.Size == nil || *layout.Size != 14 {
			t.Fatalf("%s expected Folio paperSize=14, got %v", sh, layout.Size)
		}
		if layout.FitToWidth == nil || *layout.FitToWidth != 1 || layout.FitToHeight == nil || *layout.FitToHeight != 1 {
			t.Fatalf("%s expected FitToWidth=1 FitToHeight=1", sh)
		}
	}

	// Verifikasi aturan KBBI / EYD V / BKN / ANRI pada PCKA.SDMA
	pangkatLbl, _ := f.GetCellValue("PCKA.SDMA", "B7")
	if pangkatLbl != "Pangkat/Golongan Ruang" {
		t.Fatalf("expected B7='Pangkat/Golongan Ruang', got %q", pangkatLbl)
	}
	pangkatVal, _ := f.GetCellValue("PCKA.SDMA", "C7")
	if pangkatVal != "Pengatur, II/c" {
		t.Fatalf("expected C7='Pengatur, II/c', got %q", pangkatVal)
	}
	nipVal, _ := f.GetCellValue("PCKA.SDMA", "C6")
	if nipVal != "199105112025061005" {
		t.Fatalf("expected C6 contiguous 18-digit NIP, got %q", nipVal)
	}
	indBanner, _ := f.GetCellValue("PCKA.SDMA", "A11")
	if !strings.Contains(indBanner, "Penelaahan Kelengkapan") || !strings.Contains(indBanner, "Izin Penyitaan") {
		t.Fatalf("expected KBBI/EYD V Indikator banner, got %q", indBanner)
	}

	// Verifikasi tanda tangan ANRI 5/2021 (Title Case Bold TANPA underline + NIP tanpa titik/spasi)
	pckaRows, _ := f.GetRows("PCKA.SDMA")
	foundSigName := false
	foundSigNIP := false
	foundDiAtas := false
	for rIdx, r := range pckaRows {
		for cIdx, c := range r {
			if c == "Herdiansah, S.H." {
				foundSigName = true
				col, _ := excelizeCol(cIdx + 1)
				styleID, _ := f.GetCellStyle("PCKA.SDMA", col+strconv.Itoa(rIdx+1))
				stObj, err := f.GetStyle(styleID)
				if err == nil && stObj.Font != nil && stObj.Font.Underline != "" {
					t.Fatalf("expected ANRI signature without underline, got underline=%q", stObj.Font.Underline)
				}
			}
			if c == "NIP 198405252012121010" {
				foundSigNIP = true
			}
			if strings.Contains(c, "lampiran di atas") {
				foundDiAtas = true
			}
		}
	}
	if !foundSigName || !foundSigNIP || !foundDiAtas {
		t.Fatalf("missing KBBI/BKN/ANRI checks: sigName=%v sigNIP=%v diAtas=%v", foundSigName, foundSigNIP, foundDiAtas)
	}

	// Pastikan tidak ada jargon teknis (#DIV/0!, DIV/0, terhubung otomatis) di seluruh sheet & catatan #10 sudah rapi
	foundNote10 := false
	for _, sh := range sheets {
		rows, _ := f.GetRows(sh)
		for rIdx, r := range rows {
			for cIdx, c := range r {
				if strings.Contains(c, "#DIV/0!") || strings.Contains(c, "DIV/0") || strings.Contains(strings.ToLower(c), "terhubung otomatis") {
					t.Fatalf("unexpected technical jargon in %s R%dC%d: %q", sh, rIdx+1, cIdx+1, c)
				}
				if sh == "PCKA.SDMA" && strings.Contains(c, "10. Pada kolom 10 diisi persentase kualitas/mutu capaian kinerja") {
					foundNote10 = true
				}
			}
		}
	}
	if !foundNote10 {
		t.Fatalf("expected updated PCKA.SDMA footnote #10 not found")
	}

	// Verifikasi nilai rumus PCKA.SDMA & REKAP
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
	checkFloat("PCKA.SDMA", "M33", 97.5)
	checkFloat("REKAP", "G10", 97.5)

	predVal, err := f.CalcCellValue("PCKA.SDMA", "M34")
	if err != nil || predVal != "(Sangat Baik)" {
		t.Fatalf("expected (Sangat Baik), got %q (err=%v)", predVal, err)
	}
	h10Val, err := f.CalcCellValue("REKAP", "H10")
	if err == nil && h10Val != "Sangat Baik" {
		t.Fatalf("expected REKAP!H10='Sangat Baik', got %q", h10Val)
	}
}

func TestGenerateWorkbookRawModePreservesInputAndA4(t *testing.T) {
	data := store.DefaultAppData()
	rep := data.Reports[0]
	rep.PejabatPenilai.Nama = "HERDIANSAH, S.H."
	rep.Pegawai.PangkatGol = "Pengatur  (II/c)"
	cfg := model.PrintConfig{PaperSize: "a4", Orientation: "portrait", FitMode: "fit_width", WritingStandard: "raw"}

	f, err := GenerateWorkbook(rep, cfg)
	if err != nil {
		t.Fatalf("GenerateWorkbook failed: %v", err)
	}
	defer func() { _ = f.Close() }()

	pangkatVal, _ := f.GetCellValue("PCKA.SDMA", "C7")
	if pangkatVal != "Pengatur  (II/c)" {
		t.Fatalf("expected raw mode to preserve pangkat, got %q", pangkatVal)
	}
	layout, _ := f.GetPageLayout("PCKA.SDMA")
	if layout.Size == nil || *layout.Size != 9 {
		t.Fatalf("expected A4 paperSize=9, got %v", layout.Size)
	}
	if layout.Orientation == nil || *layout.Orientation != "portrait" {
		t.Fatalf("expected portrait orientation")
	}
}

func excelizeCol(n int) (string, error) {
	res := ""
	for n > 0 {
		n--
		res = string(rune('A'+(n%26))) + res
		n /= 26
	}
	return res, nil
}
