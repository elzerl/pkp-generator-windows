package prompt

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"pkp-generator/internal/calc"
	"pkp-generator/internal/model"
	"pkp-generator/internal/store"
)

var jsonFenceRe = regexp.MustCompile("(?s)```(?:json|JSON)?\\s*(\\{.*?\\})\\s*```")

// BuildPromptMaster menyusun teks Prompt Master dinamis yang siap disalin ke AI apa pun.
func BuildPromptMaster(data model.AppData, report model.MonthlyReport, userNote string) string {
	rules := strings.TrimSpace(data.PromptConfig.CustomSystemRules)
	if rules == "" {
		rules = store.DefaultSystemRules
	}

	var b strings.Builder
	b.WriteString("=== PROMPT MASTER PKP BULANAN (MAHKAMAH AGUNG RI) ===\n")
	b.WriteString(rules)
	b.WriteString("\n\n=== KONTEKS LAPORAN AKTIF ===\n")
	fmt.Fprintf(&b, "Periode Laporan : %s %d (ID: %s)\n", calc.MonthName(report.Bulan), report.Tahun, report.ID)
	fmt.Fprintf(&b, "Tanggal TTD     : %s\n", report.TanggalTTD)
	fmt.Fprintf(&b, "Pegawai         : %s (NIP: %s | Jabatan: %s)\n", report.Pegawai.Nama, report.Pegawai.NIP, report.Pegawai.Jabatan)
	fmt.Fprintf(&b, "Pangkat/Gol     : %s\n", report.Pegawai.PangkatGol)
	fmt.Fprintf(&b, "Unit Kerja      : %s\n", report.Pegawai.UnitKerja)
	fmt.Fprintf(&b, "Pejabat Penilai : %s (NIP: %s)\n", report.PejabatPenilai.Nama, report.PejabatPenilai.NIP)

	b.WriteString("\n=== DAFTAR INDIKATOR & KEGIATAN TUGAS JABATAN SAAT INI ===\n")
	for _, ind := range report.Indikator {
		fmt.Fprintf(&b, "\n[%s] %s\n", ind.Kode, ind.Nama)
		for _, k := range ind.Kegiatan {
			fmt.Fprintf(&b, "  - %s | Target: %g %s | Realisasi saat ini: %g | AK: %g | Uraian: %s\n",
				k.Kode, k.Target, k.Satuan, k.Realisasi, k.AKTarget, k.Uraian)
		}
	}

	b.WriteString("\n=== SKEMA JSON WAJIB (KELUARKAN HANYA FIELD YANG PERLU DIUBAH) ===\n")
	b.WriteString("```json\n")
	b.WriteString(`{
  "bulan": 1,
  "tahun": 2027,
  "tanggal_ttd": "Pagar Alam, 29 Januari 2027",
  "simpan_ke_master": false,
  "update_realisasi": [
    { "kode": "K1", "realisasi": 3 }
  ],
  "ubah_kegiatan": [
    { "kode": "K6", "target": 100, "satuan": "dokumen", "uraian": "Uraian baru jika diubah" }
  ],
  "tambah_kegiatan": [
    { "indikator_kode": "IND-2", "uraian": "Uraian kegiatan baru", "target": 5, "satuan": "dokumen", "realisasi": 4 }
  ],
  "hapus_kegiatan": [],
  "tambah_indikator": [],
  "ubah_indikator": [],
  "hapus_indikator": [],
  "update_profil": {},
  "catatan_ai": "Ringkasan singkat perubahan atau hal yang perlu dikonfirmasi"
}`)
	b.WriteString("\n```\n")

	b.WriteString("\nCatatan skema:\n")
	b.WriteString("- `bulan` berupa angka 1-12 (opsional jika tetap di bulan aktif).\n")
	b.WriteString("- Gunakan `update_realisasi` untuk mengisi realisasi berdasarkan `kode` (`K1`, `K2`, ...).\n")
	b.WriteString("- Hapus array/field kosong dari output agar ringkas.\n")

	b.WriteString("\n=== INPUT CATATAN PENGGUNA ===\n")
	trimmedNote := strings.TrimSpace(userNote)
	if trimmedNote == "" {
		b.WriteString("[TEMPEL CATATAN REALISASI / PERUBAHAN KEGIATAN ANDA DI SINI]\n")
	} else {
		b.WriteString(trimmedNote)
		b.WriteString("\n")
	}
	return b.String()
}

