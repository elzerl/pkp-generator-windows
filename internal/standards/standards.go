package standards

import (
	"regexp"
	"strings"
	"unicode"

	"pkp-generator/internal/calc"
	"pkp-generator/internal/model"
)

var multiSpaceRe = regexp.MustCompile(`\s+`)
var nonDigitRe = regexp.MustCompile(`\D+`)
var pangkatRe = regexp.MustCompile(`(?i)^([a-zA-Z\s\.]+?)(?:,|\(|\s)+\s*([IVX]{1,4})\s*/\s*([a-eA-E])\s*\)?$`)
var unitParenRe = regexp.MustCompile(`^\(([^)]+)\)$`)

// kataTugas adalah kata depan/penghubung/partikel yang ditulis huruf kecil pada judul EYD V
// kecuali berada di awal judul atau tepat setelah tanda titik dua (:).
var kataTugas = map[string]bool{
	"di": true, "ke": true, "dari": true, "dan": true, "atau": true, "yang": true,
	"untuk": true, "pada": true, "dalam": true, "dengan": true, "atas": true,
	"terhadap": true, "oleh": true, "kepada": true, "bagi": true, "sebagai": true,
	"serta": true, "secara": true, "tentang": true, "antara": true, "melalui": true,
	"guna": true, "demi": true, "hingga": true, "sampai": true, "tanpa": true,
	"agar": true, "supaya": true, "maupun": true, "seraya": true, "namun": true,
	"tetapi": true, "karena": true, "sebab": true,
}

// officialAcronyms selalu ditulis huruf kapital penuh dalam judul maupun kalimat.
var officialAcronyms = map[string]string{
	"pns": "PNS", "asn": "ASN", "nip": "NIP", "ptsp": "PTSP", "sipp": "SIPP",
	"skp": "SKP", "pkp": "PKP", "pk": "PK", "ma": "MA", "ri": "RI", "bkn": "BKN",
	"ak": "AK", "sk": "SK", "pn": "PN", "pt": "PT", "uu": "UU", "pp": "PP",
	"anri": "ANRI", "kbbi": "KBBI", "eyd": "EYD", "sdma": "SDMA", "sek": "SEK",
	"id": "ID", "rp": "Rp",
}

var romanNumerals = map[string]string{
	"i": "I", "ii": "II", "iii": "III", "iv": "IV", "v": "V", "vi": "VI",
	"vii": "VII", "viii": "VIII", "ix": "IX", "x": "X", "xi": "XI", "xii": "XII",
}

var nameParticles = map[string]bool{
	"bin": true, "binti": true, "van": true, "der": true, "de": true, "da": true,
}

// Daftar gelar baku EYD V (lowercase tanpa titik/spasi sebagai kunci -> bentuk baku).
var canonicalDegrees = map[string]string{
	"sh": "S.H.", "shi": "S.H.I.", "mh": "M.H.", "mhi": "M.H.I.", "mkn": "M.Kn.",
	"se": "S.E.", "mm": "M.M.", "msi": "M.Si.", "me": "M.E.", "mak": "M.Ak.",
	"skom": "S.Kom.", "mkom": "M.Kom.", "ssos": "S.Sos.", "msos": "M.Sos.",
	"spd": "S.Pd.", "spdi": "S.Pd.I.", "mpd": "M.Pd.", "sip": "S.IP.", "mip": "M.IP.",
	"st": "S.T.", "mt": "M.T.", "spsi": "S.Psi.", "mpsi": "M.Psi.",
	"si": "S.I.", "ss": "S.S.", "spti": "S.Pt.", "sp": "S.P.", "skm": "S.K.M.",
	"sap": "S.AP.", "map": "M.AP.", "sm": "S.M.", "sak": "S.Ak.", "sttp": "S.STP.",
	"sstp": "S.STP.", "mba": "M.B.A.", "msc": "M.Sc.", "llm": "LL.M.", "phd": "Ph.D.",
	"amd": "A.Md.", "amdkom": "A.Md.Kom.", "amdkep": "A.Md.Kep.", "amdhk": "A.Md.Hk.",
	"dr": "Dr.", "prof": "Prof.", "drs": "Drs.", "dra": "Dra.", "ir": "Ir.",
	"h": "H.", "hj": "Hj.", "ns": "Ns.", "apt": "Apt.", "kh": "K.H.",
}

