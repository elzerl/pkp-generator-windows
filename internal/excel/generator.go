package excel

import (
	"bytes"
	"fmt"
	"math"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/xuri/excelize/v2"

	"pkp-generator/internal/calc"
	"pkp-generator/internal/model"
)

const (
	sheetPK    = "PK"
	sheetRekap = "REKAP"
	sheetPCKA  = "PCKA.SDMA"
)

type styles struct {
	title          int
	subTitle       int
	bulanLabel     int
	bulanDate      int
	rekapDate      int
	idNo           int
	idLabel        int
	idVal          int
	idValWrap      int
	skHeader       int
	indBanner      int
	rekapBanner    int
	tblHdr         int
	tblHdrWrap     int
	tblHdrBotDbl   int
	tblHdrTopDbl   int
	tblHdrNum      int
	tblHdrNumWrap  int
	cellCenter     int
	cellCenterWrap int
	cellLeftWrap   int
	cellScore      int
	cellInt        int
	subLabel       int
	subScore       int
	recapNo        int
	recapName      int
	recapScore     int
	finalLabel     int
	finalScore     int
	predikat       int
	sigCenter      int
	sigLeft        int
	footBold       int
	footText       int
	pkMetaLabel    int
	pkMetaVal      int
	pkMetaValWrap  int
	pkHdrNum       int
	pkHdrNumWrap   int
	pkSasaran      int
	pkIndikator    int
	pkCheck        int
	rekapScoreInt  int
}

func boolPtr(b bool) *bool { return &b }
func intPtr(i int) *int    { return &i }
func floatPtr(f float64) *float64 {
	return &f
}
func strPtr(s string) *string { return &s }

