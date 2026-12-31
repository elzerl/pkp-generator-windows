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
	"pkp-generator/internal/standards"
)

const (
	sheetPK    = "PK"
	sheetRekap = "REKAP"
	sheetPCKA  = "PCKA.SDMA"
)

type styles struct {
	title             int
	subTitle          int
	bulanLabel        int
	bulanDate         int
	rekapDate         int
	idNo              int
	idLabel           int
	idValWrap         int
	skHeaderBold      int
	skHeader          int
	indBanner         int
	rekapBanner       int
	tblHdr            int
	tblHdrNumBotDbl   int
	cellCenter        int
	cellCenterAlt     int
	cellCenterWrap    int
	cellCenterWrapAlt int
	cellLeftWrap      int
	cellLeftWrapAlt   int
	cellScore         int
	cellScoreAlt      int
	subLabel          int
	subScore          int
	recapNo           int
	recapName         int
	recapScore        int
	finalLabel        int
	finalScore        int
	predikat          int
	sigCenter         int
	sigNameANRI       int
	sigNameUnder      int
	footBold          int
	footText          int
	pkMetaLabel       int
	pkMetaValWrap     int
	pkSasaran         int
	pkSasaranAlt      int
	pkIndikator       int
	pkIndikatorAlt    int
	pkTargetMutu      int
	pkTargetMutuAlt   int
	pkTargetQty       int
	pkTargetQtyAlt    int
	pkCheck           int
	pkCheckMark       int
	pkPaguDash        int
	pkPaguDashAlt     int
}

func boolPtr(b bool) *bool        { return &b }
func intPtr(i int) *int           { return &i }
func uintPtr(u uint) *uint        { return &u }
func floatPtr(f float64) *float64 { return &f }
func strPtr(s string) *string     { return &s }

func normalizePrintConfig(cfg model.PrintConfig) model.PrintConfig {
	switch strings.ToLower(strings.TrimSpace(cfg.PaperSize)) {
	case "a4":
		cfg.PaperSize = "a4"
	default:
		cfg.PaperSize = "folio"
	}
	switch strings.ToLower(strings.TrimSpace(cfg.Orientation)) {
	case "portrait":
		cfg.Orientation = "portrait"
	default:
		cfg.Orientation = "landscape"
	}
	switch strings.ToLower(strings.TrimSpace(cfg.FitMode)) {
	case "fit_one_page":
		cfg.FitMode = "fit_one_page"
	case "auto":
		cfg.FitMode = "auto"
	default:
		cfg.FitMode = "fit_width"
	}
	switch strings.ToLower(strings.TrimSpace(cfg.WritingStandard)) {
	case "raw":
		cfg.WritingStandard = "raw"
	default:
		cfg.WritingStandard = "kbbi_bkn"
	}
	switch strings.ToLower(strings.TrimSpace(cfg.ExcelTheme)) {
	case "classic_bw":
		cfg.ExcelTheme = "classic_bw"
	default:
		cfg.ExcelTheme = "modern_navy"
	}
	return cfg
}

func applyPageSetup(f *excelize.File, sh string, cfg model.PrintConfig) {
	cfg = normalizePrintConfig(cfg)
	paperSize := 14 // Folio / F4 (215 x 330 mm)
	if cfg.PaperSize == "a4" {
		paperSize = 9 // A4 (210 x 297 mm)
	}
	switch cfg.FitMode {
	case "auto":
		_ = f.SetSheetProps(sh, &excelize.SheetPropsOptions{
			FitToPage: boolPtr(false),
		})
		_ = f.SetPageLayout(sh, &excelize.PageLayoutOptions{
			Size:        intPtr(paperSize),
			Orientation: strPtr(cfg.Orientation),
			AdjustTo:    uintPtr(100),
		})
	case "fit_one_page":
		_ = f.SetSheetProps(sh, &excelize.SheetPropsOptions{
			FitToPage: boolPtr(true),
		})
		_ = f.SetPageLayout(sh, &excelize.PageLayoutOptions{
			Size:        intPtr(paperSize),
			Orientation: strPtr(cfg.Orientation),
			FitToWidth:  intPtr(1),
			FitToHeight: intPtr(1),
		})
	default: // "fit_width": lebar 1 halaman, tinggi TIDAK dikunci (otomatis multi-lembar)
		_ = f.SetSheetProps(sh, &excelize.SheetPropsOptions{
			FitToPage: boolPtr(true),
		})
		_ = f.SetPageLayout(sh, &excelize.PageLayoutOptions{
			Size:        intPtr(paperSize),
			Orientation: strPtr(cfg.Orientation),
			FitToWidth:  intPtr(1),
			FitToHeight: intPtr(0),
		})
	}
	_ = f.SetPageMargins(sh, &excelize.PageLayoutMarginsOptions{
		Left:         floatPtr(0.45),
		Right:        floatPtr(0.45),
		Top:          floatPtr(0.5),
		Bottom:       floatPtr(0.5),
		Header:       floatPtr(0.3),
		Footer:       floatPtr(0.3),
		Horizontally: boolPtr(true),
		Vertically:   boolPtr(false),
	})
	_ = f.SetSheetView(sh, 0, &excelize.ViewOptions{ShowGridLines: boolPtr(true)})
}