// Phrase & single-word KBBI corrections (case-insensitive pattern -> replacement).
var kbbiReplacements = []struct {
	re   *regexp.Regexp
	repl string
}{
	{regexp.MustCompile(`(?i)\bpenelaah\s+kelengkapan\b`), "penelaahan kelengkapan"},
	{regexp.MustCompile(`(?i)\bijin\b`), "izin"},
	{regexp.MustCompile(`(?i)\bdiatas\b`), "di atas"},
	{regexp.MustCompile(`(?i)\bdibawah\b`), "di bawah"},
	{regexp.MustCompile(`(?i)\bdidalam\b`), "di dalam"},
	{regexp.MustCompile(`(?i)\bdiluar\b`), "di luar"},
	{regexp.MustCompile(`(?i)\banalisa\b`), "analisis"},
	{regexp.MustCompile(`(?i)\bkwalitas\b`), "kualitas"},
	{regexp.MustCompile(`(?i)\bjadual\b`), "jadwal"},
	{regexp.MustCompile(`(?i)\bresiko\b`), "risiko"},
	{regexp.MustCompile(`(?i)\bsistim\b`), "sistem"},
	{regexp.MustCompile(`(?i)\baktifitas\b`), "aktivitas"},
	{regexp.MustCompile(`(?i)\befektifitas\b`), "efektivitas"},
	{regexp.MustCompile(`(?i)\bpersentase\b`), "persentase"},
	{regexp.MustCompile(`(?i)\bprosentase\b`), "persentase"},
	{regexp.MustCompile(`(?i)\bregister\s+perkara\b`), "buku register perkara"},
	{regexp.MustCompile(`(?i)\bpenghitungan\b`), "penghitungan"},
	{regexp.MustCompile(`(?i)\bpangkat/gol\.?\s*ruang\b`), "Pangkat/Golongan Ruang"},
}

func collapseSpaces(s string) string {
	return strings.TrimSpace(multiSpaceRe.ReplaceAllString(s, " "))
}

func applyCaseLike(orig, repl string) string {
	if orig == "" || repl == "" {
		return repl
	}
	allUpper := true
	hasLetter := false
	for _, r := range orig {
		if unicode.IsLetter(r) {
			hasLetter = true
			if !unicode.IsUpper(r) {
				allUpper = false
				break
			}
		}
	}
	if hasLetter && allUpper && len([]rune(orig)) > 1 {
		return strings.ToUpper(repl)
	}
	firstOrig := []rune(orig)[0]
	if unicode.IsUpper(firstOrig) {
		rr := []rune(repl)
		rr[0] = unicode.ToUpper(rr[0])
		return string(rr)
	}
	return repl
}

// FixKBBISpelling merapikan spasi berlebih dan mengganti kata tidak baku sesuai KBBI.
func FixKBBISpelling(s string) string {
	s = collapseSpaces(s)
	if s == "" {
		return ""
	}
	for _, rule := range kbbiReplacements {
		repl := rule.repl
		s = rule.re.ReplaceAllStringFunc(s, func(match string) string {
			// Khusus frasa dengan "Pangkat/Golongan Ruang" jangan di-uppercase
			if repl == "Pangkat/Golongan Ruang" {
				return repl
			}
			return applyCaseLike(match, repl)
		})
	}
	return collapseSpaces(s)
}

func toTitleWord(w string) string {
	if w == "" {
		return ""
	}
	rr := []rune(strings.ToLower(w))
	rr[0] = unicode.ToUpper(rr[0])
	return string(rr)
}

func formatTitleToken(tok string, isFirst bool) string {
	if tok == "" {
		return ""
	}
	// Pisahkan tanda baca pembuka/penutup
	prefix := ""
	suffix := ""
	runes := []rune(tok)
	start := 0
	end := len(runes)
	for start < end && strings.ContainsRune("([{\"'“‘", runes[start]) {
		prefix += string(runes[start])
		start++
	}
	for end > start && strings.ContainsRune(")]}\"'”’,.;:!?", runes[end-1]) {
		suffix = string(runes[end-1]) + suffix
		end--
	}
	core := string(runes[start:end])
	if core == "" {
		return tok
	}

	// Tangani kata ulang bertanda hubung (mis. Undang-Undang, asas-asas)
	if strings.Contains(core, "-") {
		parts := strings.Split(core, "-")
		for i, p := range parts {
			parts[i] = formatSingleTitleCore(p, isFirst && i == 0 || len(parts) > 1)
		}
		return prefix + strings.Join(parts, "-") + suffix
	}
	return prefix + formatSingleTitleCore(core, isFirst) + suffix
}