// ExtractJSON mengambil objek JSON valid dari respons AI (mendukung markdown fence & teks sekitar).
func ExtractJSON(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", errors.New("respons AI kosong")
	}

	// Prioritas 1: blok ```json { ... } ```
	if m := jsonFenceRe.FindStringSubmatch(raw); len(m) > 1 {
		cand := strings.TrimSpace(m[1])
		if json.Valid([]byte(cand)) {
			return cand, nil
		}
	}

	// Prioritas 2: teks sudah berupa JSON objek langsung
	if strings.HasPrefix(raw, "{") && json.Valid([]byte(raw)) {
		return raw, nil
	}

	// Prioritas 3: pemindaian kurung kurawal seimbang
	start := strings.IndexByte(raw, '{')
	for start >= 0 {
		if end := findBalancedObjectEnd(raw, start); end > start {
			cand := strings.TrimSpace(raw[start : end+1])
			if json.Valid([]byte(cand)) {
				return cand, nil
			}
		}
		next := strings.IndexByte(raw[start+1:], '{')
		if next < 0 {
			break
		}
		start = start + 1 + next
	}

	return "", errors.New("tidak ditemukan blok JSON yang valid pada respons AI")
}

func findBalancedObjectEnd(s string, start int) int {
	depth := 0
	inStr := false
	escaped := false
	for i := start; i < len(s); i++ {
		ch := s[i]
		if inStr {
			if escaped {
				escaped = false
				continue
			}
			if ch == '\\' {
				escaped = true
				continue
			}
			if ch == '"' {
				inStr = false
			}
			continue
		}
		switch ch {
		case '"':
			inStr = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return i
			}
		}
	}
	return -1
}