func buildStyles(f *excelize.File, cfg model.PrintConfig) (styles, error) {
	cfg = normalizePrintConfig(cfg)
	isClassic := cfg.ExcelTheme == "classic_bw"
	const fontFam = "Calibri"

	// Palet warna: Modern Navy & Emas (default) vs Klasik Monokrom Hemat Tinta
	titleColor := "1B365D"
	subTitleColor := "334E68"
	bodyColor := "111827"
	mutedColor := "94A3B8"
	footColor := "334155"
	hdrBg := "1B365D"
	hdrText := "FFFFFF"
	hdrBorderCol := "334E68"
	numBg := "D9E2EC"
	numText := "102A43"
	numBotBorderCol := "1B365D"
	metaLblBg := "EEF2F7"
	metaLblText := "1B365D"
	metaBorderCol := "8FA3BF"
	indBannerBg := "FEF3C7"
	indBannerText := "1B365D"
	rekapBannerBg := "FDE68A"
	rekapBannerText := "102A43"
	dataBorderCol := "CBD5E1"
	zebraBg := "F8FAFC"
	subBg := "EBF4FF"
	subText := "1B365D"
	finalLblBg := "1B365D"
	finalLblText := "FFFFFF"
	finalScoreBg := "FEF3C7"
	finalScoreText := "102A43"
	predBg := "DCFCE7"
	predText := "166534"
	predBorderCol := "86EFAC"
	checkBg := "DCFCE7"
	checkText := "166534"

	if isClassic {
		titleColor = "000000"
		subTitleColor = "000000"
		bodyColor = "000000"
		mutedColor = "666666"
		footColor = "000000"
		hdrBg = "ECEFF1"
		hdrText = "000000"
		hdrBorderCol = "000000"
		numBg = "F8FAFC"
		numText = "000000"
		numBotBorderCol = "000000"
		metaLblBg = "F3F4F6"
		metaLblText = "000000"
		metaBorderCol = "000000"
		indBannerBg = "EFEFEF"
		indBannerText = "000000"
		rekapBannerBg = "EFEFEF"
		rekapBannerText = "000000"
		dataBorderCol = "000000"
		zebraBg = "FFFFFF"
		subBg = "ECEFF1"
		subText = "000000"
		finalLblBg = "ECEFF1"
		finalLblText = "000000"
		finalScoreBg = "ECEFF1"
		finalScoreText = "000000"
		predBg = "FFFFFF"
		predText = "000000"
		predBorderCol = "000000"
		checkBg = "EFEFEF"
		checkText = "000000"
	}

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

	mkBorder := func(col string, style int) []excelize.Border {
		return []excelize.Border{
			{Type: "left", Color: col, Style: style},
			{Type: "right", Color: col, Style: style},
			{Type: "top", Color: col, Style: style},
			{Type: "bottom", Color: col, Style: style},
		}
	}
	mkFill := func(hex string) excelize.Fill {
		return excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{hex}}
	}

	metaBorder := mkBorder(metaBorderCol, 1)
	hdrBorder := mkBorder(hdrBorderCol, 1)
	dataBorder := mkBorder(dataBorderCol, 1)
	predBorder := mkBorder(predBorderCol, 1)
	hdrNumBotDbl := []excelize.Border{
		{Type: "left", Color: hdrBorderCol, Style: 1},
		{Type: "right", Color: hdrBorderCol, Style: 1},
		{Type: "top", Color: hdrBorderCol, Style: 1},
		{Type: "bottom", Color: numBotBorderCol, Style: 6},
	}

	fillWhite := mkFill("FFFFFF")
	fillZebra := mkFill(zebraBg)
	fillMetaLbl := mkFill(metaLblBg)
	fillHdr := mkFill(hdrBg)
	fillNum := mkFill(numBg)
	fillIndBanner := mkFill(indBannerBg)
	fillRekapBanner := mkFill(rekapBannerBg)
	fillSub := mkFill(subBg)
	fillFinalLbl := mkFill(finalLblBg)
	fillFinalScore := mkFill(finalScoreBg)
	fillPred := mkFill(predBg)
	fillCheck := mkFill(checkBg)

	indoMonthFmt := strPtr("[$-id-ID]mmmm yyyy")
	pctFmt := strPtr(`0"%"`)
	qtyFmt := strPtr(`#,##0`)

	st.title = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 13, Bold: true, Color: titleColor},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	st.subTitle = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 10.5, Bold: true, Color: subTitleColor},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	st.bulanLabel = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 10, Bold: true, Color: metaLblText},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})
	st.bulanDate = must(&excelize.Style{
		Font:         &excelize.Font{Family: fontFam, Size: 10, Bold: true, Color: titleColor},
		CustomNumFmt: indoMonthFmt,
		Alignment:    &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})
	st.rekapDate = must(&excelize.Style{
		Font:         &excelize.Font{Family: fontFam, Size: 10, Bold: true, Color: titleColor},
		CustomNumFmt: indoMonthFmt,
		Fill:         fillWhite,
		Border:       metaBorder,
		Alignment:    &excelize.Alignment{Horizontal: "left", Vertical: "center", Indent: 1},
	})
	st.idNo = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 9.5, Bold: true, Color: metaLblText},
		Fill:      fillMetaLbl,
		Border:    metaBorder,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	st.idLabel = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 9.5, Bold: true, Color: metaLblText},
		Fill:      fillMetaLbl,
		Border:    metaBorder,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", Indent: 1},
	})
	st.idValWrap = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 9.5, Color: bodyColor},
		Fill:      fillWhite,
		Border:    metaBorder,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true, Indent: 1},
	})
	st.skHeaderBold = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 8.5, Bold: true, Color: titleColor},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})
	st.skHeader = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 8.5, Color: subTitleColor},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center"},
	})
	st.indBanner = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 9.5, Bold: true, Color: indBannerText},
		Fill:      fillIndBanner,
		Border:    dataBorder,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true, Indent: 1},
	})
	st.rekapBanner = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 9.5, Bold: true, Color: rekapBannerText},
		Fill:      fillRekapBanner,
		Border:    dataBorder,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", Indent: 1},
	})
	st.tblHdr = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 9.5, Bold: true, Color: hdrText},
		Fill:      fillHdr,
		Border:    hdrBorder,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	st.tblHdrNumBotDbl = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 8.5, Italic: true, Bold: true, Color: numText},
		Fill:      fillNum,
		Border:    hdrNumBotDbl,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	st.cellCenter = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 9.5, Color: bodyColor},
		Fill:      fillWhite,
		Border:    dataBorder,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	st.cellCenterAlt = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 9.5, Color: bodyColor},
		Fill:      fillZebra,
		Border:    dataBorder,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	st.cellCenterWrap = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 9.5, Color: bodyColor},
		Fill:      fillWhite,
		Border:    dataBorder,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	st.cellCenterWrapAlt = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 9.5, Color: bodyColor},
		Fill:      fillZebra,
		Border:    dataBorder,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	st.cellLeftWrap = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 9.5, Color: bodyColor},
		Fill:      fillWhite,
		Border:    dataBorder,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true, Indent: 1},
	})
	st.cellLeftWrapAlt = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 9.5, Color: bodyColor},
		Fill:      fillZebra,
		Border:    dataBorder,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true, Indent: 1},
	})
	st.cellScore = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 9.5, Color: bodyColor},
		Fill:      fillWhite,
		NumFmt:    2,
		Border:    dataBorder,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	st.cellScoreAlt = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 9.5, Color: bodyColor},
		Fill:      fillZebra,
		NumFmt:    2,
		Border:    dataBorder,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	st.subLabel = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 9.5, Bold: true, Color: subText},
		Fill:      fillSub,
		Border:    dataBorder,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	st.subScore = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 10, Bold: true, Color: subText},
		Fill:      fillSub,
		NumFmt:    2,
		Border:    dataBorder,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	st.recapNo = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 9.5, Color: bodyColor},
		Fill:      fillWhite,
		Border:    dataBorder,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	st.recapName = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 9.5, Color: bodyColor},
		Fill:      fillWhite,
		Border:    dataBorder,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true, Indent: 1},
	})
	st.recapScore = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 9.5, Bold: true, Color: bodyColor},
		Fill:      fillWhite,
		NumFmt:    2,
		Border:    dataBorder,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	st.finalLabel = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 10, Bold: true, Color: finalLblText},
		Fill:      fillFinalLbl,
		Border:    hdrBorder,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	st.finalScore = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 11, Bold: true, Color: finalScoreText},
		Fill:      fillFinalScore,
		NumFmt:    2,
		Border:    hdrBorder,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	st.predikat = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 11.5, Bold: true, Color: predText},
		Fill:      fillPred,
		Border:    predBorder,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	st.sigCenter = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 9.5, Color: bodyColor},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	// Standar Peraturan ANRI No. 5/2021: nama pejabat Bold TANPA garis bawah
	st.sigNameANRI = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 10, Bold: true, Color: titleColor},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	// Mode input asli (raw) mempertahankan garis bawah klasik
	st.sigNameUnder = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 10, Bold: true, Underline: "single", Color: bodyColor},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	st.footBold = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 8.5, Bold: true, Color: footColor},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true},
	})
	st.footText = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 8.5, Color: footColor},
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true},
	})
	st.pkMetaLabel = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 9, Bold: true, Color: metaLblText},
		Fill:      fillMetaLbl,
		Border:    metaBorder,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", Indent: 1},
	})
	st.pkMetaValWrap = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 9, Color: bodyColor},
		Fill:      fillWhite,
		Border:    metaBorder,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true, Indent: 1},
	})
	st.pkSasaran = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 9.5, Color: bodyColor},
		Fill:      fillWhite,
		Border:    dataBorder,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true, Indent: 1},
	})
	st.pkSasaranAlt = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 9.5, Color: bodyColor},
		Fill:      fillZebra,
		Border:    dataBorder,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true, Indent: 1},
	})
	st.pkIndikator = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 9.5, Color: bodyColor},
		Fill:      fillWhite,
		Border:    dataBorder,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true, Indent: 1},
	})
	st.pkIndikatorAlt = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 9.5, Color: bodyColor},
		Fill:      fillZebra,
		Border:    dataBorder,
		Alignment: &excelize.Alignment{Horizontal: "left", Vertical: "center", WrapText: true, Indent: 1},
	})
	st.pkTargetMutu = must(&excelize.Style{
		Font:         &excelize.Font{Family: fontFam, Size: 9.5, Bold: true, Color: bodyColor},
		Fill:         fillWhite,
		CustomNumFmt: pctFmt,
		Border:       dataBorder,
		Alignment:    &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	st.pkTargetMutuAlt = must(&excelize.Style{
		Font:         &excelize.Font{Family: fontFam, Size: 9.5, Bold: true, Color: bodyColor},
		Fill:         fillZebra,
		CustomNumFmt: pctFmt,
		Border:       dataBorder,
		Alignment:    &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	st.pkTargetQty = must(&excelize.Style{
		Font:         &excelize.Font{Family: fontFam, Size: 9.5, Bold: true, Color: bodyColor},
		Fill:         fillWhite,
		CustomNumFmt: qtyFmt,
		Border:       dataBorder,
		Alignment:    &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	st.pkTargetQtyAlt = must(&excelize.Style{
		Font:         &excelize.Font{Family: fontFam, Size: 9.5, Bold: true, Color: bodyColor},
		Fill:         fillZebra,
		CustomNumFmt: qtyFmt,
		Border:       dataBorder,
		Alignment:    &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	st.pkCheck = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 9.5, Color: mutedColor},
		Fill:      fillWhite,
		Border:    dataBorder,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	st.pkCheckMark = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 10.5, Bold: true, Color: checkText},
		Fill:      fillCheck,
		Border:    dataBorder,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	st.pkPaguDash = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 9.5, Color: mutedColor},
		Fill:      fillWhite,
		Border:    dataBorder,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	st.pkPaguDashAlt = must(&excelize.Style{
		Font:      &excelize.Font{Family: fontFam, Size: 9.5, Color: mutedColor},
		Fill:      fillZebra,
		Border:    dataBorder,
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
	})
	return st, err
}

func useKBBI(printCfg model.PrintConfig) bool {
	return printCfg.WritingStandard != "raw"
}

func sigNameStyle(st styles, printCfg model.PrintConfig) int {
	if useKBBI(printCfg) {
		return st.sigNameANRI
	}
	return st.sigNameUnder
}

func formatNIPDisplay(nip string, printCfg model.PrintConfig) string {
	if useKBBI(printCfg) {
		return standards.FormatNIPBKN(nip, true)
	}
	nip = strings.TrimSpace(nip)
	if nip == "" {
		return "NIP."
	}
	if strings.HasPrefix(strings.ToUpper(nip), "NIP") {
		return nip
	}
	return "NIP. " + nip
}

// GenerateWorkbook membangun workbook Excel 3 sheet resmi (PK, REKAP, PCKA.SDMA) dengan rumus hidup & print setup persisten.
func GenerateWorkbook(report model.MonthlyReport, printCfg model.PrintConfig) (*excelize.File, error) {
	printCfg = normalizePrintConfig(printCfg)
	if useKBBI(printCfg) {
		report = standards.NormalizeReport(report)
	}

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

	st, err := buildStyles(f, printCfg)
	if err != nil {
		return nil, err
	}

	// Build PCKA.SDMA terlebih dahulu agar koordinat finalRow & predRow pasti untuk cross-sheet REKAP
	finalRow, predRow, pckaLastRow, err := buildPCKASheet(f, st, report, printCfg)
	if err != nil {
		return nil, err
	}
	rekapLastRow, err := buildRekapSheet(f, st, report, finalRow, predRow, printCfg)
	if err != nil {
		return nil, err
	}
	pkLastRow, err := buildPKSheet(f, st, report, printCfg)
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

	// Ulang header tabel otomatis pada halaman cetak ke-2 dst. (multi-lembar)
	for _, pt := range []struct {
		scope string
		ref   string
	}{
		{sheetPK, "PK!$10:$12"},
		{sheetRekap, "REKAP!$8:$9"},
	} {
		if err := f.SetDefinedName(&excelize.DefinedName{
			Name:     "_xlnm.Print_Titles",
			RefersTo: pt.ref,
			Scope:    pt.scope,
		}); err != nil {
			return nil, err
		}
	}

	return f, nil
}

// GenerateBytes mengembalikan file .xlsx siap unduh dalam []byte.
func GenerateBytes(report model.MonthlyReport, printCfg model.PrintConfig) ([]byte, error) {
	f, err := GenerateWorkbook(report, printCfg)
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
	h := float64(lines)*13.5 + 10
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

func buildPCKASheet(f *excelize.File, st styles, report model.MonthlyReport, printCfg model.PrintConfig) (finalRow int, predRow int, lastRow int, err error) {
	sh := sheetPCKA
	kbbi := useKBBI(printCfg)

	widths := map[string]float64{
		"A": 5.0, "B": 16.5, "C": 31.0, "D": 5.0, "E": 7.5,
		"F": 13.5, "G": 11.0, "H": 11.0, "I": 7.5,
		"J": 13.5, "K": 11.0, "L": 11.5, "M": 22.0,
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
	_ = f.SetRowHeight(sh, 1, 21)

	_ = f.MergeCell(sh, "A2", "M2")
	_ = f.SetCellValue(sh, "A2", "PEGAWAI NEGERI SIPIL")
	_ = f.SetCellStyle(sh, "A2", "M2", st.subTitle)
	_ = f.SetRowHeight(sh, 2, 18)

	_ = f.MergeCell(sh, "A3", "B3")
	_ = f.SetCellValue(sh, "A3", "Bulan :")
	_ = f.SetCellStyle(sh, "A3", "B3", st.bulanLabel)
	_ = f.MergeCell(sh, "C3", "D3")
	reportDate := time.Date(report.Tahun, time.Month(report.Bulan), 1, 0, 0, 0, 0, time.UTC)
	_ = f.SetCellValue(sh, "C3", reportDate)
	_ = f.SetCellStyle(sh, "C3", "D3", st.bulanDate)
	_ = f.SetRowHeight(sh, 3, 18)
	_ = f.SetRowHeight(sh, 4, 8)

	// Identitas pegawai
	pangkatLabel := "Pangkat/Golongan Ruang"
	if !kbbi {
		pangkatLabel = "Pangkat/Gol.Ruang"
	}
	idRows := []struct {
		no    int
		label string
		val   string
	}{
		{1, "Nama", report.Pegawai.Nama},
		{2, "NIP", report.Pegawai.NIP},
		{3, pangkatLabel, report.Pegawai.PangkatGol},
		{4, "Jabatan", report.Pegawai.Jabatan},
		{5, "Unit Kerja", report.Pegawai.UnitKerja},
	}
	for i, ir := range idRows {
		r := 5 + i
		_ = f.SetRowHeight(sh, r, 20)
		_ = f.MergeCell(sh, fmt.Sprintf("C%d", r), fmt.Sprintf("H%d", r))
		_ = f.SetCellValue(sh, fmt.Sprintf("A%d", r), ir.no)
		_ = f.SetCellValue(sh, fmt.Sprintf("B%d", r), ir.label)
		_ = f.SetCellValue(sh, fmt.Sprintf("C%d", r), ir.val)
		_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", r), fmt.Sprintf("A%d", r), st.idNo)
		_ = f.SetCellStyle(sh, fmt.Sprintf("B%d", r), fmt.Sprintf("B%d", r), st.idLabel)
		_ = f.SetCellStyle(sh, fmt.Sprintf("C%d", r), fmt.Sprintf("H%d", r), st.idValWrap)
	}
	_ = f.SetRowHeight(sh, 10, 10)

	row := 11
	type subInfo struct {
		nama   string
		subRow int
	}
	subInfos := make([]subInfo, 0, len(report.Indikator))

	for _, ind := range report.Indikator {
		// Banner Indikator Kinerja (Title Case EYD V pada mode kbbi_bkn)
		_ = f.MergeCell(sh, fmt.Sprintf("A%d", row), fmt.Sprintf("M%d", row))
		indDisplay := strings.TrimSpace(ind.Nama)
		if !kbbi {
			indDisplay = strings.ToUpper(indDisplay)
		}
		bannerText := "INDIKATOR KINERJA: " + indDisplay
		if !kbbi {
			bannerText = "INDIKATOR KINERJA : " + indDisplay
		}
		_ = f.SetCellValue(sh, fmt.Sprintf("A%d", row), bannerText)
		_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", row), fmt.Sprintf("M%d", row), st.indBanner)
		_ = f.SetRowHeight(sh, row, estimateRowHeight(bannerText, 118, 25))
		row++

		// Header tabel 3 baris (border ganda hanya di bawah baris nomor kolom)
		h1 := row
		h2 := row + 1
		h3 := row + 2
		_ = f.SetRowHeight(sh, h1, 22)
		_ = f.SetRowHeight(sh, h2, 26)
		_ = f.SetRowHeight(sh, h3, 19)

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

		kuantLbl := "KUANT./OUTPUT"
		kualLbl := "KUAL./MUTU"
		if !kbbi {
			kuantLbl = "KUANT/OUTPUT"
			kualLbl = "KUAL/MUTU"
		}
		_ = f.SetCellValue(sh, fmt.Sprintf("F%d", h2), kuantLbl)
		_ = f.SetCellValue(sh, fmt.Sprintf("G%d", h2), "SATUAN")
		_ = f.SetCellValue(sh, fmt.Sprintf("H%d", h2), kualLbl)
		_ = f.SetCellValue(sh, fmt.Sprintf("J%d", h2), kuantLbl)
		_ = f.SetCellValue(sh, fmt.Sprintf("K%d", h2), "SATUAN")
		_ = f.SetCellValue(sh, fmt.Sprintf("L%d", h2), kualLbl)

		_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", h1), fmt.Sprintf("M%d", h2), st.tblHdr)

		// Baris penomoran kolom (1)..(11) dengan double bottom border pemisah data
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
		_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", h3), fmt.Sprintf("M%d", h3), st.tblHdrNumBotDbl)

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

			cCenter := st.cellCenter
			cLeft := st.cellLeftWrap
			cWrap := st.cellCenterWrap
			cScore := st.cellScore
			if idx%2 == 1 {
				cCenter = st.cellCenterAlt
				cLeft = st.cellLeftWrapAlt
				cWrap = st.cellCenterWrapAlt
				cScore = st.cellScoreAlt
			}
			_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), cCenter)
			_ = f.SetCellStyle(sh, fmt.Sprintf("B%d", row), fmt.Sprintf("D%d", row), cLeft)
			_ = f.SetCellStyle(sh, fmt.Sprintf("E%d", row), fmt.Sprintf("E%d", row), cCenter)
			_ = f.SetCellStyle(sh, fmt.Sprintf("F%d", row), fmt.Sprintf("K%d", row), cWrap)
			_ = f.SetCellStyle(sh, fmt.Sprintf("L%d", row), fmt.Sprintf("M%d", row), cScore)

			_ = f.SetRowHeight(sh, row, estimateRowHeight(k.Uraian, 56, 30))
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
		_ = f.SetRowHeight(sh, row, 24)

		subInfos = append(subInfos, subInfo{nama: ind.Nama, subRow: row})
		row++
	}

	// Spacer tipis pemisah blok indikator dengan rekapitulasi bawah
	_ = f.SetRowHeight(sh, row, 8)
	row++

	// Blok Rekapitulasi Capaian Kinerja Bulanan di bagian bawah
	bulanUpper := calc.MonthNameUpper(report.Bulan)
	_ = f.MergeCell(sh, fmt.Sprintf("A%d", row), fmt.Sprintf("M%d", row))
	_ = f.SetCellValue(sh, fmt.Sprintf("A%d", row), "REKAPITULASI PENILAIAN CAPAIAN KINERJA BULAN "+bulanUpper)
	_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", row), fmt.Sprintf("M%d", row), st.rekapBanner)
	_ = f.SetRowHeight(sh, row, 22)
	row++

	rh1 := row
	rh2 := row + 1
	_ = f.SetRowHeight(sh, rh1, 18)
	_ = f.SetRowHeight(sh, rh2, 18)
	_ = f.MergeCell(sh, fmt.Sprintf("A%d", rh1), fmt.Sprintf("A%d", rh2))
	_ = f.MergeCell(sh, fmt.Sprintf("B%d", rh1), fmt.Sprintf("L%d", rh2))
	_ = f.MergeCell(sh, fmt.Sprintf("M%d", rh1), fmt.Sprintf("M%d", rh2))
	_ = f.SetCellValue(sh, fmt.Sprintf("A%d", rh1), "NO")
	_ = f.SetCellValue(sh, fmt.Sprintf("B%d", rh1), "INDIKATOR KINERJA / KEGIATAN TUGAS JABATAN")
	divLabel := fmt.Sprintf("NILAI CAPAIAN KINERJA (PENGHITUNGAN DIBAGI %s)", calc.NumberWordUpper(len(subInfos)))
	_ = f.SetCellValue(sh, fmt.Sprintf("M%d", rh1), divLabel)
	_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", rh1), fmt.Sprintf("M%d", rh2), st.tblHdrNumBotDbl)
	row = rh2 + 1

	recapStart := row
	for idx, si := range subInfos {
		_ = f.MergeCell(sh, fmt.Sprintf("B%d", row), fmt.Sprintf("L%d", row))
		_ = f.SetCellValue(sh, fmt.Sprintf("A%d", row), idx+1)
		recapText := strings.TrimSpace(si.nama)
		if !kbbi {
			recapText = strings.ToUpper(recapText)
		}
		_ = f.SetCellValue(sh, fmt.Sprintf("B%d", row), recapText)
		_ = f.SetCellFormula(sh, fmt.Sprintf("M%d", row), fmt.Sprintf("M%d", si.subRow))
		_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), st.recapNo)
		_ = f.SetCellStyle(sh, fmt.Sprintf("B%d", row), fmt.Sprintf("L%d", row), st.recapName)
		_ = f.SetCellStyle(sh, fmt.Sprintf("M%d", row), fmt.Sprintf("M%d", row), st.recapScore)
		_ = f.SetRowHeight(sh, row, estimateRowHeight(si.nama, 115, 27))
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
	_ = f.SetRowHeight(sh, finalRow, 28)

	predRow = finalRow + 1
	predFormula := fmt.Sprintf(`IF(M%d<=50,"(Buruk)",IF(M%d<=60,"(Sedang)",IF(M%d<=75,"(Cukup)",IF(M%d<=90.99,"(Baik)","(Sangat Baik)"))))`, finalRow, finalRow, finalRow, finalRow)
	_ = f.SetCellFormula(sh, fmt.Sprintf("M%d", predRow), predFormula)
	_ = f.SetCellStyle(sh, fmt.Sprintf("M%d", predRow), fmt.Sprintf("M%d", predRow), st.predikat)
	_ = f.SetRowHeight(sh, predRow, 24)

	// Blok tanda tangan (ANRI No. 5/2021: Title Case Bold tanpa garis bawah + NIP 18 digit tanpa titik/spasi)
	sigRow := predRow + 2
	_ = f.MergeCell(sh, fmt.Sprintf("J%d", sigRow), fmt.Sprintf("M%d", sigRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("J%d", sigRow), report.TanggalTTD)
	_ = f.SetCellStyle(sh, fmt.Sprintf("J%d", sigRow), fmt.Sprintf("M%d", sigRow), st.sigCenter)
	_ = f.SetRowHeight(sh, sigRow, 17)

	sigRow++
	_ = f.MergeCell(sh, fmt.Sprintf("J%d", sigRow), fmt.Sprintf("M%d", sigRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("J%d", sigRow), "Pejabat Penilai,")
	_ = f.SetCellStyle(sh, fmt.Sprintf("J%d", sigRow), fmt.Sprintf("M%d", sigRow), st.sigCenter)
	_ = f.SetRowHeight(sh, sigRow, 17)

	for i := 0; i < 3; i++ {
		_ = f.SetRowHeight(sh, sigRow+1+i, 18)
	}
	nameRow := sigRow + 4
	_ = f.MergeCell(sh, fmt.Sprintf("J%d", nameRow), fmt.Sprintf("M%d", nameRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("J%d", nameRow), report.PejabatPenilai.Nama)
	_ = f.SetCellStyle(sh, fmt.Sprintf("J%d", nameRow), fmt.Sprintf("M%d", nameRow), sigNameStyle(st, printCfg))
	_ = f.SetRowHeight(sh, nameRow, 18)

	nipRow := nameRow + 1
	_ = f.MergeCell(sh, fmt.Sprintf("J%d", nipRow), fmt.Sprintf("M%d", nipRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("J%d", nipRow), formatNIPDisplay(report.PejabatPenilai.NIP, printCfg))
	_ = f.SetCellStyle(sh, fmt.Sprintf("J%d", nipRow), fmt.Sprintf("M%d", nipRow), st.sigCenter)
	_ = f.SetRowHeight(sh, nipRow, 17)

	// Catatan kaki tunggal bersih (ejaan baku KBBI: "di atas")
	footRow := nipRow + 2
	catatanHeading := "Catatan:"
	penjelasanHeading := "Penjelasan pengisian terhadap lampiran di atas adalah sebagai berikut:"
	if !kbbi {
		catatanHeading = "Catatan :"
		penjelasanHeading = "Penjelasan pengisian terhadap lampiran diatas adalah sebagai berikut :"
	}
	notes := []struct {
		text string
		bold bool
	}{
		{catatanHeading, true},
		{"* AK (Angka Kredit) diisi bagi PNS yang memangku jabatan fungsional tertentu; bagi jabatan pelaksana/struktural diisi 0.", false},
		{"", false},
		{penjelasanHeading, true},
		{"1. Pada kolom 1 diisi nomor urut.", false},
		{"2. Pada kolom 2 diisi kegiatan tugas jabatan terkait pelaksanaan tugas dan fungsi jabatan.", false},
		{"3. Pada kolom 3 diisi nilai angka kredit target bagi PNS yang memangku jabatan fungsional tertentu.", false},
		{`4. Pada kolom 4 diisi target capaian kinerja berupa ukuran kuantitas ("jumlah").`, false},
		{"5. Pada kolom 5 diisi satuan dari hasil capaian kinerja target.", false},
		{`6. Pada kolom 6 diisi target capaian kinerja berupa ukuran kualitas ("persentase").`, false},
		{"7. Pada kolom 7 diisi nilai angka kredit realisasi bagi PNS yang memangku jabatan fungsional tertentu.", false},
		{"8. Pada kolom 8 diisi realisasi kuantitas hasil capaian kinerja dalam satu bulan.", false},
		{"9. Pada kolom 9 diisi satuan hasil capaian kinerja realisasi.", false},
		{"10. Pada kolom 10 diisi persentase kualitas/mutu capaian kinerja berdasarkan perbandingan realisasi terhadap target.", false},
		{"11. Pada kolom 11 diisi nilai capaian kinerja per kegiatan dan rata-rata capaian kinerja bulanan.", false},
	}
	for _, n := range notes {
		if n.text != "" {
			_ = f.MergeCell(sh, fmt.Sprintf("A%d", footRow), fmt.Sprintf("M%d", footRow))
			_ = f.SetCellValue(sh, fmt.Sprintf("A%d", footRow), n.text)
			if n.bold {
				_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", footRow), fmt.Sprintf("M%d", footRow), st.footBold)
			} else {
				_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", footRow), fmt.Sprintf("M%d", footRow), st.footText)
			}
		}
		_ = f.SetRowHeight(sh, footRow, 13.5)
		footRow++
	}
	lastRow = footRow - 1

	applyPageSetup(f, sh, printCfg)
	return finalRow, predRow, lastRow, nil
}

func buildRekapSheet(f *excelize.File, st styles, report model.MonthlyReport, pckaFinalRow, pckaPredRow int, printCfg model.PrintConfig) (lastRow int, err error) {
	sh := sheetRekap
	kbbi := useKBBI(printCfg)

	widths := map[string]float64{
		"A": 5.0, "B": 18.0, "C": 24.0, "D": 6.0,
		"E": 8.0, "F": 30.0, "G": 16.5, "H": 20.0,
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
	_ = f.SetRowHeight(sh, 2, 21)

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
	_ = f.SetRowHeight(sh, 5, 20)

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
	_ = f.SetRowHeight(sh, 6, 20)
	_ = f.SetRowHeight(sh, 7, 10)

	// Header tabel
	_ = f.MergeCell(sh, "B8", "D8")
	_ = f.SetCellValue(sh, "A8", "NO")
	_ = f.SetCellValue(sh, "B8", "NAMA / NIP")
	_ = f.SetCellValue(sh, "E8", "AK")
	_ = f.SetCellValue(sh, "F8", "JABATAN")
	_ = f.SetCellValue(sh, "G8", "CAPAIAN KINERJA")
	_ = f.SetCellValue(sh, "H8", "KETERANGAN")
	_ = f.SetCellStyle(sh, "A8", "H8", st.tblHdr)
	_ = f.SetRowHeight(sh, 8, 24)

	_ = f.MergeCell(sh, "B9", "D9")
	for _, nc := range []struct{ c, l string }{
		{"A", "(1)"}, {"B", "(2)"}, {"E", "(3)"}, {"F", "(4)"}, {"G", "(5)"}, {"H", "(6)"},
	} {
		_ = f.SetCellValue(sh, nc.c+"9", nc.l)
	}
	_ = f.SetCellStyle(sh, "A9", "H9", st.tblHdrNumBotDbl)
	_ = f.SetRowHeight(sh, 9, 19)

	// Baris 10: pegawai utama — rumus cross-sheet otomatis ke PCKA.SDMA
	_ = f.MergeCell(sh, "B10", "D10")
	namaNIP := strings.TrimSpace(report.Pegawai.Nama)
	if strings.TrimSpace(report.Pegawai.NIP) != "" {
		namaNIP += "\n" + formatNIPDisplay(report.Pegawai.NIP, printCfg)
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
	_ = f.SetRowHeight(sh, 10, 38)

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
				exName += "\n" + formatNIPDisplay(ex.NIP, printCfg)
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

	// Blok tanda tangan sinkron (ANRI 5/2021)
	sigRow := row + 2
	_ = f.MergeCell(sh, fmt.Sprintf("F%d", sigRow), fmt.Sprintf("H%d", sigRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("F%d", sigRow), report.TanggalTTD)
	_ = f.SetCellStyle(sh, fmt.Sprintf("F%d", sigRow), fmt.Sprintf("H%d", sigRow), st.sigCenter)
	_ = f.SetRowHeight(sh, sigRow, 17)

	sigRow++
	_ = f.MergeCell(sh, fmt.Sprintf("F%d", sigRow), fmt.Sprintf("H%d", sigRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("F%d", sigRow), "Pejabat Penilai,")
	_ = f.SetCellStyle(sh, fmt.Sprintf("F%d", sigRow), fmt.Sprintf("H%d", sigRow), st.sigCenter)
	_ = f.SetRowHeight(sh, sigRow, 17)

	for i := 0; i < 3; i++ {
		_ = f.SetRowHeight(sh, sigRow+1+i, 18)
	}
	nameRow := sigRow + 4
	_ = f.MergeCell(sh, fmt.Sprintf("F%d", nameRow), fmt.Sprintf("H%d", nameRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("F%d", nameRow), report.PejabatPenilai.Nama)
	_ = f.SetCellStyle(sh, fmt.Sprintf("F%d", nameRow), fmt.Sprintf("H%d", nameRow), sigNameStyle(st, printCfg))
	_ = f.SetRowHeight(sh, nameRow, 18)

	nipRow := nameRow + 1
	_ = f.MergeCell(sh, fmt.Sprintf("F%d", nipRow), fmt.Sprintf("H%d", nipRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("F%d", nipRow), formatNIPDisplay(report.PejabatPenilai.NIP, printCfg))
	_ = f.SetCellStyle(sh, fmt.Sprintf("F%d", nipRow), fmt.Sprintf("H%d", nipRow), st.sigCenter)
	_ = f.SetRowHeight(sh, nipRow, 17)

	footRow := nipRow + 2
	catatanHeading := "Catatan:"
	penjelasanHeading := "Penjelasan pengisian terhadap lampiran di atas adalah sebagai berikut:"
	if !kbbi {
		catatanHeading = "Catatan :"
		penjelasanHeading = "Penjelasan pengisian terhadap lampiran diatas adalah sebagai berikut :"
	}
	notes := []struct {
		text string
		bold bool
	}{
		{catatanHeading, true},
		{"* AK (Angka Kredit) diisi bagi PNS yang memangku jabatan fungsional tertentu; bagi jabatan pelaksana/struktural diisi 0.", false},
		{"", false},
		{penjelasanHeading, true},
		{"1. Pada kolom 1 diisi nomor urut.", false},
		{"2. Pada kolom 2 diisi nama dan NIP pegawai yang dinilai.", false},
		{"3. Pada kolom 3 diisi nilai angka kredit bagi PNS yang memangku jabatan fungsional tertentu.", false},
		{"4. Pada kolom 4 diisi nama jabatan yang diemban.", false},
		{"5. Pada kolom 5 diisi hasil rekapitulasi nilai capaian kinerja bulanan pegawai.", false},
		{"6. Pada kolom 6 diisi keterangan predikat capaian kinerja pegawai.", false},
	}
	for _, n := range notes {
		if n.text != "" {
			_ = f.MergeCell(sh, fmt.Sprintf("A%d", footRow), fmt.Sprintf("H%d", footRow))
			_ = f.SetCellValue(sh, fmt.Sprintf("A%d", footRow), n.text)
			if n.bold {
				_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", footRow), fmt.Sprintf("H%d", footRow), st.footBold)
			} else {
				_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", footRow), fmt.Sprintf("H%d", footRow), st.footText)
			}
		}
		_ = f.SetRowHeight(sh, footRow, 13.5)
		footRow++
	}
	lastRow = footRow - 1

	applyPageSetup(f, sh, printCfg)
	return lastRow, nil
}

func buildPKSheet(f *excelize.File, st styles, report model.MonthlyReport, printCfg model.PrintConfig) (lastRow int, err error) {
	sh := sheetPK
	kbbi := useKBBI(printCfg)

	// Lebar kolom proporsional agar seluruh header, teks sasaran/indikator, dan 12 bulan tidak terpotong
	widths := map[string]float64{
		"A": 5.5, "B": 28.0, "C": 5.5, "D": 44.0,
		"E": 11.5, "F": 13.0, "G": 11.5,
		"H": 6.0, "I": 6.0, "J": 6.0, "K": 6.0, "L": 6.0, "M": 6.0,
		"N": 6.0, "O": 6.0, "P": 6.0, "Q": 6.0, "R": 6.0, "S": 6.0,
		"T": 20.0,
	}
	for col, w := range widths {
		if err = f.SetColWidth(sh, col, col, w); err != nil {
			return
		}
	}

	pangkatLabel := "Pangkat/Golongan Ruang"
	if !kbbi {
		pangkatLabel = "Pangkat/Gol.Ruang"
	}

	// Identitas pegawai kiri atas: label A:B, nilai C:G (berhenti sejajar kolom G, tidak meluber ke kolom bulan JAN)
	meta := []struct {
		lbl, val string
	}{
		{"Nama", report.Pegawai.Nama},
		{"NIP", report.Pegawai.NIP},
		{pangkatLabel, report.Pegawai.PangkatGol},
		{"Jabatan", report.Pegawai.Jabatan},
		{"Unit Kerja", report.Pegawai.UnitKerja},
	}
	for i, m := range meta {
		r := 1 + i
		_ = f.MergeCell(sh, fmt.Sprintf("A%d", r), fmt.Sprintf("B%d", r))
		_ = f.MergeCell(sh, fmt.Sprintf("C%d", r), fmt.Sprintf("G%d", r))
		_ = f.SetCellValue(sh, fmt.Sprintf("A%d", r), m.lbl)
		_ = f.SetCellValue(sh, fmt.Sprintf("C%d", r), m.val)
		_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", r), fmt.Sprintf("B%d", r), st.pkMetaLabel)
		_ = f.SetCellStyle(sh, fmt.Sprintf("C%d", r), fmt.Sprintf("G%d", r), st.pkMetaValWrap)
		_ = f.SetRowHeight(sh, r, 17)
	}

	// Header SK kanan atas (O:T, lebar lega dari blok identitas)
	skLines := []struct {
		text string
		bold bool
	}{
		{report.SKHeader.Baris1, true},
		{report.SKHeader.Baris2, true},
		{"NOMOR : " + report.SKHeader.Nomor, false},
		{"TANGGAL : " + report.SKHeader.Tanggal, false},
	}
	for i, sl := range skLines {
		r := 1 + i
		_ = f.MergeCell(sh, fmt.Sprintf("O%d", r), fmt.Sprintf("T%d", r))
		_ = f.SetCellValue(sh, fmt.Sprintf("O%d", r), sl.text)
		if sl.bold {
			_ = f.SetCellStyle(sh, fmt.Sprintf("O%d", r), fmt.Sprintf("T%d", r), st.skHeaderBold)
		} else {
			_ = f.SetCellStyle(sh, fmt.Sprintf("O%d", r), fmt.Sprintf("T%d", r), st.skHeader)
		}
	}

	// Spacer baris 6 agar judul tidak menempel ke tabel identitas
	_ = f.SetRowHeight(sh, 6, 10)

	// Judul PK (baris 7-8)
	_ = f.MergeCell(sh, "A7", "T7")
	_ = f.SetCellValue(sh, "A7", "FORMULIR PERJANJIAN KINERJA INDIVIDU")
	_ = f.SetCellStyle(sh, "A7", "T7", st.title)
	_ = f.SetRowHeight(sh, 7, 22)

	subTitle := strings.ToUpper(strings.TrimSpace(report.Pegawai.Jabatan + " " + report.Pegawai.UnitKerja))
	_ = f.MergeCell(sh, "A8", "T8")
	_ = f.SetCellValue(sh, "A8", subTitle)
	_ = f.SetCellStyle(sh, "A8", "T8", st.subTitle)
	_ = f.SetRowHeight(sh, 8, 19)
	_ = f.SetRowHeight(sh, 9, 8)

	// Header tabel PK (baris 10-12)
	for _, m := range []string{"A10:A11", "B10:B11", "C10:C11", "D10:D11", "E10:E11", "F10:F11", "G10:G11", "H10:S10", "T10:T11", "C12:D12", "H12:S12"} {
		parts := strings.Split(m, ":")
		_ = f.MergeCell(sh, parts[0], parts[1])
	}
	_ = f.SetCellValue(sh, "A10", "NO")
	_ = f.SetCellValue(sh, "B10", "SASARAN KEGIATAN")
	_ = f.SetCellValue(sh, "C10", "NO")
	_ = f.SetCellValue(sh, "D10", "INDIKATOR KINERJA")
	_ = f.SetCellValue(sh, "E10", "TARGET MUTU (%)")
	_ = f.SetCellValue(sh, "F10", "TARGET KUANTITAS")
	_ = f.SetCellValue(sh, "G10", "SATUAN")
	_ = f.SetCellValue(sh, "H10", "WAKTU PENYELESAIAN")
	_ = f.SetCellValue(sh, "T10", "PAGU ANGGARAN\n(dalam rupiah)")

	monthsShort := [12]string{"JAN", "FEB", "MAR", "APR", "MEI", "JUN", "JUL", "AGU", "SEP", "OKT", "NOV", "DES"}
	for i, ms := range monthsShort {
		col, _ := excelize.ColumnNumberToName(8 + i)
		_ = f.SetCellValue(sh, fmt.Sprintf("%s11", col), ms)
	}
	_ = f.SetCellStyle(sh, "A10", "T11", st.tblHdr)
	_ = f.SetRowHeight(sh, 10, 22)
	_ = f.SetRowHeight(sh, 11, 22)

	for _, nc := range []struct{ c, l string }{
		{"A", "(1)"}, {"B", "(2)"}, {"C", "(3)"}, {"E", "(4)"},
		{"F", "(5)"}, {"G", "(6)"}, {"H", "(7)"}, {"T", "(8)"},
	} {
		_ = f.SetCellValue(sh, nc.c+"12", nc.l)
	}
	_ = f.SetCellStyle(sh, "A12", "T12", st.tblHdrNumBotDbl)
	_ = f.SetRowHeight(sh, 12, 19)

	// Isi baris indikator (otomatis merge sasaran kegiatan sama + bagi tinggi baris bila teks panjang)
	row := 13
	sasaranStart := row
	sasaranNo := 1
	rowHeights := map[int]float64{}

	for i, ind := range report.Indikator {
		isAlt := i%2 == 1
		cCenter := st.cellCenter
		cSasaran := st.pkSasaran
		cIndikator := st.pkIndikator
		cMutu := st.pkTargetMutu
		cQty := st.pkTargetQty
		cPaguDash := st.pkPaguDash
		if isAlt {
			cCenter = st.cellCenterAlt
			cSasaran = st.pkSasaranAlt
			cIndikator = st.pkIndikatorAlt
			cMutu = st.pkTargetMutuAlt
			cQty = st.pkTargetQtyAlt
			cPaguDash = st.pkPaguDashAlt
		}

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
			mark := "–"
			cellStyle := st.pkCheck
			if ind.PKBulanChecklist[m] {
				mark = "✓"
				cellStyle = st.pkCheckMark
			}
			_ = f.SetCellValue(sh, fmt.Sprintf("%s%d", col, row), mark)
			_ = f.SetCellStyle(sh, fmt.Sprintf("%s%d", col, row), fmt.Sprintf("%s%d", col, row), cellStyle)
		}

		pagu := strings.TrimSpace(ind.PKPaguAnggaran)
		if pagu == "" {
			_ = f.SetCellValue(sh, fmt.Sprintf("T%d", row), "-")
			_ = f.SetCellStyle(sh, fmt.Sprintf("T%d", row), fmt.Sprintf("T%d", row), cPaguDash)
		} else {
			_ = f.SetCellValue(sh, fmt.Sprintf("T%d", row), pagu)
			_ = f.SetCellStyle(sh, fmt.Sprintf("T%d", row), fmt.Sprintf("T%d", row), cCenter)
		}

		_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", row), fmt.Sprintf("A%d", row), cCenter)
		_ = f.SetCellStyle(sh, fmt.Sprintf("B%d", row), fmt.Sprintf("B%d", row), cSasaran)
		_ = f.SetCellStyle(sh, fmt.Sprintf("C%d", row), fmt.Sprintf("C%d", row), cCenter)
		_ = f.SetCellStyle(sh, fmt.Sprintf("D%d", row), fmt.Sprintf("D%d", row), cIndikator)
		_ = f.SetCellStyle(sh, fmt.Sprintf("E%d", row), fmt.Sprintf("E%d", row), cMutu)
		_ = f.SetCellStyle(sh, fmt.Sprintf("F%d", row), fmt.Sprintf("F%d", row), cQty)
		_ = f.SetCellStyle(sh, fmt.Sprintf("G%d", row), fmt.Sprintf("G%d", row), cCenter)

		rh := estimateRowHeight(ind.Nama, 40, 38) + 4
		rowHeights[row] = rh
		_ = f.SetRowHeight(sh, row, rh)

		isLast := i == len(report.Indikator)-1
		sameNext := !isLast && strings.TrimSpace(report.Indikator[i+1].SasaranKegiatan) == strings.TrimSpace(ind.SasaranKegiatan)
		if !sameNext {
			if row > sasaranStart {
				_ = f.MergeCell(sh, fmt.Sprintf("A%d", sasaranStart), fmt.Sprintf("A%d", row))
				_ = f.MergeCell(sh, fmt.Sprintf("B%d", sasaranStart), fmt.Sprintf("B%d", row))
				_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", sasaranStart), fmt.Sprintf("A%d", row), st.cellCenter)
				_ = f.SetCellStyle(sh, fmt.Sprintf("B%d", sasaranStart), fmt.Sprintf("B%d", row), st.pkSasaran)
			}
			needed := estimateRowHeight(ind.SasaranKegiatan, 24, 38) + 14
			totalH := 0.0
			for rr := sasaranStart; rr <= row; rr++ {
				totalH += rowHeights[rr]
			}
			if needed > totalH {
				extra := (needed - totalH) / float64(row-sasaranStart+1)
				for rr := sasaranStart; rr <= row; rr++ {
					_ = f.SetRowHeight(sh, rr, rowHeights[rr]+extra)
				}
			}
			sasaranStart = row + 1
			sasaranNo++
		}
		row++
	}

	// Blok tanda tangan ganda simetris (B:D vs L:T; ANRI 5/2021: diakhiri koma, nama Title Case Bold tanpa garis bawah)
	sigRow := row + 2
	tanggalPK := strings.TrimSpace(report.TanggalPK)
	if tanggalPK == "" {
		tanggalPK = calc.DefaultTanggalPK(report.Pegawai.Kota, report.Tahun)
	}
	_ = f.MergeCell(sh, fmt.Sprintf("L%d", sigRow), fmt.Sprintf("T%d", sigRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("L%d", sigRow), tanggalPK)
	_ = f.SetCellStyle(sh, fmt.Sprintf("L%d", sigRow), fmt.Sprintf("T%d", sigRow), st.sigCenter)
	_ = f.SetRowHeight(sh, sigRow, 18)

	sigRow++
	_ = f.MergeCell(sh, fmt.Sprintf("B%d", sigRow), fmt.Sprintf("D%d", sigRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("B%d", sigRow), "Atasan Pejabat Penilai,")
	_ = f.SetCellStyle(sh, fmt.Sprintf("B%d", sigRow), fmt.Sprintf("D%d", sigRow), st.sigCenter)
	_ = f.MergeCell(sh, fmt.Sprintf("L%d", sigRow), fmt.Sprintf("T%d", sigRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("L%d", sigRow), "Pejabat Penilai,")
	_ = f.SetCellStyle(sh, fmt.Sprintf("L%d", sigRow), fmt.Sprintf("T%d", sigRow), st.sigCenter)
	_ = f.SetRowHeight(sh, sigRow, 17)

	for i := 0; i < 3; i++ {
		_ = f.SetRowHeight(sh, sigRow+1+i, 18)
	}
	nameRow := sigRow + 4
	_ = f.MergeCell(sh, fmt.Sprintf("B%d", nameRow), fmt.Sprintf("D%d", nameRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("B%d", nameRow), report.AtasanPenilai.Nama)
	_ = f.SetCellStyle(sh, fmt.Sprintf("B%d", nameRow), fmt.Sprintf("D%d", nameRow), sigNameStyle(st, printCfg))
	_ = f.MergeCell(sh, fmt.Sprintf("L%d", nameRow), fmt.Sprintf("T%d", nameRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("L%d", nameRow), report.PejabatPenilai.Nama)
	_ = f.SetCellStyle(sh, fmt.Sprintf("L%d", nameRow), fmt.Sprintf("T%d", nameRow), sigNameStyle(st, printCfg))
	_ = f.SetRowHeight(sh, nameRow, 18)

	nipRow := nameRow + 1
	_ = f.MergeCell(sh, fmt.Sprintf("B%d", nipRow), fmt.Sprintf("D%d", nipRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("B%d", nipRow), formatNIPDisplay(report.AtasanPenilai.NIP, printCfg))
	_ = f.SetCellStyle(sh, fmt.Sprintf("B%d", nipRow), fmt.Sprintf("D%d", nipRow), st.sigCenter)
	_ = f.MergeCell(sh, fmt.Sprintf("L%d", nipRow), fmt.Sprintf("T%d", nipRow))
	_ = f.SetCellValue(sh, fmt.Sprintf("L%d", nipRow), formatNIPDisplay(report.PejabatPenilai.NIP, printCfg))
	_ = f.SetCellStyle(sh, fmt.Sprintf("L%d", nipRow), fmt.Sprintf("T%d", nipRow), st.sigCenter)
	_ = f.SetRowHeight(sh, nipRow, 17)

	footRow := nipRow + 2
	penjelasanHeading := "* Penjelasan pengisian terhadap lampiran di atas adalah sebagai berikut:"
	if !kbbi {
		penjelasanHeading = "* Penjelasan pengisian terhadap lampiran diatas adalah sebagai berikut :"
	}
	notes := []struct {
		text string
		bold bool
	}{
		{penjelasanHeading, true},
		{"1. Pada kolom 1 diisi nomor urut.", false},
		{"2. Pada kolom 2 diisi sasaran kegiatan terkait pelaksanaan tugas dan fungsi jabatan.", false},
		{"3. Pada kolom 3 diisi indikator kinerja untuk mencapai sasaran kegiatan.", false},
		{`4. Pada kolom 4 diisi target capaian kinerja berupa ukuran kualitas ("persentase").`, false},
		{`5. Pada kolom 5 diisi target capaian kinerja berupa ukuran kuantitas ("jumlah").`, false},
		{"6. Pada kolom 6 diisi satuan dari hasil capaian kinerja.", false},
		{"7. Pada kolom 7 diisi dengan tanda centang pada akhir waktu penyelesaian capaian kinerja.", false},
		{"8. Pada kolom 8 diisi pagu anggaran kegiatan dalam rupiah (apabila ada).", false},
	}
	for _, n := range notes {
		_ = f.MergeCell(sh, fmt.Sprintf("A%d", footRow), fmt.Sprintf("T%d", footRow))
		_ = f.SetCellValue(sh, fmt.Sprintf("A%d", footRow), n.text)
		if n.bold {
			_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", footRow), fmt.Sprintf("T%d", footRow), st.footBold)
		} else {
			_ = f.SetCellStyle(sh, fmt.Sprintf("A%d", footRow), fmt.Sprintf("T%d", footRow), st.footText)
		}
		_ = f.SetRowHeight(sh, footRow, 13.5)
		footRow++
	}
	lastRow = footRow - 1

	applyPageSetup(f, sh, printCfg)
	return lastRow, nil
}