func formatSingleTitleCore(core string, forceCap bool) string {
	lower := strings.ToLower(core)
	if ac, ok := officialAcronyms[lower]; ok {
		return ac
	}
	if rm, ok := romanNumerals[lower]; ok {
		return rm
	}
	// Khusus kata "II/c" dsb.
	if strings.Contains(core, "/") {
		parts := strings.Split(core, "/")
		for i, p := range parts {
			pl := strings.ToLower(p)
			if rm, ok := romanNumerals[pl]; ok && i == 0 {
				parts[i] = rm
			} else if len(p) == 1 && i == 1 {
				parts[i] = strings.ToLower(p)
			} else {
				parts[i] = formatSingleTitleCore(p, true)
			}
		}
		return strings.Join(parts, "/")
	}
	if !forceCap && kataTugas[lower] {
		return lower
	}
	return toTitleWord(core)
}

// FormatTitleEYD memformat judul/indikator/jabatan/unit kerja sesuai kaidah EYD V & KBBI.
func FormatTitleEYD(s string) string {
	s = FixKBBISpelling(s)
	if s == "" {
		return ""
	}
	tokens := strings.Fields(s)
	afterColon := true
	for i, tok := range tokens {
		tokens[i] = formatTitleToken(tok, i == 0 || afterColon)
		afterColon = strings.HasSuffix(tok, ":")
	}
	return strings.Join(tokens, " ")
}

func formatDegreeToken(tok string) string {
	t := strings.TrimSpace(tok)
	if t == "" {
		return ""
	}
	// Pertahankan perbedaan "dr." (dokter, huruf kecil) vs "Dr." (Doktor, huruf besar)
	if t == "dr" || t == "dr." {
		return "dr."
	}
	if t == "Dr" || t == "Dr." {
		return "Dr."
	}
	key := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(t, ".", ""), " ", ""))
	if canon, ok := canonicalDegrees[key]; ok {
		return canon
	}
	// Fallback: pastikan diakhiri titik bila tampak seperti singkatan gelar (<= 6 huruf)
	if len([]rune(t)) <= 6 && !strings.HasSuffix(t, ".") {
		return t + "."
	}
	return t
}

func isFrontDegree(tok string) bool {
	if tok == "dr" || tok == "dr." || tok == "Dr" || tok == "Dr." {
		return true
	}
	key := strings.ToLower(strings.ReplaceAll(tok, ".", ""))
	switch key {
	case "prof", "drs", "dra", "ir", "h", "hj", "kh", "ns", "apt":
		return true
	}
	return false
}

// FormatPersonNameEYD memformat nama orang menjadi Title Case dengan gelar depan/belakang baku EYD V.
func FormatPersonNameEYD(s string) string {
	s = collapseSpaces(s)
	if s == "" {
		return ""
	}
	// Pisahkan nama & gelar belakang yang dipisah koma
	segments := strings.Split(s, ",")
	namePart := collapseSpaces(segments[0])
	backDegrees := []string{}
	for _, seg := range segments[1:] {
		seg = collapseSpaces(seg)
		if seg == "" {
			continue
		}
		backDegrees = append(backDegrees, formatDegreeToken(seg))
	}

	// Pisahkan gelar depan (mis. Dr., H., Hj., Prof., dr.)
	words := strings.Fields(namePart)
	frontDegrees := []string{}
	idx := 0
	for idx < len(words) && isFrontDegree(words[idx]) {
		frontDegrees = append(frontDegrees, formatDegreeToken(words[idx]))
		idx++
	}

	nameWords := words[idx:]
	formattedNameWords := make([]string, 0, len(nameWords))
	for i, w := range nameWords {
		lower := strings.ToLower(w)
		if i > 0 && nameParticles[lower] {
			formattedNameWords = append(formattedNameWords, lower)
			continue
		}
		if strings.HasPrefix(lower, "al-") || strings.HasPrefix(lower, "el-") {
			parts := strings.SplitN(w, "-", 2)
			formattedNameWords = append(formattedNameWords, strings.ToLower(parts[0])+"-"+toTitleWord(parts[1]))
			continue
		}
		// Pertahankan inisial satu huruf ber-titik (mis. "A.", "M.")
		if len([]rune(w)) == 2 && strings.HasSuffix(w, ".") && unicode.IsLetter([]rune(w)[0]) {
			formattedNameWords = append(formattedNameWords, strings.ToUpper(w))
			continue
		}
		formattedNameWords = append(formattedNameWords, toTitleWord(w))
	}

	mainParts := append(frontDegrees, formattedNameWords...)
	out := strings.Join(mainParts, " ")
	if len(backDegrees) > 0 {
		if out != "" {
			out += ", " + strings.Join(backDegrees, ", ")
		} else {
			out = strings.Join(backDegrees, ", ")
		}
	}
	return out
}