// PreviewAIResponse mem-parsing JSON AI dan menghasilkan pratinjau diff tanpa mengubah storage.
func PreviewAIResponse(baseReport model.MonthlyReport, rawAIOutput string) (model.AIPreviewResult, error) {
	extracted, err := ExtractJSON(rawAIOutput)
	if err != nil {
		return model.AIPreviewResult{}, err
	}

	var payload model.AIPayload
	if err := json.Unmarshal([]byte(extracted), &payload); err != nil {
		return model.AIPreviewResult{}, fmt.Errorf("gagal membaca struktur JSON AI: %w", err)
	}

	res := model.AIPreviewResult{
		ExtractedJSON: extracted,
		Payload:       payload,
		BeforeSummary: calc.EvaluateReport(baseReport),
	}
	if payload.SimpanKeMaster != nil {
		res.SimpanKeMaster = *payload.SimpanKeMaster
	}

	rep := calc.CloneReport(baseReport)
	monthChanged := false
	updatedCodes := map[string]bool{}

	// 1. Periode & tanggal TTD
	if payload.Bulan != nil && *payload.Bulan >= 1 && *payload.Bulan <= 12 && *payload.Bulan != rep.Bulan {
		oldB := rep.Bulan
		rep.Bulan = *payload.Bulan
		monthChanged = true
		res.Changes = append(res.Changes, fmt.Sprintf("Bulan laporan: %s → %s", calc.MonthName(oldB), calc.MonthName(rep.Bulan)))
	}
	if payload.Tahun != nil && *payload.Tahun >= 2000 && *payload.Tahun <= 2100 && *payload.Tahun != rep.Tahun {
		oldY := rep.Tahun
		rep.Tahun = *payload.Tahun
		monthChanged = true
		res.Changes = append(res.Changes, fmt.Sprintf("Tahun laporan: %d → %d", oldY, rep.Tahun))
	}
	rep.ID = calc.MakeReportID(rep.Tahun, rep.Bulan)

	if payload.TanggalTTD != nil && strings.TrimSpace(*payload.TanggalTTD) != "" {
		newDate := strings.TrimSpace(*payload.TanggalTTD)
		if newDate != rep.TanggalTTD {
			res.Changes = append(res.Changes, fmt.Sprintf("Tanggal TTD: %q → %q", rep.TanggalTTD, newDate))
			rep.TanggalTTD = newDate
		}
	} else if monthChanged {
		newDate := calc.DefaultTanggalTTD(rep.Pegawai.Kota, rep.Tahun, rep.Bulan)
		res.Changes = append(res.Changes, fmt.Sprintf("Tanggal TTD otomatis disesuaikan: %q → %q", rep.TanggalTTD, newDate))
		rep.TanggalTTD = newDate
	}

	if payload.TanggalPK != nil && strings.TrimSpace(*payload.TanggalPK) != "" {
		newPK := strings.TrimSpace(*payload.TanggalPK)
		if newPK != rep.TanggalPK {
			res.Changes = append(res.Changes, fmt.Sprintf("Tanggal PK: %q → %q", rep.TanggalPK, newPK))
			rep.TanggalPK = newPK
		}
	}

	// 2. Update profil parsial
	if p := payload.UpdateProfil; p != nil {
		if p.Nama != nil && strings.TrimSpace(*p.Nama) != "" {
			res.Changes = append(res.Changes, fmt.Sprintf("Nama pegawai: %q → %q", rep.Pegawai.Nama, *p.Nama))
			rep.Pegawai.Nama = strings.TrimSpace(*p.Nama)
		}
		if p.NIP != nil && strings.TrimSpace(*p.NIP) != "" {
			res.Changes = append(res.Changes, fmt.Sprintf("NIP pegawai: %q → %q", rep.Pegawai.NIP, *p.NIP))
			rep.Pegawai.NIP = strings.TrimSpace(*p.NIP)
		}
		if p.PangkatGol != nil && strings.TrimSpace(*p.PangkatGol) != "" {
			res.Changes = append(res.Changes, fmt.Sprintf("Pangkat/Gol: %q → %q", rep.Pegawai.PangkatGol, *p.PangkatGol))
			rep.Pegawai.PangkatGol = strings.TrimSpace(*p.PangkatGol)
		}
		if p.Jabatan != nil && strings.TrimSpace(*p.Jabatan) != "" {
			res.Changes = append(res.Changes, fmt.Sprintf("Jabatan: %q → %q", rep.Pegawai.Jabatan, *p.Jabatan))
			rep.Pegawai.Jabatan = strings.TrimSpace(*p.Jabatan)
		}
		if p.UnitKerja != nil && strings.TrimSpace(*p.UnitKerja) != "" {
			res.Changes = append(res.Changes, fmt.Sprintf("Unit Kerja: %q → %q", rep.Pegawai.UnitKerja, *p.UnitKerja))
			rep.Pegawai.UnitKerja = strings.TrimSpace(*p.UnitKerja)
		}
		if p.UnitKerjaSingkat != nil && strings.TrimSpace(*p.UnitKerjaSingkat) != "" {
			res.Changes = append(res.Changes, fmt.Sprintf("Unit Kerja (REKAP): %q → %q", rep.Pegawai.UnitKerjaSingkat, *p.UnitKerjaSingkat))
			rep.Pegawai.UnitKerjaSingkat = strings.TrimSpace(*p.UnitKerjaSingkat)
		}
		if p.Kota != nil && strings.TrimSpace(*p.Kota) != "" {
			res.Changes = append(res.Changes, fmt.Sprintf("Kota: %q → %q", rep.Pegawai.Kota, *p.Kota))
			rep.Pegawai.Kota = strings.TrimSpace(*p.Kota)
		}
		if p.PejabatNama != nil && strings.TrimSpace(*p.PejabatNama) != "" {
			res.Changes = append(res.Changes, fmt.Sprintf("Pejabat Penilai: %q → %q", rep.PejabatPenilai.Nama, *p.PejabatNama))
			rep.PejabatPenilai.Nama = strings.TrimSpace(*p.PejabatNama)
		}
		if p.PejabatNIP != nil && strings.TrimSpace(*p.PejabatNIP) != "" {
			res.Changes = append(res.Changes, fmt.Sprintf("NIP Pejabat Penilai: %q → %q", rep.PejabatPenilai.NIP, *p.PejabatNIP))
			rep.PejabatPenilai.NIP = strings.TrimSpace(*p.PejabatNIP)
		}
		if p.AtasanNama != nil && strings.TrimSpace(*p.AtasanNama) != "" {
			res.Changes = append(res.Changes, fmt.Sprintf("Atasan Penilai: %q → %q", rep.AtasanPenilai.Nama, *p.AtasanNama))
			rep.AtasanPenilai.Nama = strings.TrimSpace(*p.AtasanNama)
		}
		if p.AtasanNIP != nil && strings.TrimSpace(*p.AtasanNIP) != "" {
			res.Changes = append(res.Changes, fmt.Sprintf("NIP Atasan Penilai: %q → %q", rep.AtasanPenilai.NIP, *p.AtasanNIP))
			rep.AtasanPenilai.NIP = strings.TrimSpace(*p.AtasanNIP)
		}
	}

	// 3. Tambah indikator
	for _, ti := range payload.TambahIndikator {
		if strings.TrimSpace(ti.Nama) == "" {
			continue
		}
		kode := strings.TrimSpace(ti.Kode)
		if kode == "" {
			kode = nextIndikatorCode(rep.Indikator)
		}
		mutu := 100.0
		if ti.PKTargetMutu != nil {
			mutu = *ti.PKTargetMutu
		}
		sasaran := strings.TrimSpace(ti.SasaranKegiatan)
		if sasaran == "" && len(rep.Indikator) > 0 {
			sasaran = rep.Indikator[0].SasaranKegiatan
		}
		satuan := strings.TrimSpace(ti.PKSatuan)
		if satuan == "" {
			satuan = "Dokumen"
		}
		rep.Indikator = append(rep.Indikator, model.Indikator{
			Kode:              kode,
			Nama:              strings.TrimSpace(ti.Nama),
			SasaranKegiatan:   sasaran,
			PKTargetMutu:      mutu,
			PKTargetKuantitas: ti.PKTargetKuantitas,
			PKSatuan:          satuan,
			PKBulanChecklist:  [12]bool{true, true, true, true, true, true, true, true, true, true, true, true},
			Kegiatan:          []model.Kegiatan{},
		})
		res.Changes = append(res.Changes, fmt.Sprintf("Tambah indikator %s: %s", kode, strings.TrimSpace(ti.Nama)))
	}

	// 4. Ubah indikator
	for _, ui := range payload.UbahIndikator {
		idx := findIndikatorIndex(rep.Indikator, ui.Kode)
		if idx < 0 {
			res.Warnings = append(res.Warnings, fmt.Sprintf("Indikator %q tidak ditemukan untuk diubah.", ui.Kode))
			continue
		}
		if ui.Nama != nil && strings.TrimSpace(*ui.Nama) != "" {
			res.Changes = append(res.Changes, fmt.Sprintf("Ubah nama %s → %s", rep.Indikator[idx].Kode, strings.TrimSpace(*ui.Nama)))
			rep.Indikator[idx].Nama = strings.TrimSpace(*ui.Nama)
		}
		if ui.SasaranKegiatan != nil && strings.TrimSpace(*ui.SasaranKegiatan) != "" {
			rep.Indikator[idx].SasaranKegiatan = strings.TrimSpace(*ui.SasaranKegiatan)
			res.Changes = append(res.Changes, fmt.Sprintf("Ubah sasaran kegiatan %s", rep.Indikator[idx].Kode))
		}
		if ui.PKTargetMutu != nil {
			rep.Indikator[idx].PKTargetMutu = *ui.PKTargetMutu
		}
		if ui.PKTargetKuantitas != nil {
			rep.Indikator[idx].PKTargetKuantitas = *ui.PKTargetKuantitas
		}
		if ui.PKSatuan != nil && strings.TrimSpace(*ui.PKSatuan) != "" {
			rep.Indikator[idx].PKSatuan = strings.TrimSpace(*ui.PKSatuan)
		}
	}

	// 5. Hapus indikator
	for _, kode := range payload.HapusIndikator {
		idx := findIndikatorIndex(rep.Indikator, kode)
		if idx < 0 {
			res.Warnings = append(res.Warnings, fmt.Sprintf("Indikator %q tidak ditemukan untuk dihapus.", kode))
			continue
		}
		removed := rep.Indikator[idx]
		rep.Indikator = append(rep.Indikator[:idx], rep.Indikator[idx+1:]...)
		res.Changes = append(res.Changes, fmt.Sprintf("Hapus indikator %s: %s", removed.Kode, removed.Nama))
	}

	// 6. Hapus kegiatan
	for _, kode := range payload.HapusKegiatan {
		ii, ik := findKegiatanIndex(rep.Indikator, kode, "")
		if ii < 0 {
			res.Warnings = append(res.Warnings, fmt.Sprintf("Kegiatan %q tidak ditemukan untuk dihapus.", kode))
			continue
		}
		removed := rep.Indikator[ii].Kegiatan[ik]
		rep.Indikator[ii].Kegiatan = append(rep.Indikator[ii].Kegiatan[:ik], rep.Indikator[ii].Kegiatan[ik+1:]...)
		res.Changes = append(res.Changes, fmt.Sprintf("Hapus kegiatan %s (%s)", removed.Kode, shortText(removed.Uraian, 50)))
	}

	// 7. Ubah kegiatan
	for _, uk := range payload.UbahKegiatan {
		ii, ik := findKegiatanIndex(rep.Indikator, uk.Kode, "")
		if ii < 0 {
			res.Warnings = append(res.Warnings, fmt.Sprintf("Kegiatan %q tidak ditemukan untuk diubah.", uk.Kode))
			continue
		}
		k := &rep.Indikator[ii].Kegiatan[ik]
		parts := []string{}
		if uk.Uraian != nil && strings.TrimSpace(*uk.Uraian) != "" && strings.TrimSpace(*uk.Uraian) != k.Uraian {
			k.Uraian = strings.TrimSpace(*uk.Uraian)
			parts = append(parts, "uraian")
		}
		if uk.Target != nil && *uk.Target != k.Target {
			parts = append(parts, fmt.Sprintf("target %g→%g", k.Target, *uk.Target))
			k.Target = *uk.Target
		}
		if uk.Satuan != nil && strings.TrimSpace(*uk.Satuan) != "" && strings.TrimSpace(*uk.Satuan) != k.Satuan {
			parts = append(parts, fmt.Sprintf("satuan %s→%s", k.Satuan, strings.TrimSpace(*uk.Satuan)))
			k.Satuan = strings.TrimSpace(*uk.Satuan)
		}
		if uk.AKTarget != nil {
			parts = append(parts, fmt.Sprintf("AK target %g→%g", k.AKTarget, *uk.AKTarget))
			k.AKTarget = *uk.AKTarget
		}
		if uk.Mutu != nil {
			parts = append(parts, fmt.Sprintf("mutu target %g→%g", k.MutuTarget, *uk.Mutu))
			k.MutuTarget = *uk.Mutu
		}
		if len(parts) > 0 {
			res.Changes = append(res.Changes, fmt.Sprintf("Ubah %s: %s", k.Kode, strings.Join(parts, ", ")))
		}
	}

	// 8. Tambah kegiatan
	for _, tk := range payload.TambahKegiatan {
		if strings.TrimSpace(tk.Uraian) == "" {
			continue
		}
		ii := findIndikatorIndex(rep.Indikator, tk.IndikatorKode)
		if ii < 0 {
			if len(rep.Indikator) == 0 {
				res.Warnings = append(res.Warnings, fmt.Sprintf("Gagal menambah kegiatan %q: belum ada indikator.", shortText(tk.Uraian, 40)))
				continue
			}
			ii = 0
			res.Warnings = append(res.Warnings, fmt.Sprintf("Indikator %q tidak cocok; kegiatan %q dimasukkan ke %s.", tk.IndikatorKode, shortText(tk.Uraian, 35), rep.Indikator[ii].Kode))
		}
		kode := strings.TrimSpace(tk.Kode)
		if kode == "" {
			kode = nextKegiatanCode(rep.Indikator)
		}
		mutu := 100.0
		if tk.MutuTarget != nil {
			mutu = *tk.MutuTarget
		}
		satuan := strings.TrimSpace(tk.Satuan)
		if satuan == "" {
			satuan = "dokumen"
		}
		rep.Indikator[ii].Kegiatan = append(rep.Indikator[ii].Kegiatan, model.Kegiatan{
			Kode:        kode,
			Uraian:      strings.TrimSpace(tk.Uraian),
			AKTarget:    tk.AKTarget,
			Target:      tk.Target,
			Satuan:      satuan,
			MutuTarget:  mutu,
			AKRealisasi: tk.AKRealisasi,
			Realisasi:   tk.Realisasi,
		})
		updatedCodes[strings.ToUpper(kode)] = true
		res.Changes = append(res.Changes, fmt.Sprintf("Tambah %s pada %s: %s (target %g %s, realisasi %g)", kode, rep.Indikator[ii].Kode, shortText(tk.Uraian, 50), tk.Target, satuan, tk.Realisasi))
	}

	// 9. Update realisasi
	for _, ur := range payload.UpdateRealisasi {
		ii, ik := findKegiatanIndex(rep.Indikator, ur.Kode, ur.Uraian)
		if ii < 0 {
			res.Warnings = append(res.Warnings, fmt.Sprintf("Kegiatan %q (%s) tidak ditemukan untuk update realisasi.", ur.Kode, ur.Uraian))
			continue
		}
		k := &rep.Indikator[ii].Kegiatan[ik]
		updatedCodes[strings.ToUpper(k.Kode)] = true
		if ur.Realisasi != nil {
			oldVal := k.Realisasi
			k.Realisasi = *ur.Realisasi
			res.Changes = append(res.Changes, fmt.Sprintf("%s (%s): %g → %g %s", k.Kode, shortText(k.Uraian, 42), oldVal, k.Realisasi, k.Satuan))
		}
		if ur.AKRealisasi != nil {
			k.AKRealisasi = *ur.AKRealisasi
		}
		if ur.Target != nil && *ur.Target != k.Target {
			res.Changes = append(res.Changes, fmt.Sprintf("Target %s: %g → %g %s", k.Kode, k.Target, *ur.Target, k.Satuan))
			k.Target = *ur.Target
		}
		if ur.Satuan != nil && strings.TrimSpace(*ur.Satuan) != "" {
			k.Satuan = strings.TrimSpace(*ur.Satuan)
		}
	}

	// Validasi & peringatan
	for _, ind := range rep.Indikator {
		if len(ind.Kegiatan) == 0 {
			res.Warnings = append(res.Warnings, fmt.Sprintf("Indikator %s tidak memiliki kegiatan (subtotal = 0).", ind.Kode))
		}
		for _, k := range ind.Kegiatan {
			if k.Target <= 0 {
				res.Warnings = append(res.Warnings, fmt.Sprintf("Target %s bernilai 0/negatif; rumus Excel otomatis memakai IFERROR → 0.", k.Kode))
			}
			if monthChanged && !updatedCodes[strings.ToUpper(k.Kode)] {
				res.Warnings = append(res.Warnings, fmt.Sprintf("%s belum disebutkan saat pindah bulan (masih memakai nilai lama: %g).", k.Kode, k.Realisasi))
			}
		}
	}

	if len(res.Changes) == 0 {
		res.Warnings = append(res.Warnings, "Tidak ada perubahan yang terdeteksi dari JSON AI.")
	}

	res.ResultReport = rep
	res.AfterSummary = calc.EvaluateReport(rep)
	return res, nil
}

