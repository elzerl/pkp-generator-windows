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

	// Verifikasi perbaikan layout sheet PK & tema Modern Navy & Emas
	if c12, _ := f.GetCellValue("PK", "C12"); c12 != "(3)" {
		t.Fatalf("expected PK!C12='(3)', got %q", c12)
	}
	if t10, _ := f.GetCellValue("PK", "T10"); !strings.Contains(t10, "PAGU ANGGARAN") {
		t.Fatalf("expected PK!T10 to contain 'PAGU ANGGARAN', got %q", t10)
	}
	wantMonths := [12]string{"JAN", "FEB", "MAR", "APR", "MEI", "JUN", "JUL", "AGU", "SEP", "OKT", "NOV", "DES"}
	for i, wm := range wantMonths {
		col, _ := excelizeCol(8 + i)
		if got, _ := f.GetCellValue("PK", col+"11"); got != wm {
			t.Fatalf("expected PK!%s11=%q, got %q", col, wm, got)
		}
	}
	if e13FmtID, err := f.GetCellStyle("PK", "E13"); err == nil {
		stObj, err := f.GetStyle(e13FmtID)
		if err != nil || stObj.CustomNumFmt == nil || *stObj.CustomNumFmt != `0"%"` {
			t.Fatalf("expected PK!E13 custom num fmt 0\"%%\", got %+v err=%v", stObj.CustomNumFmt, err)
		}
	}
	if chk, _ := f.GetCellValue("PK", "H13"); chk != "✓" {
		t.Fatalf("expected PK!H13='✓' (12 months active default), got %q", chk)
	}
	if hdrStyleID, err := f.GetCellStyle("PK", "A10"); err == nil {
		stObj, err := f.GetStyle(hdrStyleID)
		if err != nil || stObj.Fill.Color == nil || len(stObj.Fill.Color) == 0 || !strings.EqualFold(stObj.Fill.Color[0], "1B365D") {
			t.Fatalf("expected Modern Navy header fill #1B365D on PK!A10, got %+v err=%v", stObj.Fill.Color, err)
		}
	}
	if banStyleID, err := f.GetCellStyle("PCKA.SDMA", "A11"); err == nil {
		stObj, err := f.GetStyle(banStyleID)
		if err != nil || stObj.Fill.Color == nil || len(stObj.Fill.Color) == 0 || !strings.EqualFold(stObj.Fill.Color[0], "FEF3C7") {
			t.Fatalf("expected Warm Gold banner fill #FEF3C7 on PCKA.SDMA!A11, got %+v err=%v", stObj.Fill.Color, err)
		}
	}
}

func TestGenerateWorkbookRawModePreservesInputAndA4(t *testing.T) {
	data := store.DefaultAppData()
	rep := data.Reports[0]
	rep.PejabatPenilai.Nama = "HERDIANSAH, S.H."
	rep.Pegawai.PangkatGol = "Pengatur  (II/c)"
	rep.Indikator[0].PKBulanChecklist[0] = false
	cfg := model.PrintConfig{PaperSize: "a4", Orientation: "portrait", FitMode: "fit_width", WritingStandard: "raw", ExcelTheme: "classic_bw"}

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
	// Verifikasi checklist tidak aktif menjadi '–' dan tema classic_bw memakai #ECEFF1
	if h13, _ := f.GetCellValue("PK", "H13"); h13 != "–" {
		t.Fatalf("expected unchecked PK!H13='–', got %q", h13)
	}
	if hdrStyleID, err := f.GetCellStyle("PK", "A10"); err == nil {
		stObj, err := f.GetStyle(hdrStyleID)
		if err != nil || len(stObj.Fill.Color) == 0 || !strings.EqualFold(stObj.Fill.Color[0], "ECEFF1") {
			t.Fatalf("expected Classic B&W header fill #ECEFF1 on PK!A10, got %+v err=%v", stObj.Fill.Color, err)
		}
	}
}

func TestUnlockedHeightMultiPageAndAutoMode(t *testing.T) {
	data := store.DefaultAppData()
	rep := data.Reports[0]

	// Default FitMode kosong -> dinormalisasi ke fit_width (FitToWidth=1, FitToHeight=0 = tidak dikunci)
	f, err := GenerateWorkbook(rep, model.PrintConfig{PaperSize: "folio", Orientation: "landscape"})
	if err != nil {
		t.Fatalf("GenerateWorkbook failed: %v", err)
	}
	for _, sh := range f.GetSheetList() {
		props, _ := f.GetSheetProps(sh)
		if props.FitToPage == nil || !*props.FitToPage {
			t.Fatalf("%s expected FitToPage=true", sh)
		}
		layout, _ := f.GetPageLayout(sh)
		if layout.FitToWidth == nil || *layout.FitToWidth != 1 {
			t.Fatalf("%s expected FitToWidth=1, got %v", sh, layout.FitToWidth)
		}
		if layout.FitToHeight == nil || *layout.FitToHeight != 0 {
			t.Fatalf("%s expected FitToHeight=0 (unlocked), got %v", sh, layout.FitToHeight)
		}
	}
	foundPKTitle, foundRekapTitle := false, false
	for _, dn := range f.GetDefinedName() {
		if dn.Name == "_xlnm.Print_Titles" && dn.Scope == "PK" && dn.RefersTo == "PK!$10:$12" {
			foundPKTitle = true
		}
		if dn.Name == "_xlnm.Print_Titles" && dn.Scope == "REKAP" && dn.RefersTo == "REKAP!$8:$9" {
			foundRekapTitle = true
		}
	}
	_ = f.Close()
	if !foundPKTitle || !foundRekapTitle {
		t.Fatalf("missing Print_Titles defined names: PK=%v REKAP=%v", foundPKTitle, foundRekapTitle)
	}

	// Mode "auto": FitToPage=false (bebas lebar & tinggi pada 100%)
	fAuto, err := GenerateWorkbook(rep, model.PrintConfig{PaperSize: "a4", Orientation: "portrait", FitMode: "auto"})
	if err != nil {
		t.Fatalf("GenerateWorkbook auto failed: %v", err)
	}
	defer func() { _ = fAuto.Close() }()
	props, _ := fAuto.GetSheetProps("PCKA.SDMA")
	if props.FitToPage != nil && *props.FitToPage {
		t.Fatalf("expected FitToPage=false in auto mode")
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