// FormatNIPBKN memformat NIP sesuai Perka BKN No. 43/2007:
// "NIP" kapital tanpa titik, diikuti 18 digit tanpa spasi atau tanda baca.
func FormatNIPBKN(raw string, withPrefix bool) string {
	raw = collapseSpaces(raw)
	digits := nonDigitRe.ReplaceAllString(raw, "")
	if len(digits) == 18 {
		if withPrefix {
			return "NIP " + digits
		}
		return digits
	}
	cleaned := strings.TrimSpace(strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(raw, "NIP."), "NIP"), "nip."))
	cleaned = strings.TrimSpace(cleaned)
	if cleaned == "" {
		if withPrefix {
			return "NIP"
		}
		return ""
	}
	if withPrefix {
		return "NIP " + cleaned
	}
	return cleaned
}

// FormatPangkatBKN menormalkan pangkat/golongan ruang ke format baku BKN: "<Pangkat>, <ROMAN>/<huruf kecil>".
// Contoh: "Pengatur  (II/c)" -> "Pengatur, II/c".
func FormatPangkatBKN(raw string) string {
	raw = collapseSpaces(raw)
	if raw == "" {
		return ""
	}
	if m := pangkatRe.FindStringSubmatch(raw); len(m) == 4 {
		rank := FormatTitleEYD(strings.TrimSpace(m[1]))
		gol := strings.ToUpper(strings.TrimSpace(m[2]))
		ruang := strings.ToLower(strings.TrimSpace(m[3]))
		return rank + ", " + gol + "/" + ruang
	}
	return FormatTitleEYD(raw)
}

// FormatSentenceKBBI merapikan uraian kalimat kegiatan tugas jabatan sesuai KBBI & EYD V.
func FormatSentenceKBBI(s string) string {
	s = FixKBBISpelling(s)
	if s == "" {
		return ""
	}
	tokens := strings.Fields(s)
	for i, tok := range tokens {
		clean := strings.Trim(tok, ".,;:()[]\"'")
		lower := strings.ToLower(clean)
		if ac, ok := officialAcronyms[lower]; ok {
			tokens[i] = strings.Replace(tok, clean, ac, 1)
			continue
		}
		// Jangan ubah kata yang sudah sengaja diawali kapital di tengah (mis. Penuntut Umum, Pidana Anak, Buku Register)
		if i == 0 {
			rr := []rune(tok)
			rr[0] = unicode.ToUpper(rr[0])
			tokens[i] = string(rr)
		}
	}
	return strings.Join(tokens, " ")
}

// FormatUnitLabel merapikan label satuan. Jika titleCase=true, huruf awal kapital (mis. sheet PK: "Surat", "Dokumen").
func FormatUnitLabel(s string, titleCase bool) string {
	s = FixKBBISpelling(s)
	if s == "" {
		return ""
	}
	s = unitParenRe.ReplaceAllString(s, "$1")
	if titleCase {
		return FormatTitleEYD(s)
	}
	return strings.ToLower(s)
}