func findIndikatorIndex(list []model.Indikator, kode string) int {
	norm := strings.ToUpper(strings.TrimSpace(kode))
	for i, ind := range list {
		if strings.ToUpper(ind.Kode) == norm || strings.ToUpper(ind.Nama) == norm {
			return i
		}
	}
	if n, err := strconv.Atoi(norm); err == nil && n >= 1 && n <= len(list) {
		return n - 1
	}
	return -1
}

func findKegiatanIndex(list []model.Indikator, kode, uraian string) (int, int) {
	normKode := strings.ToUpper(strings.TrimSpace(kode))
	normUraian := strings.ToLower(strings.TrimSpace(uraian))

	if normKode != "" {
		for i, ind := range list {
			for j, k := range ind.Kegiatan {
				if strings.ToUpper(k.Kode) == normKode {
					return i, j
				}
			}
		}
		// Fallback jika AI hanya mengirim angka urut "1".."6"
		if n, err := strconv.Atoi(normKode); err == nil && n >= 1 {
			counter := 0
			for i, ind := range list {
				for j := range ind.Kegiatan {
					counter++
					if counter == n {
						return i, j
					}
				}
			}
		}
	}

	if normUraian != "" {
		for i, ind := range list {
			for j, k := range ind.Kegiatan {
				ku := strings.ToLower(k.Uraian)
				if ku == normUraian || strings.Contains(ku, normUraian) {
					return i, j
				}
			}
		}
	}
	return -1, -1
}