func buildStyles(f *excelize.File) (styles, error) {
	var st styles
	var err error
	must := func(s *excelize.Style) int {
		if err != nil {
			return 0
		}
		id, e := f.NewStyle(s)
		if e != nil {
			err = e
			return 0
		}
		return id
	}

	thinAll := []excelize.Border{
		{Type: "left", Color: "000000", Style: 1},
		{Type: "right", Color: "000000", Style: 1},
		{Type: "top", Color: "000000", Style: 1},
		{Type: "bottom", Color: "000000", Style: 1},
	}
	thinSides := []excelize.Border{
		{Type: "left", Color: "000000", Style: 1},
		{Type: "right", Color: "000000", Style: 1},
	}
	thinSidesBot := []excelize.Border{
		{Type: "left", Color: "000000", Style: 1},
		{Type: "right", Color: "000000", Style: 1},
		{Type: "bottom", Color: "000000", Style: 1},
	}
	thinTopBot := []excelize.Border{
		{Type: "top", Color: "000000", Style: 1},
		{Type: "bottom", Color: "000000", Style: 1},
	}
	bottomThin := []excelize.Border{
		{Type: "bottom", Color: "000000", Style: 1},
	}
	hdrBotDbl := []excelize.Border{
		{Type: "left", Color: "000000", Style: 1},
		{Type: "right", Color: "000000", Style: 1},
		{Type: "top", Color: "000000", Style: 1},
		{Type: "bottom", Color: "000000", Style: 6},
	}
	hdrTopDbl := []excelize.Border{
		{Type: "left", Color: "000000", Style: 1},
		{Type: "right", Color: "000000", Style: 1},
		{Type: "top", Color: "000000", Style: 6},
		{Type: "bottom", Color: "000000", Style: 1},
	}
	rowTopDbl := []excelize.Border{
		{Type: "left", Color: "000000", Style: 1},
		{Type: "right", Color: "000000", Style: 1},
		{Type: "top", Color: "000000", Style: 6},
		{Type: "bottom", Color: "000000", Style: 1},
	}

	fillGray := excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"F2F2F2"}}
	fillOrange := excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"FAC090"}}
	fillYellow := excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"FFFF00"}}

	st.title = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Antique Olive Compact", Size: 12},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	st.subTitle = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Antique Olive Compact", Size: 12},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	st.bulanLabel = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})
	st.bulanDate = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10},
		NumFmt:    17,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	st.rekapDate = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10},
		NumFmt:    17,
		Border:    thinAll,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})
	st.idNo = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10},
		Border:    thinAll,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	st.idLabel = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10},
		Border:    thinAll,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})
	st.idVal = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10},
		Border:    thinAll,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})
	st.idValWrap = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10},
		Border:    thinAll,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true},
	})
	st.skHeader = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 9},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})
	st.indBanner = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10, Bold: true},
		Fill:      fillOrange,
		Border:    bottomThin,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true},
	})
	st.rekapBanner = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10, Bold: true},
		Fill:      fillYellow,
		Border:    thinTopBot,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})
	st.tblHdr = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10},
		Fill:      fillGray,
		Border:    thinAll,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	st.tblHdrWrap = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10},
		Fill:      fillGray,
		Border:    thinAll,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	st.tblHdrBotDbl = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10},
		Fill:      fillGray,
		Border:    hdrBotDbl,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	st.tblHdrTopDbl = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10},
		Fill:      fillGray,
		Border:    hdrTopDbl,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	st.tblHdrNum = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10},
		Fill:      fillGray,
		Border:    hdrTopDbl,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	st.tblHdrNumWrap = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10},
		Fill:      fillGray,
		Border:    hdrTopDbl,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	st.cellCenter = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10},
		Border:    thinAll,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	st.cellCenterWrap = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10},
		Border:    thinAll,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	st.cellLeftWrap = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10},
		Border:    thinAll,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true},
	})
	st.cellScore = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10},
		NumFmt:    2,
		Border:    thinAll,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	st.cellInt = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10},
		NumFmt:    3,
		Border:    thinAll,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	st.subLabel = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10, Bold: true},
		Fill:      fillGray,
		Border:    thinAll,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	st.subScore = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10, Bold: true},
		Fill:      fillGray,
		NumFmt:    2,
		Border:    thinSidesBot,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	st.recapNo = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10},
		Border:    rowTopDbl,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	st.recapName = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10},
		Border:    rowTopDbl,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true},
	})
	st.recapScore = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10},
		NumFmt:    2,
		Border:    thinSidesBot,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	st.finalLabel = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10, Bold: true},
		Fill:      fillGray,
		Border:    thinAll,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	st.finalScore = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10, Bold: true},
		Fill:      fillGray,
		NumFmt:    2,
		Border:    thinSidesBot,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	st.predikat = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 12, Bold: true},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	st.sigCenter = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	st.sigLeft = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})
	st.footBold = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 8, Bold: true, Color: "000000"},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})
	st.footText = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 8, Color: "000000"},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})
	st.pkMetaLabel = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 9},
		Border:    thinAll,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})
	st.pkMetaVal = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 9},
		Border:    thinAll,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})
	st.pkMetaValWrap = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 9},
		Border:    thinAll,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true},
	})
	st.pkHdrNum = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10, Italic: true},
		Border:    thinAll,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	st.pkHdrNumWrap = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10, Italic: true},
		Border:    thinAll,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	st.pkSasaran = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10},
		Border:    thinAll,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true},
	})
	st.pkIndikator = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10},
		Border:    thinAll,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true},
	})
	st.pkCheck = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10},
		Border:    thinAll,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	st.rekapScoreInt = must(&excelize.Style{
		Font:      &excelize.Font{Family: "Arial Narrow", Size: 10},
		NumFmt:    2,
		Border:    thinSides,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	_ = st.rekapScoreInt
	return st, err
}

// GenerateWorkbook membangun workbook Excel 3 sheet resmi (PK, REKAP, PCKA.SDMA) dengan rumus hidup.
func GenerateWorkbook(report model.MonthlyReport) (*excelize.File, error) {
	f := excelize.NewFile()

	// Buat 3 sheet berurutan persis seperti template resmi MA RI
	if _, err := f.NewSheet(sheetPK); err != nil {
		return nil, err
	}
	if _, err := f.NewSheet(sheetRekap); err != nil {
		return nil, err
	}
	pckaIdx, err := f.NewSheet(sheetPCKA)
	if err != nil {
		return nil, err
	}
	if err := f.DeleteSheet("Sheet1"); err != nil {
		return nil, err
	}
	f.SetActiveSheet(pckaIdx)

	// Pastikan Microsoft Excel otomatis hitung ulang seluruh rumus saat file dibuka
	if err := f.SetCalcProps(&excelize.CalcPropsOptions{FullCalcOnLoad: boolPtr(true)}); err != nil {
		return nil, err
	}

	st, err := buildStyles(f)
	if err != nil {
		return nil, err
	}

	// Build PCKA.SDMA terlebih dahulu agar koordinat finalRow & predRow pasti untuk cross-sheet REKAP
	finalRow, predRow, pckaLastRow, err := buildPCKASheet(f, st, report)
	if err != nil {
		return nil, err
	}
	rekapLastRow, err := buildRekapSheet(f, st, report, finalRow, predRow)
	if err != nil {
		return nil, err
	}
	pkLastRow, err := buildPKSheet(f, st, report)
	if err != nil {
		return nil, err
	}

	// Print Area per sheet (single quotes pada PCKA.SDMA karena mengandung titik)
	for _, pa := range []struct {
		scope string
		ref   string
	}{
		{sheetPK, fmt.Sprintf("%s!$A$1:$T$%d", sheetPK, pkLastRow)},
		{sheetRekap, fmt.Sprintf("%s!$A$1:$H$%d", sheetRekap, rekapLastRow)},
		{sheetPCKA, fmt.Sprintf("'%s'!$A$1:$M$%d", sheetPCKA, pckaLastRow)},
	} {
		if err := f.SetDefinedName(&excelize.DefinedName{
			Name:     "_xlnm.Print_Area",
			RefersTo: pa.ref,
			Scope:    pa.scope,
		}); err != nil {
			return nil, err
		}
	}

	return f, nil
}

// GenerateBytes mengembalikan file .xlsx siap unduh dalam []byte.
func GenerateBytes(report model.MonthlyReport) ([]byte, error) {
	f, err := GenerateWorkbook(report)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()
	var buf bytes.Buffer
	if err := f.Write(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// DefaultFilename membentuk nama file output rapi.
func DefaultFilename(r model.MonthlyReport) string {
	nama := strings.TrimSpace(r.Pegawai.Nama)
	if nama == "" {
		nama = "Pegawai"
	}
	replacer := strings.NewReplacer(" ", "_", "/", "-", "\\", "-", ":", "-", "*", "", "?", "", "\"", "", "<", "", ">", "", "|", "")
	nama = replacer.Replace(nama)
	return fmt.Sprintf("PKP_%s_%d_%s.xlsx", calc.MonthName(r.Bulan), r.Tahun, nama)
}

func estimateRowHeight(text string, charsPerLine float64, minHeight float64) float64 {
	if charsPerLine <= 0 {
		charsPerLine = 55
	}
	lines := 0
	for _, para := range strings.Split(text, "\n") {
		n := float64(utf8.RuneCountInString(para))
		if n == 0 {
			lines++
		} else {
			lines += int(math.Ceil(n / charsPerLine))
		}
	}
	if lines < 1 {
		lines = 1
	}
	h := float64(lines)*13.5 + 8
	if h < minHeight {
		return minHeight
	}
	return h
}

func formatQuantity(v float64) any {
	if math.Abs(v-math.Round(v)) < 1e-9 {
		return int64(math.Round(v))
	}
	return v
}

func buildPCKASheet(f *excelize.File, st styles, report model.MonthlyReport) (finalRow int, predRow int, lastRow int, err error) {
	sh := sheetPCKA

	widths := map[string]float64{
		"A": 4.71, "B": 15, "C": 30.14, "D": 4.57, "E": 9,
		"F": 15.71, "G": 12.71, "H": 12.29, "I": 8.71,
		"J": 14.86, "K": 13.14, "L": 12.29, "M": 29.14,
	}
	for col, w := range widths {
		if err = f.SetColWidth(sh, col, col, w); err != nil {
			return
		}
	}

	// Baris judul & periode
	_ = f.MergeCell(sh, "A1", "M1")
	_ = f.SetCellValue(sh, "A1", "FORMULIR PENILAIAN CAPAIAN KINERJA BULANAN")
	_ = f.SetCellStyle(sh, "A1", "M1", st.title)
	_ = f.SetRowHeight(sh, 1, 18)

	_ = f.MergeCell(sh, "A2", "M2")
	_ = f.SetCellValue(sh, "A2", "PEGAWAI NEGERI SIPIL")
	_ = f.SetCellStyle(sh, "A2", "M2", st.subTitle)
	_ = f.SetRowHeight(sh, 2, 18)

	_ = f.SetCellValue(sh, "A3", "Bulan : ")
	_ = f.SetCellStyle(sh, "A3", "A3", st.bulanLabel)
	reportDate := time.Date(report.Tahun, time.Month(report.Bulan), 1, 0, 0, 0, 0, time.UTC)
	_ = f.SetCellValue(sh, "B3", reportDate)
	_ = f.SetCellStyle(sh, "B3", "B3", st.bulanDate)
	_ = f.SetRowHeight(sh, 3, 16)
	_ = f.SetRowHeight(sh, 4, 9)

	// Identitas pegawai
	idRows := []struct {
		no    int
		label string
		val   string
	}{
		{1, "Nama", report.Pegawai.Nama},
		{2, "NIP", report.Pegawai.NIP},
		{3, "Pangkat/Gol.Ruang", report.Pegawai.PangkatGol},
		{4, "Jabatan", report.Pegawai.Jabatan},
		{5, "Unit Kerja", report.Pegawai.UnitKerja},
	}
	for i, ir := range idRows {
		r := 5 + i
		_ = f.SetRowHeight(sh, r, 19.5)
		_ = f.MergeCell(sh, fmt.Sprintf("C%d", r), fmt.Sprintf("H%d", r))
		_ = f.SetCellValue(sh, fmt.Sprintf("A%d", r), ir.no)
		_ = f.SetCellValue(sh, fmt.Sprintf("B%d", r), ir.label)
		_ = f.SetCellValue(sh, fmt.Sprintf("C%d", r), ir.val)
		_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", r), fmt.Sprintf("A%d", r), st.idNo)
		_ = f.SetCellStyle(sh, fmt.Sprintf("B%d", r), fmt.Sprintf("B%d", r), st.idLabel)
		_ = f.SetCellStyle(sh, fmt.Sprintf("C%d", r), fmt.Sprintf("H%d", r), st.idValWrap)
	}
	_ = f.SetRowHeight(sh, 10, 9)

	row := 11
	type subInfo struct {
		nama   string
		subRow int
	}
	subInfos := make([]subInfo, 0, len(report.Indikator))

	for _, ind := range report.Indikator {
		// Banner Indikator Kinerja
		_ = f.MergeCell(sh, fmt.Sprintf("A%d", row), fmt.Sprintf("M%d", row))
		bannerText := "INDIKATOR KINERJA : " + strings.ToUpper(strings.TrimSpace(ind.Nama))
		_ = f.SetCellValue(sh, fmt.Sprintf("A%d", row), bannerText)
		_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", row), fmt.Sprintf("M%d", row), st.indBanner)
		_ = f.SetRowHeight(sh, row, estimateRowHeight(bannerText, 115, 24))
		row++

		// Header tabel 3 baris
		h1 := row
		h2 := row + 1
		h3 := row + 2
		_ = f.SetRowHeight(sh, h1, 22)
		_ = f.SetRowHeight(sh, h2, 24)
		_ = f.SetRowHeight(sh, h3, 21)

		_ = f.MergeCell(sh, fmt.Sprintf("A%d", h1), fmt.Sprintf("A%d", h2))
		_ = f.MergeCell(sh, fmt.Sprintf("B%d", h1), fmt.Sprintf("D%d", h2))
		_ = f.MergeCell(sh, fmt.Sprintf("E%d", h1), fmt.Sprintf("E%d", h2))
		_ = f.MergeCell(sh, fmt.Sprintf("F%d", h1), fmt.Sprintf("H%d", h1))
		_ = f.MergeCell(sh, fmt.Sprintf("I%d", h1), fmt.Sprintf("I%d", h2))
		_ = f.MergeCell(sh, fmt.Sprintf("J%d", h1), fmt.Sprintf("L%d", h1))
		_ = f.MergeCell(sh, fmt.Sprintf("M%d", h1), fmt.Sprintf("M%d", h2))

		_ = f.SetCellValue(sh, fmt.Sprintf("A%d", h1), "NO")
		_ = f.SetCellValue(sh, fmt.Sprintf("B%d", h1), "KEGIATAN TUGAS JABATAN")
		_ = f.SetCellValue(sh, fmt.Sprintf("E%d", h1), "AK")
		_ = f.SetCellValue(sh, fmt.Sprintf("F%d", h1), "TARGET")
		_ = f.SetCellValue(sh, fmt.Sprintf("I%d", h1), "AK")
		_ = f.SetCellValue(sh, fmt.Sprintf("J%d", h1), "REALISASI")
		_ = f.SetCellValue(sh, fmt.Sprintf("M%d", h1), "NILAI CAPAIAN KINERJA")

		_ = f.SetCellValue(sh, fmt.Sprintf("F%d", h2), "KUANT/OUTPUT")
		_ = f.SetCellValue(sh, fmt.Sprintf("G%d", h2), "SATUAN")
		_ = f.SetCellValue(sh, fmt.Sprintf("H%d", h2), "KUAL/MUTU")
		_ = f.SetCellValue(sh, fmt.Sprintf("J%d", h2), "KUANT/ OUTPUT")
		_ = f.SetCellValue(sh, fmt.Sprintf("K%d", h2), "SATUAN")
		_ = f.SetCellValue(sh, fmt.Sprintf("L%d", h2), "KUAL/MUTU")

		_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", h1), fmt.Sprintf("M%d", h2), st.tblHdrBotDbl)
		_ = f.SetCellStyle(sh, fmt.Sprintf("F%d", h1), fmt.Sprintf("H%d", h1), st.tblHdr)
		_ = f.SetCellStyle(sh, fmt.Sprintf("J%d", h1), fmt.Sprintf("L%d", h1), st.tblHdr)

		// Baris penomoran kolom (1)..(11)
		_ = f.MergeCell(sh, fmt.Sprintf("B%d", h3), fmt.Sprintf("D%d", h3))
		numCols := []struct {
			col string
			lbl string
		}{
			{"A", "(1)"}, {"B", "(2)"}, {"E", "(3)"}, {"F", "(4)"},
			{"G", "(5)"}, {"H", "(6)"}, {"I", "(7)"}, {"J", "(8)"},
			{"K", "(9)"}, {"L", "(10)"}, {"M", "(11)"},
		}
		for _, nc := range numCols {
			_ = f.SetCellValue(sh, fmt.Sprintf("%s%d", nc.col, h3), nc.lbl)
		}
		_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", h3), fmt.Sprintf("M%d", h3), st.tblHdrNum)

		row = h3 + 1
		startRow := row

		for idx, k := range ind.Kegiatan {
			_ = f.MergeCell(sh, fmt.Sprintf("B%d", row), fmt.Sprintf("D%d", row))
			_ = f.SetCellValue(sh, fmt.Sprintf("A%d", row), idx+1)
			_ = f.SetCellValue(sh, fmt.Sprintf("B%d", row), k.Uraian)
			_ = f.SetCellValue(sh, fmt.Sprintf("E%d", row), formatQuantity(k.AKTarget))
			_ = f.SetCellValue(sh, fmt.Sprintf("F%d", row), formatQuantity(k.Target))
			_ = f.SetCellValue(sh, fmt.Sprintf("G%d", row), k.Satuan)
			mutu := k.MutuTarget
			if mutu == 0 {
				mutu = 100
			}
			_ = f.SetCellValue(sh, fmt.Sprintf("H%d", row), formatQuantity(mutu))
			_ = f.SetCellValue(sh, fmt.Sprintf("I%d", row), formatQuantity(k.AKRealisasi))
			_ = f.SetCellValue(sh, fmt.Sprintf("J%d", row), formatQuantity(k.Realisasi))
			_ = f.SetCellValue(sh, fmt.Sprintf("K%d", row), k.Satuan)

			// Rumus aman bebas #DIV/0!
			_ = f.SetCellFormula(sh, fmt.Sprintf("L%d", row), fmt.Sprintf("IFERROR(J%d/F%d*100,0)", row, row))
			_ = f.SetCellFormula(sh, fmt.Sprintf("M%d", row), fmt.Sprintf("L%d", row))

			_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), st.cellCenter)
			_ = f.SetCellStyle(sh, fmt.Sprintf("B%d", row), fmt.Sprintf("D%d", row), st.cellLeftWrap)
			_ = f.SetCellStyle(sh, fmt.Sprintf("E%d", row), fmt.Sprintf("E%d", row), st.cellCenter)
			_ = f.SetCellStyle(sh, fmt.Sprintf("F%d", row), fmt.Sprintf("K%d", row), st.cellCenterWrap)
			_ = f.SetCellStyle(sh, fmt.Sprintf("L%d", row), fmt.Sprintf("M%d", row), st.cellScore)

			_ = f.SetRowHeight(sh, row, estimateRowHeight(k.Uraian, 54, 30))
			row++
		}
		endRow := row - 1

		// Subtotal Indikator — konsisten selalu ada label "NILAI CAPAIAN KINERJA"
		_ = f.MergeCell(sh, fmt.Sprintf("A%d", row), fmt.Sprintf("L%d", row))
		_ = f.SetCellValue(sh, fmt.Sprintf("A%d", row), "NILAI CAPAIAN KINERJA")
		_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", row), fmt.Sprintf("L%d", row), st.subLabel)
		if endRow >= startRow {
			_ = f.SetCellFormula(sh, fmt.Sprintf("M%d", row), fmt.Sprintf("IFERROR(AVERAGE(M%d:M%d),0)", startRow, endRow))
		} else {
			_ = f.SetCellValue(sh, fmt.Sprintf("M%d", row), 0)
		}
		_ = f.SetCellStyle(sh, fmt.Sprintf("M%d", row), fmt.Sprintf("M%d", row), st.subScore)
		_ = f.SetRowHeight(sh, row, 25)

		subInfos = append(subInfos, subInfo{nama: ind.Nama, subRow: row})
		row++
	}

	// Blok Rekapitulasi Capaian Kinerja Bulanan di bagian bawah
	bulanUpper := calc.MonthNameUpper(report.Bulan)
	_ = f.MergeCell(sh, fmt.Sprintf("A%d", row), fmt.Sprintf("M%d", row))
	_ = f.SetCellValue(sh, fmt.Sprintf("A%d", row), "REKAPITULASI PENILAIAN CAPAIAN KINERJA BULAN "+bulanUpper)
	_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", row), fmt.Sprintf("M%d", row), st.rekapBanner)
	_ = f.SetRowHeight(sh, row, 20)
	row++

	rh1 := row
	rh2 := row + 1
	_ = f.SetRowHeight(sh, rh1, 18)
	_ = f.SetRowHeight(sh, rh2, 18)
	_ = f.MergeCell(sh, fmt.Sprintf("A%d", rh1), fmt.Sprintf("A%d", rh2))
	_ = f.MergeCell(sh, fmt.Sprintf("B%d", rh1), fmt.Sprintf("L%d", rh2))
	_ = f.MergeCell(sh, fmt.Sprintf("M%d", rh1), fmt.Sprintf("M%d", rh2))
	_ = f.SetCellValue(sh, fmt.Sprintf("A%d", rh1), "NO")
	_ = f.SetCellValue(sh, fmt.Sprintf("B%d", rh1), "KEGIATAN TUGAS JABATAN")
	divLabel := fmt.Sprintf("NILAI CAPAIAN KINERJA (PENGHITUNGAN DIBAGI %s)", calc.NumberWordUpper(len(subInfos)))
	_ = f.SetCellValue(sh, fmt.Sprintf("M%d", rh1), divLabel)
	_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", rh1), fmt.Sprintf("M%d", rh2), st.tblHdrBotDbl)
	row = rh2 + 1

	recapStart := row
	for idx, si := range subInfos {
		_ = f.MergeCell(sh, fmt.Sprintf("B%d", row), fmt.Sprintf("L%d", row))
		_ = f.SetCellValue(sh, fmt.Sprintf("A%d", row), idx+1)
		_ = f.SetCellValue(sh, fmt.Sprintf("B%d", row), strings.ToUpper(strings.TrimSpace(si.nama)))
		_ = f.SetCellFormula(sh, fmt.Sprintf("M%d", row), fmt.Sprintf("M%d", si.subRow))
		if idx == 0 {
			_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), st.recapNo)
			_ = f.SetCellStyle(sh, fmt.Sprintf("B%d", row), fmt.Sprintf("L%d", row), st.recapName)
		} else {
			_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), st.cellCenter)
			_ = f.SetCellStyle(sh, fmt.Sprintf("B%d", row), fmt.Sprintf("L%d", row), st.cellLeftWrap)
		}
		_ = f.SetCellStyle(sh, fmt.Sprintf("M%d", row), fmt.Sprintf("M%d", row), st.recapScore)
		_ = f.SetRowHeight(sh, row, estimateRowHeight(si.nama, 110, 27))
		row++
	}
	recapEnd := row - 1

	finalRow = row
	_ = f.MergeCell(sh, fmt.Sprintf("A%d", finalRow), fmt.Sprintf("L%d", finalRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("A%d", finalRow), "HASIL CAPAIAN KINERJA BULAN "+bulanUpper)
	_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", finalRow), fmt.Sprintf("L%d", finalRow), st.finalLabel)
	if recapEnd >= recapStart {
		_ = f.SetCellFormula(sh, fmt.Sprintf("M%d", finalRow), fmt.Sprintf("IFERROR(AVERAGE(M%d:M%d),0)", recapStart, recapEnd))
	} else {
		_ = f.SetCellValue(sh, fmt.Sprintf("M%d", finalRow), 0)
	}
	_ = f.SetCellStyle(sh, fmt.Sprintf("M%d", finalRow), fmt.Sprintf("M%d", finalRow), st.finalScore)
	_ = f.SetRowHeight(sh, finalRow, 30)

	predRow = finalRow + 1
	predFormula := fmt.Sprintf(`IF(M%d<=50,"(Buruk)",IF(M%d<=60,"(Sedang)",IF(M%d<=75,"(Cukup)",IF(M%d<=90.99,"(Baik)","(Sangat Baik)"))))`, finalRow, finalRow, finalRow, finalRow)
	_ = f.SetCellFormula(sh, fmt.Sprintf("M%d", predRow), predFormula)
	_ = f.SetCellStyle(sh, fmt.Sprintf("M%d", predRow), fmt.Sprintf("M%d", predRow), st.predikat)
	_ = f.SetRowHeight(sh, predRow, 24)

	// Blok tanda tangan
	sigRow := predRow + 2
	_ = f.MergeCell(sh, fmt.Sprintf("J%d", sigRow), fmt.Sprintf("M%d", sigRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("J%d", sigRow), report.TanggalTTD)
	_ = f.SetCellStyle(sh, fmt.Sprintf("J%d", sigRow), fmt.Sprintf("M%d", sigRow), st.sigCenter)
	_ = f.SetRowHeight(sh, sigRow, 16)

	sigRow++
	_ = f.MergeCell(sh, fmt.Sprintf("J%d", sigRow), fmt.Sprintf("M%d", sigRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("J%d", sigRow), "Pejabat Penilai,")
	_ = f.SetCellStyle(sh, fmt.Sprintf("J%d", sigRow), fmt.Sprintf("M%d", sigRow), st.sigCenter)
	_ = f.SetRowHeight(sh, sigRow, 16)

	for i := 0; i < 3; i++ {
		_ = f.SetRowHeight(sh, sigRow+1+i, 16)
	}
	nameRow := sigRow + 4
	_ = f.MergeCell(sh, fmt.Sprintf("J%d", nameRow), fmt.Sprintf("M%d", nameRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("J%d", nameRow), report.PejabatPenilai.Nama)
	_ = f.SetCellStyle(sh, fmt.Sprintf("J%d", nameRow), fmt.Sprintf("M%d", nameRow), st.sigCenter)
	_ = f.SetRowHeight(sh, nameRow, 18)

	nipRow := nameRow + 1
	_ = f.MergeCell(sh, fmt.Sprintf("J%d", nipRow), fmt.Sprintf("M%d", nipRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("J%d", nipRow), formatNIPPrefix(report.PejabatPenilai.NIP))
	_ = f.SetCellStyle(sh, fmt.Sprintf("J%d", nipRow), fmt.Sprintf("M%d", nipRow), st.sigCenter)
	_ = f.SetRowHeight(sh, nipRow, 16)

	// Catatan kaki tunggal bersih (tanpa duplikasi teks putih tersembunyi)
	footRow := nipRow + 2
	notes := []struct {
		text string
		bold bool
	}{
		{"Catatan :", true},
		{"* AK Bagi PNS yang memangku jabatan fungsional tertentu", false},
		{"", false},
		{"Penjelasan pengisian terhadap lampiran diatas adalah sebagai berikut :", true},
		{"1. Pada kolom 1 diisi nomor urut", false},
		{"2. Pada kolom 2 diisi sasaran kegiatan terkait pelaksanaan tugas dan fungsi jabatan", false},
		{"3. Pada kolom 3 diisi dengan nilai angka kredit bagi yang memangku jabatan fungsional tertentu", false},
		{`4. Pada kolom 4 diisi dengan target capaian kinerja yang menggunakan ukuran kuantitas berupa "jumlah"`, false},
		{"5. Pada kolom 5 diisi dengan satuan dari hasil capaian kinerja target", false},
		{`6. Pada kolom 6 diisi dengan target capaian kinerja yang menggunakan ukuran kualitas berupa "persentase"`, false},
		{"7. Pada kolom 7 diisi dengan nilai angka kredit realisasi bagi yang memangku jabatan fungsional tertentu", false},
		{"8. Pada kolom 8 diisi dengan realisasi kuantitas hasil capaian kinerja dalam satu bulan", false},
		{"9. Pada kolom 9 diisi dengan satuan hasil capaian kinerja realisasi", false},
		{"10. Pada kolom 10 diisi dengan perhitungan persentase realisasi terhadap target (otomatis bebas #DIV/0!)", false},
		{"11. Pada kolom 11 diisi dengan nilai capaian kinerja yang dihitung otomatis per kegiatan dan dirata-ratakan", false},
	}
	for _, n := range notes {
		if n.text != "" {
			_ = f.SetCellValue(sh, fmt.Sprintf("A%d", footRow), n.text)
			if n.bold {
				_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", footRow), fmt.Sprintf("A%d", footRow), st.footBold)
			} else {
				_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", footRow), fmt.Sprintf("A%d", footRow), st.footText)
			}
		}
		_ = f.SetRowHeight(sh, footRow, 13)
		footRow++
	}
	lastRow = footRow - 1

	// Page setup Folio Landscape (paperSize 14, scale 79)
	_ = f.SetPageLayout(sh, &excelize.PageLayoutOptions{
		Size:        intPtr(14),
		Orientation: strPtr("landscape"),
		AdjustTo:    uintPtr(79),
	})
	_ = f.SetPageMargins(sh, &excelize.PageLayoutMarginsOptions{
		Left:         floatPtr(0.55),
		Right:        floatPtr(0.55),
		Top:          floatPtr(0.6),
		Bottom:       floatPtr(0.6),
		Header:       floatPtr(0.4),
		Footer:       floatPtr(0.4),
		Horizontally: boolPtr(true),
		Vertically:   boolPtr(true),
	})
	_ = f.SetSheetProps(sh, &excelize.SheetPropsOptions{})
	_ = f.SetSheetView(sh, 0, &excelize.ViewOptions{ShowGridLines: boolPtr(true)})

	return finalRow, predRow, lastRow, nil
}

func uintPtr(u uint) *uint { return &u }

func buildRekapSheet(f *excelize.File, st styles, report model.MonthlyReport, pckaFinalRow, pckaPredRow int) (lastRow int, err error) {
	sh := sheetRekap

	widths := map[string]float64{
		"A": 4.71, "B": 18.57, "C": 25.71, "D": 3.71,
		"E": 8.5, "F": 32.0, "G": 16.5, "H": 24.0,
	}
	for col, w := range widths {
		if err = f.SetColWidth(sh, col, col, w); err != nil {
			return
		}
	}

	_ = f.SetRowHeight(sh, 1, 10)
	_ = f.MergeCell(sh, "A2", "H2")
	_ = f.SetCellValue(sh, "A2", "FORMULIR REKAPITULASI PENILAIAN CAPAIAN KINERJA PEGAWAI")
	_ = f.SetCellStyle(sh, "A2", "H2", st.title)
	_ = f.SetRowHeight(sh, 2, 18)

	_ = f.MergeCell(sh, "A3", "H3")
	_ = f.SetCellValue(sh, "A3", "PEGAWAI NEGERI SIPIL")
	_ = f.SetCellStyle(sh, "A3", "H3", st.subTitle)
	_ = f.SetRowHeight(sh, 3, 18)
	_ = f.SetRowHeight(sh, 4, 10)

	// Bulan & Unit Kerja — sinkron otomatis dengan PCKA.SDMA
	_ = f.MergeCell(sh, "C5", "F5")
	_ = f.SetCellValue(sh, "A5", 1)
	_ = f.SetCellValue(sh, "B5", "Bulan")
	reportDate := time.Date(report.Tahun, time.Month(report.Bulan), 1, 0, 0, 0, 0, time.UTC)
	_ = f.SetCellValue(sh, "C5", reportDate)
	_ = f.SetCellStyle(sh, "A5", "A5", st.idNo)
	_ = f.SetCellStyle(sh, "B5", "B5", st.idLabel)
	_ = f.SetCellStyle(sh, "C5", "F5", st.rekapDate)
	_ = f.SetRowHeight(sh, 5, 19.5)

	unitSingkat := strings.TrimSpace(report.Pegawai.UnitKerjaSingkat)
	if unitSingkat == "" {
		unitSingkat = report.Pegawai.UnitKerja
	}
	_ = f.MergeCell(sh, "C6", "F6")
	_ = f.SetCellValue(sh, "A6", 2)
	_ = f.SetCellValue(sh, "B6", "Unit Kerja")
	_ = f.SetCellValue(sh, "C6", unitSingkat)
	_ = f.SetCellStyle(sh, "A6", "A6", st.idNo)
	_ = f.SetCellStyle(sh, "B6", "B6", st.idLabel)
	_ = f.SetCellStyle(sh, "C6", "F6", st.idValWrap)
	_ = f.SetRowHeight(sh, 6, 19.5)
	_ = f.SetRowHeight(sh, 7, 10)

	// Header tabel
	_ = f.MergeCell(sh, "B8", "D8")
	_ = f.SetCellValue(sh, "A8", "NO")
	_ = f.SetCellValue(sh, "B8", "NAMA / NIP")
	_ = f.SetCellValue(sh, "E8", "AK")
	_ = f.SetCellValue(sh, "F8", "JABATAN")
	_ = f.SetCellValue(sh, "G8", "CAPAIAN KINERJA")
	_ = f.SetCellValue(sh, "H8", "KETERANGAN")
	_ = f.SetCellStyle(sh, "A8", "H8", st.tblHdrWrap)
	_ = f.SetRowHeight(sh, 8, 22)

	_ = f.MergeCell(sh, "B9", "D9")
	for _, nc := range []struct{ c, l string }{
		{"A", "(1)"}, {"B", "(2)"}, {"E", "(3)"}, {"F", "(4)"}, {"G", "(5)"}, {"H", "(6)"},
	} {
		_ = f.SetCellValue(sh, nc.c+"9", nc.l)
	}
	_ = f.SetCellStyle(sh, "A9", "H9", st.tblHdrNum)
	_ = f.SetRowHeight(sh, 9, 22)

	// Baris 10: pegawai utama — rumus cross-sheet otomatis ke PCKA.SDMA
	_ = f.MergeCell(sh, "B10", "D10")
	namaNIP := strings.TrimSpace(report.Pegawai.Nama)
	if strings.TrimSpace(report.Pegawai.NIP) != "" {
		namaNIP += "\n" + formatNIPPrefix(report.Pegawai.NIP)
	}
	var totalAK float64
	for _, ind := range report.Indikator {
		for _, k := range ind.Kegiatan {
			totalAK += k.AKRealisasi
		}
	}
	_ = f.SetCellValue(sh, "A10", 1)
	_ = f.SetCellValue(sh, "B10", namaNIP)
	_ = f.SetCellValue(sh, "E10", formatQuantity(totalAK))
	_ = f.SetCellValue(sh, "F10", report.Pegawai.Jabatan)
	_ = f.SetCellFormula(sh, "G10", fmt.Sprintf("'%s'!M%d", sheetPCKA, pckaFinalRow))
	_ = f.SetCellFormula(sh, "H10", fmt.Sprintf(`SUBSTITUTE(SUBSTITUTE('%s'!M%d,"(",""),")","")`, sheetPCKA, pckaPredRow))

	_ = f.SetCellStyle(sh, "A10", "A10", st.cellCenter)
	_ = f.SetCellStyle(sh, "B10", "D10", st.cellLeftWrap)
	_ = f.SetCellStyle(sh, "E10", "E10", st.cellCenter)
	_ = f.SetCellStyle(sh, "F10", "F10", st.cellLeftWrap)
	_ = f.SetCellStyle(sh, "G10", "G10", st.cellScore)
	_ = f.SetCellStyle(sh, "H10", "H10", st.cellCenterWrap)
	_ = f.SetRowHeight(sh, 10, 36)

	// Baris ekstra (minimal sampai 4 baris bernomor seperti template)
	rowCount := len(report.RekapExtra)
	if rowCount < 3 {
		rowCount = 3
	}
	row := 11
	for i := 0; i < rowCount; i++ {
		_ = f.MergeCell(sh, fmt.Sprintf("B%d", row), fmt.Sprintf("D%d", row))
		_ = f.SetCellValue(sh, fmt.Sprintf("A%d", row), i+2)
		if i < len(report.RekapExtra) {
			ex := report.RekapExtra[i]
			exName := strings.TrimSpace(ex.Nama)
			if strings.TrimSpace(ex.NIP) != "" {
				exName += "\n" + formatNIPPrefix(ex.NIP)
			}
			_ = f.SetCellValue(sh, fmt.Sprintf("B%d", row), exName)
			_ = f.SetCellValue(sh, fmt.Sprintf("E%d", row), formatQuantity(ex.AK))
			_ = f.SetCellValue(sh, fmt.Sprintf("F%d", row), ex.Jabatan)
			_ = f.SetCellValue(sh, fmt.Sprintf("G%d", row), ex.Capaian)
			ket := strings.TrimSpace(ex.Keterangan)
			if ket == "" && ex.Capaian > 0 {
				ket = calc.StripParens(calc.Predikat(ex.Capaian))
			}
			_ = f.SetCellValue(sh, fmt.Sprintf("H%d", row), ket)
		}
		_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), st.cellCenter)
		_ = f.SetCellStyle(sh, fmt.Sprintf("B%d", row), fmt.Sprintf("D%d", row), st.cellLeftWrap)
		_ = f.SetCellStyle(sh, fmt.Sprintf("E%d", row), fmt.Sprintf("E%d", row), st.cellCenter)
		_ = f.SetCellStyle(sh, fmt.Sprintf("F%d", row), fmt.Sprintf("F%d", row), st.cellLeftWrap)
		_ = f.SetCellStyle(sh, fmt.Sprintf("G%d", row), fmt.Sprintf("G%d", row), st.cellScore)
		_ = f.SetCellStyle(sh, fmt.Sprintf("H%d", row), fmt.Sprintf("H%d", row), st.cellCenterWrap)
		_ = f.SetRowHeight(sh, row, 34)
		row++
	}

	// Blok tanda tangan sinkron
	sigRow := row + 2
	_ = f.MergeCell(sh, fmt.Sprintf("G%d", sigRow), fmt.Sprintf("H%d", sigRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("G%d", sigRow), report.TanggalTTD)
	_ = f.SetCellStyle(sh, fmt.Sprintf("G%d", sigRow), fmt.Sprintf("H%d", sigRow), st.sigLeft)
	_ = f.SetRowHeight(sh, sigRow, 16)

	sigRow++
	_ = f.MergeCell(sh, fmt.Sprintf("G%d", sigRow), fmt.Sprintf("H%d", sigRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("G%d", sigRow), "Pejabat Penilai,")
	_ = f.SetCellStyle(sh, fmt.Sprintf("G%d", sigRow), fmt.Sprintf("H%d", sigRow), st.sigLeft)
	_ = f.SetRowHeight(sh, sigRow, 16)

	for i := 0; i < 3; i++ {
		_ = f.SetRowHeight(sh, sigRow+1+i, 16)
	}
	nameRow := sigRow + 4
	_ = f.MergeCell(sh, fmt.Sprintf("G%d", nameRow), fmt.Sprintf("H%d", nameRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("G%d", nameRow), report.PejabatPenilai.Nama)
	_ = f.SetCellStyle(sh, fmt.Sprintf("G%d", nameRow), fmt.Sprintf("H%d", nameRow), st.sigLeft)
	_ = f.SetRowHeight(sh, nameRow, 16)

	nipRow := nameRow + 1
	_ = f.MergeCell(sh, fmt.Sprintf("G%d", nipRow), fmt.Sprintf("H%d", nipRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("G%d", nipRow), formatNIPPrefix(report.PejabatPenilai.NIP))
	_ = f.SetCellStyle(sh, fmt.Sprintf("G%d", nipRow), fmt.Sprintf("H%d", nipRow), st.sigLeft)
	_ = f.SetRowHeight(sh, nipRow, 16)

	footRow := nipRow + 2
	notes := []struct {
		text string
		bold bool
	}{
		{"Catatan :", true},
		{"* AK Bagi PNS yang memangku jabatan fungsional tertentu", false},
		{"", false},
		{"Penjelasan pengisian terhadap lampiran diatas adalah sebagai berikut :", true},
		{"1. Pada kolom 1 diisi nomor urut", false},
		{"2. Pada kolom 2 diisi nama dan NIP pegawai yang dinilai", false},
		{"3. Pada kolom 3 diisi dengan nilai angka kredit bagi yang memangku jabatan fungsional tertentu", false},
		{"4. Pada kolom 4 diisi dengan nama jabatan yang diemban", false},
		{"5. Pada kolom 5 diisi dengan hasil rekapitulasi capaian kinerja (terhubung otomatis ke sheet PCKA.SDMA)", false},
		{"6. Pada kolom 6 diisi dengan keterangan predikat capaian kinerja pegawai (terhubung otomatis)", false},
	}
	for _, n := range notes {
		if n.text != "" {
			_ = f.SetCellValue(sh, fmt.Sprintf("A%d", footRow), n.text)
			if n.bold {
				_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", footRow), fmt.Sprintf("A%d", footRow), st.footBold)
			} else {
				_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", footRow), fmt.Sprintf("A%d", footRow), st.footText)
			}
		}
		_ = f.SetRowHeight(sh, footRow, 13)
		footRow++
	}
	lastRow = footRow - 1

	// Page setup A4 Landscape (paperSize 9, scale 83)
	_ = f.SetPageLayout(sh, &excelize.PageLayoutOptions{
		Size:        intPtr(9),
		Orientation: strPtr("landscape"),
		AdjustTo:    uintPtr(83),
	})
	_ = f.SetPageMargins(sh, &excelize.PageLayoutMarginsOptions{
		Left:         floatPtr(0.7),
		Right:        floatPtr(0.7),
		Top:          floatPtr(0.5),
		Bottom:       floatPtr(0.4),
		Header:       floatPtr(0.4),
		Footer:       floatPtr(0.4),
		Horizontally: boolPtr(true),
	})
	_ = f.SetSheetView(sh, 0, &excelize.ViewOptions{ShowGridLines: boolPtr(true)})

	return lastRow, nil
}

func buildPKSheet(f *excelize.File, st styles, report model.MonthlyReport) (lastRow int, err error) {
	sh := sheetPK

	widths := map[string]float64{
		"A": 5.71, "B": 23.0, "C": 5.71, "D": 42.0,
		"E": 10.71, "F": 11.5, "G": 10.71,
		"H": 5.71, "I": 5.71, "J": 5.71, "K": 5.71, "L": 5.71, "M": 5.71,
		"N": 5.71, "O": 5.71, "P": 5.71, "Q": 5.71, "R": 5.71, "S": 5.71,
		"T": 22.0,
	}
	for col, w := range widths {
		if err = f.SetColWidth(sh, col, col, w); err != nil {
			return
		}
	}

	// Identitas pegawai kiri atas
	meta := []struct {
		lbl, val string
	}{
		{"Nama", report.Pegawai.Nama},
		{"NIP", report.Pegawai.NIP},
		{"Pangkat/Gol.Ruang", report.Pegawai.PangkatGol},
		{"Jabatan", report.Pegawai.Jabatan},
		{"Unit Kerja", report.Pegawai.UnitKerja},
	}
	for i, m := range meta {
		r := 1 + i
		_ = f.MergeCell(sh, fmt.Sprintf("B%d", r), fmt.Sprintf("G%d", r))
		_ = f.SetCellValue(sh, fmt.Sprintf("A%d", r), m.lbl)
		_ = f.SetCellValue(sh, fmt.Sprintf("B%d", r), m.val)
		_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", r), fmt.Sprintf("A%d", r), st.pkMetaLabel)
		_ = f.SetCellStyle(sh, fmt.Sprintf("B%d", r), fmt.Sprintf("G%d", r), st.pkMetaValWrap)
		_ = f.SetRowHeight(sh, r, 15)
	}

	// Header SK kanan atas
	skLines := []string{
		report.SKHeader.Baris1,
		report.SKHeader.Baris2,
		"NOMOR : " + report.SKHeader.Nomor,
		"TANGGAL : " + report.SKHeader.Tanggal,
	}
	for i, line := range skLines {
		r := 1 + i
		_ = f.MergeCell(sh, fmt.Sprintf("P%d", r), fmt.Sprintf("T%d", r))
		_ = f.SetCellValue(sh, fmt.Sprintf("P%d", r), line)
		_ = f.SetCellStyle(sh, fmt.Sprintf("P%d", r), fmt.Sprintf("T%d", r), st.skHeader)
	}

	// Judul PK
	_ = f.MergeCell(sh, "A6", "T6")
	_ = f.SetCellValue(sh, "A6", "FORMULIR PERJANJIAN KINERJA INDIVIDU")
	_ = f.SetCellStyle(sh, "A6", "T6", st.title)
	_ = f.SetRowHeight(sh, 6, 18)

	subTitle := strings.ToUpper(strings.TrimSpace(report.Pegawai.Jabatan + " " + report.Pegawai.UnitKerja))
	_ = f.MergeCell(sh, "A7", "T7")
	_ = f.SetCellValue(sh, "A7", subTitle)
	_ = f.SetCellStyle(sh, "A7", "T7", st.subTitle)
	_ = f.SetRowHeight(sh, 7, 18)
	_ = f.SetRowHeight(sh, 8, 9)
	_ = f.SetRowHeight(sh, 9, 9)

	// Header tabel PK (baris 10-12)
	for _, m := range []string{"A10:A11", "B10:B11", "C10:C11", "D10:D11", "E10:E11", "F10:F11", "G10:G11", "H10:S10", "H12:S12"} {
		parts := strings.Split(m, ":")
		_ = f.MergeCell(sh, parts[0], parts[1])
	}
	_ = f.SetCellValue(sh, "A10", "NO")
	_ = f.SetCellValue(sh, "B10", "SASARAN KEGIATAN")
	_ = f.SetCellValue(sh, "C10", "NO")
	_ = f.SetCellValue(sh, "D10", "INDIKATOR KINERJA")
	_ = f.SetCellValue(sh, "E10", "TARGET MUTU")
	_ = f.SetCellValue(sh, "F10", "TARGET KUANTITAS")
	_ = f.SetCellValue(sh, "G10", "SATUAN")
	_ = f.SetCellValue(sh, "H10", "WAKTU PENYELESAIAN")
	_ = f.SetCellValue(sh, "T10", "PAGU ANGGARAN")
	_ = f.SetCellValue(sh, "T11", "(dalam rupiah)")

	monthsShort := [12]string{"JAN", "FEB", "MAR", "APR", "MEI", "JUNI", "JULI", "AGUS", "SEP", "OKT", "NOV", "DES"}
	for i, ms := range monthsShort {
		col, _ := excelize.ColumnNumberToName(8 + i)
		_ = f.SetCellValue(sh, fmt.Sprintf("%s11", col), ms)
	}
	_ = f.SetCellStyle(sh, "A10", "T11", st.tblHdrWrap)
	_ = f.SetRowHeight(sh, 10, 22)
	_ = f.SetRowHeight(sh, 11, 22)

	for _, nc := range []struct{ c, l string }{
		{"A", "(1)"}, {"B", "(2)"}, {"C", ""}, {"D", "(3)"}, {"E", "(4)"},
		{"F", "(5)"}, {"G", "(6)"}, {"H", "(7)"}, {"T", "(8)"},
	} {
		if nc.l != "" {
			_ = f.SetCellValue(sh, nc.c+"12", nc.l)
		}
	}
	_ = f.SetCellStyle(sh, "A12", "T12", st.pkHdrNumWrap)
	_ = f.SetRowHeight(sh, 12, 20)

	// Isi baris indikator (otomatis merge sasaran kegiatan yang berurutan sama)
	row := 13
	sasaranStart := row
	sasaranNo := 1
	for i, ind := range report.Indikator {
		_ = f.SetCellValue(sh, fmt.Sprintf("A%d", row), sasaranNo)
		_ = f.SetCellValue(sh, fmt.Sprintf("B%d", row), ind.SasaranKegiatan)
		_ = f.SetCellValue(sh, fmt.Sprintf("C%d", row), i+1)
		_ = f.SetCellValue(sh, fmt.Sprintf("D%d", row), ind.Nama)
		mutu := ind.PKTargetMutu
		if mutu == 0 {
			mutu = 100
		}
		_ = f.SetCellValue(sh, fmt.Sprintf("E%d", row), formatQuantity(mutu))
		_ = f.SetCellValue(sh, fmt.Sprintf("F%d", row), formatQuantity(ind.PKTargetKuantitas))
		_ = f.SetCellValue(sh, fmt.Sprintf("G%d", row), ind.PKSatuan)

		for m := 0; m < 12; m++ {
			col, _ := excelize.ColumnNumberToName(8 + m)
			mark := "_"
			if ind.PKBulanChecklist[m] {
				mark = "√"
			}
			_ = f.SetCellValue(sh, fmt.Sprintf("%s%d", col, row), mark)
		}
		_ = f.SetCellValue(sh, fmt.Sprintf("T%d", row), ind.PKPaguAnggaran)

		_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), st.cellCenter)
		_ = f.SetCellStyle(sh, fmt.Sprintf("B%d", row), fmt.Sprintf("B%d", row), st.pkSasaran)
		_ = f.SetCellStyle(sh, fmt.Sprintf("C%d", row), fmt.Sprintf("C%d", row), st.cellCenter)
		_ = f.SetCellStyle(sh, fmt.Sprintf("D%d", row), fmt.Sprintf("D%d", row), st.pkIndikator)
		_ = f.SetCellStyle(sh, fmt.Sprintf("E%d", row), fmt.Sprintf("T%d", row), st.pkCheck)
		_ = f.SetRowHeight(sh, row, estimateRowHeight(ind.Nama, 40, 38))

		isLast := i == len(report.Indikator)-1
		sameNext := !isLast && strings.TrimSpace(report.Indikator[i+1].SasaranKegiatan) == strings.TrimSpace(ind.SasaranKegiatan)
		if !sameNext {
			if row > sasaranStart {
				_ = f.MergeCell(sh, fmt.Sprintf("A%d", sasaranStart), fmt.Sprintf("A%d", row))
				_ = f.MergeCell(sh, fmt.Sprintf("B%d", sasaranStart), fmt.Sprintf("B%d", row))
			}
			sasaranStart = row + 1
			sasaranNo++
		}
		row++
	}

	// Blok tanda tangan ganda
	sigRow := row + 2
	tanggalPK := strings.TrimSpace(report.TanggalPK)
	if tanggalPK == "" {
		tanggalPK = fmt.Sprintf("%s, 1 Januari %d", report.Pegawai.Kota, report.Tahun)
	}
	_ = f.MergeCell(sh, fmt.Sprintf("I%d", sigRow), fmt.Sprintf("T%d", sigRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("I%d", sigRow), tanggalPK)
	_ = f.SetCellStyle(sh, fmt.Sprintf("I%d", sigRow), fmt.Sprintf("T%d", sigRow), st.sigCenter)
	_ = f.SetRowHeight(sh, sigRow, 20)

	sigRow++
	_ = f.MergeCell(sh, fmt.Sprintf("B%d", sigRow), fmt.Sprintf("D%d", sigRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("B%d", sigRow), "Atasan Pejabat Penilai")
	_ = f.SetCellStyle(sh, fmt.Sprintf("B%d", sigRow), fmt.Sprintf("D%d", sigRow), st.sigCenter)
	_ = f.MergeCell(sh, fmt.Sprintf("I%d", sigRow), fmt.Sprintf("T%d", sigRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("I%d", sigRow), "Pejabat Penilai")
	_ = f.SetCellStyle(sh, fmt.Sprintf("I%d", sigRow), fmt.Sprintf("T%d", sigRow), st.sigCenter)
	_ = f.SetRowHeight(sh, sigRow, 16)

	for i := 0; i < 3; i++ {
		_ = f.SetRowHeight(sh, sigRow+1+i, 16)
	}
	nameRow := sigRow + 4
	_ = f.MergeCell(sh, fmt.Sprintf("B%d", nameRow), fmt.Sprintf("D%d", nameRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("B%d", nameRow), report.AtasanPenilai.Nama)
	_ = f.SetCellStyle(sh, fmt.Sprintf("B%d", nameRow), fmt.Sprintf("D%d", nameRow), st.sigCenter)
	_ = f.MergeCell(sh, fmt.Sprintf("I%d", nameRow), fmt.Sprintf("T%d", nameRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("I%d", nameRow), report.PejabatPenilai.Nama)
	_ = f.SetCellStyle(sh, fmt.Sprintf("I%d", nameRow), fmt.Sprintf("T%d", nameRow), st.sigCenter)
	_ = f.SetRowHeight(sh, nameRow, 16)

	nipRow := nameRow + 1
	_ = f.MergeCell(sh, fmt.Sprintf("B%d", nipRow), fmt.Sprintf("D%d", nipRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("B%d", nipRow), formatNIPPrefix(report.AtasanPenilai.NIP))
	_ = f.SetCellStyle(sh, fmt.Sprintf("B%d", nipRow), fmt.Sprintf("D%d", nipRow), st.sigCenter)
	_ = f.MergeCell(sh, fmt.Sprintf("I%d", nipRow), fmt.Sprintf("T%d", nipRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("I%d", nipRow), formatNIPPrefix(report.PejabatPenilai.NIP))
	_ = f.SetCellStyle(sh, fmt.Sprintf("I%d", nipRow), fmt.Sprintf("T%d", nipRow), st.sigCenter)
	_ = f.SetRowHeight(sh, nipRow, 16)

	footRow := nipRow + 2
	notes := []struct {
		text string
		bold bool
	}{
		{"* Penjelasan pengisian terhadap lampiran diatas adalah sebagai berikut :", true},
		{"1. Pada kolom 1 diisi nomor urut", false},
		{"2. Pada kolom 2 diisi sasaran kegiatan terkait pelaksanaan tugas dan fungsi jabatan", false},
		{"3. Pada kolom 3 diisi dengan variabel untuk mencapai sasaran kegiatan", false},
		{`4. Pada kolom 4 diisi dengan target capaian kinerja yang menggunakan ukuran kualitas berupa "persentase"`, false},
		{`5. Pada kolom 5 diisi dengan target capaian kinerja yang menggunakan ukuran kualitas berupa "jumlah"`, false},
		{"6. Pada kolom 6 diisi dengan satuan dari hasil capaian kinerja", false},
		{"7. Pada kolom 7 diisi dengan cara checklist pada akhir waktu penyelesaian capaian kinerja", false},
	}
	for _, n := range notes {
		_ = f.SetCellValue(sh, fmt.Sprintf("A%d", footRow), n.text)
		if n.bold {
			_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", footRow), fmt.Sprintf("A%d", footRow), st.footBold)
		} else {
			_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", footRow), fmt.Sprintf("A%d", footRow), st.footText)
		}
		_ = f.SetRowHeight(sh, footRow, 12)
		footRow++
	}
	lastRow = footRow - 1

	// Page setup Legal Landscape (paperSize 5, scale 78)
	_ = f.SetPageLayout(sh, &excelize.PageLayoutOptions{
		Size:        intPtr(5),
		Orientation: strPtr("landscape"),
		AdjustTo:    uintPtr(78),
	})
	_ = f.SetPageMargins(sh, &excelize.PageLayoutMarginsOptions{
		Left:         floatPtr(0.6),
		Right:        floatPtr(0.6),
		Top:          floatPtr(0.65),
		Bottom:       floatPtr(0.65),
		Header:       floatPtr(0.4),
		Footer:       floatPtr(0.4),
		Horizontally: boolPtr(true),
	})
	_ = f.SetSheetView(sh, 0, &excelize.ViewOptions{ShowGridLines: boolPtr(true)})

	return lastRow, nil
}

func formatNIPPrefix(nip string) string {
	nip = strings.TrimSpace(nip)
	if nip == "" {
		return "NIP."
	}
	if strings.HasPrefix(strings.ToUpper(nip), "NIP") {
		return nip
	}
	return "NIP. " + nip
}