// NormalizeReport mengembalikan salinan laporan yang seluruh teksnya telah distandarkan ke KBBI (EYD V) & BKN/ANRI.
func NormalizeReport(r model.MonthlyReport) model.MonthlyReport {
	out := calc.CloneReport(r)
	out.Pegawai.Nama = FormatPersonNameEYD(out.Pegawai.Nama)
	out.Pegawai.NIP = FormatNIPBKN(out.Pegawai.NIP, false)
	out.Pegawai.PangkatGol = FormatPangkatBKN(out.Pegawai.PangkatGol)
	out.Pegawai.Jabatan = FormatTitleEYD(out.Pegawai.Jabatan)
	out.Pegawai.UnitKerja = FormatTitleEYD(out.Pegawai.UnitKerja)
	out.Pegawai.UnitKerjaSingkat = FormatTitleEYD(out.Pegawai.UnitKerjaSingkat)
	out.Pegawai.Kota = FormatTitleEYD(out.Pegawai.Kota)

	out.PejabatPenilai.Nama = FormatPersonNameEYD(out.PejabatPenilai.Nama)
	out.PejabatPenilai.NIP = FormatNIPBKN(out.PejabatPenilai.NIP, false)

	out.AtasanPenilai.Nama = FormatPersonNameEYD(out.AtasanPenilai.Nama)
	out.AtasanPenilai.NIP = FormatNIPBKN(out.AtasanPenilai.NIP, false)

	for i := range out.Indikator {
		ind := &out.Indikator[i]
		ind.Nama = FormatTitleEYD(ind.Nama)
		ind.SasaranKegiatan = FormatTitleEYD(ind.SasaranKegiatan)
		ind.PKSatuan = FormatUnitLabel(ind.PKSatuan, true)
		for j := range ind.Kegiatan {
			k := &ind.Kegiatan[j]
			k.Uraian = FormatSentenceKBBI(k.Uraian)
			k.Satuan = FormatUnitLabel(k.Satuan, false)
		}
	}
	for i := range out.RekapExtra {
		ex := &out.RekapExtra[i]
		ex.Nama = FormatPersonNameEYD(ex.Nama)
		ex.NIP = FormatNIPBKN(ex.NIP, false)
		ex.Jabatan = FormatTitleEYD(ex.Jabatan)
	}
	return out
}

// BuildPreviewDiff membandingkan data laporan sebelum dan sesudah penerapan standar KBBI (EYD V) & BKN.
func BuildPreviewDiff(r model.MonthlyReport) []model.StandardFieldChange {
	norm := NormalizeReport(r)
	changes := []model.StandardFieldChange{}
	add := func(field, before, after, rule string) {
		if before != after {
			changes = append(changes, model.StandardFieldChange{
				Field:  field,
				Before: before,
				After:  after,
				Rule:   rule,
			})
		}
	}

	add("Nama Pegawai", r.Pegawai.Nama, norm.Pegawai.Nama, "EYD V Title Case & Gelar")
	add("NIP Pegawai", r.Pegawai.NIP, norm.Pegawai.NIP, "Perka BKN 43/2007 (18 digit tanpa spasi)")
	add("Pangkat/Golongan Ruang", r.Pegawai.PangkatGol, norm.Pegawai.PangkatGol, "Standar BKN (Pangkat, II/c)")
	add("Jabatan", r.Pegawai.Jabatan, norm.Pegawai.Jabatan, "EYD V Title Case")
	add("Unit Kerja", r.Pegawai.UnitKerja, norm.Pegawai.UnitKerja, "EYD V Title Case")
	add("Pejabat Penilai", r.PejabatPenilai.Nama, norm.PejabatPenilai.Nama, "EYD V / ANRI 5/2021 (Title Case & Gelar)")
	add("NIP Pejabat Penilai", r.PejabatPenilai.NIP, norm.PejabatPenilai.NIP, "Perka BKN 43/2007 (18 digit tanpa spasi)")
	add("Atasan Penilai", r.AtasanPenilai.Nama, norm.AtasanPenilai.Nama, "EYD V / ANRI 5/2021 (Title Case & Gelar)")
	add("NIP Atasan Penilai", r.AtasanPenilai.NIP, norm.AtasanPenilai.NIP, "Perka BKN 43/2007 (18 digit tanpa spasi)")

	for i := range r.Indikator {
		add("Indikator "+r.Indikator[i].Kode, r.Indikator[i].Nama, norm.Indikator[i].Nama, "KBBI & EYD V Judul")
		add("Sasaran "+r.Indikator[i].Kode, r.Indikator[i].SasaranKegiatan, norm.Indikator[i].SasaranKegiatan, "KBBI & EYD V Judul")
		for j := range r.Indikator[i].Kegiatan {
			add("Kegiatan "+r.Indikator[i].Kegiatan[j].Kode, r.Indikator[i].Kegiatan[j].Uraian, norm.Indikator[i].Kegiatan[j].Uraian, "KBBI Kalimat Baku")
		}
	}
	return changes
}