func nextIndikatorCode(list []model.Indikator) string {
	maxN := 0
	for _, ind := range list {
		if strings.HasPrefix(strings.ToUpper(ind.Kode), "IND-") {
			if n, err := strconv.Atoi(strings.TrimPrefix(strings.ToUpper(ind.Kode), "IND-")); err == nil && n > maxN {
				maxN = n
			}
		}
	}
	return fmt.Sprintf("IND-%d", maxN+1)
}

func nextKegiatanCode(list []model.Indikator) string {
	maxN := 0
	for _, ind := range list {
		for _, k := range ind.Kegiatan {
			u := strings.ToUpper(k.Kode)
			if strings.HasPrefix(u, "K") {
				if n, err := strconv.Atoi(strings.TrimPrefix(u, "K")); err == nil && n > maxN {
					maxN = n
				}
			}
		}
	}
	return fmt.Sprintf("K%d", maxN+1)
}

func shortText(s string, maxLen int) string {
	s = strings.TrimSpace(s)
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen] + "..."
}

// CallDirectAI mengirim Prompt Master langsung ke provider API opsional (Gemini / OpenAI-compatible / Ollama).
func CallDirectAI(ctx context.Context, cfg model.PromptConfig, promptText string) (string, error) {
	provider := strings.ToLower(strings.TrimSpace(cfg.APIProvider))
	if provider == "" {
		return "", errors.New("provider AI API belum diatur; silakan salin Prompt Master ke ChatGPT/Gemini/Claude lalu tempel hasilnya")
	}

	client := &http.Client{Timeout: 90 * time.Second}

	switch provider {
	case "gemini":
		if strings.TrimSpace(cfg.APIKey) == "" {
			return "", errors.New("API Key Gemini belum diisi di Pengaturan")
		}
		modelName := strings.TrimSpace(cfg.APIModel)
		if modelName == "" {
			modelName = "gemini-2.5-flash"
		}
		endpoint := strings.TrimSpace(cfg.APIEndpoint)
		if endpoint == "" {
			endpoint = fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", modelName, cfg.APIKey)
		}
		body := map[string]any{
			"contents": []map[string]any{
				{"parts": []map[string]string{{"text": promptText}}},
			},
			"generationConfig": map[string]any{"temperature": 0.1},
		}
		respBytes, err := postJSON(ctx, client, endpoint, nil, body)
		if err != nil {
			return "", err
		}
		var parsed struct {
			Candidates []struct {
				Content struct {
					Parts []struct {
						Text string `json:"text"`
					} `json:"parts"`
				} `json:"content"`
			} `json:"candidates"`
		}
		if err := json.Unmarshal(respBytes, &parsed); err != nil {
			return "", err
		}
		if len(parsed.Candidates) == 0 || len(parsed.Candidates[0].Content.Parts) == 0 {
			return "", errors.New("respons Gemini kosong")
		}
		return parsed.Candidates[0].Content.Parts[0].Text, nil

	case "openai":
		if strings.TrimSpace(cfg.APIKey) == "" {
			return "", errors.New("API Key OpenAI-compatible belum diisi di Pengaturan")
		}
		modelName := strings.TrimSpace(cfg.APIModel)
		if modelName == "" {
			modelName = "gpt-4o-mini"
		}
		endpoint := strings.TrimSpace(cfg.APIEndpoint)
		if endpoint == "" {
			endpoint = "https://api.openai.com/v1/chat/completions"
		}
		headers := map[string]string{"Authorization": "Bearer " + strings.TrimSpace(cfg.APIKey)}
		body := map[string]any{
			"model":       modelName,
			"temperature": 0.1,
			"messages": []map[string]string{
				{"role": "user", "content": promptText},
			},
		}
		respBytes, err := postJSON(ctx, client, endpoint, headers, body)
		if err != nil {
			return "", err
		}
		var parsed struct {
			Choices []struct {
				Message struct {
					Content string `json:"content"`
				} `json:"message"`
			} `json:"choices"`
		}
		if err := json.Unmarshal(respBytes, &parsed); err != nil {
			return "", err
		}
		if len(parsed.Choices) == 0 {
			return "", errors.New("respons API OpenAI kosong")
		}
		return parsed.Choices[0].Message.Content, nil

	case "ollama":
		modelName := strings.TrimSpace(cfg.APIModel)
		if modelName == "" {
			modelName = "llama3.1"
		}
		endpoint := strings.TrimSpace(cfg.APIEndpoint)
		if endpoint == "" {
			endpoint = "http://localhost:11434/api/generate"
		}
		body := map[string]any{
			"model":  modelName,
			"prompt": promptText,
			"stream": false,
		}
		respBytes, err := postJSON(ctx, client, endpoint, nil, body)
		if err != nil {
			return "", err
		}
		var parsed struct {
			Response string `json:"response"`
		}
		if err := json.Unmarshal(respBytes, &parsed); err != nil {
			return "", err
		}
		if strings.TrimSpace(parsed.Response) == "" {
			return "", errors.New("respons Ollama kosong")
		}
		return parsed.Response, nil

	default:
		return "", fmt.Errorf("provider AI tidak dikenal: %s", cfg.APIProvider)
	}
}

func postJSON(ctx context.Context, client *http.Client, endpoint string, headers map[string]string, payload any) ([]byte, error) {
	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d dari provider AI: %s", resp.StatusCode, shortText(string(body), 300))
	}
	return body, nil
}
