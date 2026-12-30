package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"pkp-generator/internal/calc"
	"pkp-generator/internal/model"
	"pkp-generator/internal/standards"
)

const DefaultSystemRules = `Anda adalah asisten administrasi kepegawaian Mahkamah Agung RI yang ahli mengolah laporan Penilaian Kinerja Pegawai (PKP) bulanan untuk Pengadilan Negeri Pagar Alam Kelas II.

TUGAS ANDA:
1. Baca catatan pengguna secara teliti (realisasi bulanan, perubahan target/uraian kegiatan tugas jabatan, tambah/hapus kegiatan atau indikator, ganti bulan/tahun/tanggal tanda tangan, atau ubah profil pegawai/pejabat penilai).
2. Petakan setiap angka ke kode kegiatan (K1, K2, dst.) atau kode indikator (IND-1, IND-2, dst.) yang sesuai.
3. JANGAN mengarang angka realisasi yang tidak disebutkan oleh pengguna. Kegiatan yang tidak disebutkan tidak perlu dimasukkan ke update_realisasi (atau catat pada catatan_ai agar pengguna tahu).
4. Jika pengguna meminta menambah/mengubah/menghapus kegiatan tugas jabatan atau indikator, isi bagian tambah_kegiatan / ubah_kegiatan / hapus_kegiatan / tambah_indikator / ubah_indikator / hapus_indikator.
5. Gunakan kaidah penulisan KBBI (EYD V) & BKN/ANRI: ejaan baku (izin, penelaahan, di atas, analisis), nama orang Title Case dengan gelar bertitik (contoh: Herdiansah, S.H.), NIP 18 digit tanpa spasi/titik, dan pangkat format "Pengatur, II/c".
6. Set "simpan_ke_master": true hanya jika pengguna ingin perubahan kegiatan/target/indikator berlaku permanen untuk bulan-bulan berikutnya.
7. Keluarkan HANYA satu blok JSON valid di dalam pagar kode ` + "```json ... ```" + ` tanpa teks tambahan di luar JSON.`

// Store mengelola penyimpanan data lokal portabel dalam file JSON.
type Store struct {
	mu       sync.RWMutex
	path     string
	outputDi string
	data     model.AppData
}

// ResolveBaseDir menentukan folder penyimpanan portabel di sebelah executable (fallback ke UserConfigDir).
func ResolveBaseDir() string {
	exePath, err := os.Executable()
	if err == nil {
		dir := filepath.Dir(exePath)
		if testDirWritable(dir) {
			return dir
		}
	}
	if cfgDir, err := os.UserConfigDir(); err == nil {
		dir := filepath.Join(cfgDir, "PKPGenerator")
		_ = os.MkdirAll(dir, 0o755)
		return dir
	}
	return "."
}

func testDirWritable(dir string) bool {
	tmp := filepath.Join(dir, ".pkp_write_test")
	if err := os.WriteFile(tmp, []byte("ok"), 0o600); err != nil {
		return false
	}
	_ = os.Remove(tmp)
	return true
}

// DefaultPrintConfig mengembalikan pengaturan kertas & tema Excel default (Folio F4, Landscape, 1 Halaman Penuh, Standar KBBI/BKN, Modern Navy).
func DefaultPrintConfig() model.PrintConfig {
	return model.PrintConfig{
		PaperSize:       "folio",
		Orientation:     "landscape",
		FitMode:         "fit_one_page",
		WritingStandard: "kbbi_bkn",
		ExcelTheme:      "modern_navy",
	}
}

// DefaultUpdateConfig mengembalikan pengaturan cek update GitHub default.
func DefaultUpdateConfig() model.UpdateConfig {
	return model.UpdateConfig{
		RepoOwner:          "elzerl",
		RepoName:           "pkp-generator-windows",
		Branch:             "main",
		AutoCheckOnStartup: true,
	}
}

// NormalizePrintConfig menormalkan field PrintConfig agar selalu valid.
func NormalizePrintConfig(cfg model.PrintConfig) model.PrintConfig {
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
	case "fit_width":
		cfg.FitMode = "fit_width"
	default:
		cfg.FitMode = "fit_one_page"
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

// NormalizeUpdateConfig memastikan konfigurasi repository update valid tanpa menimpa pilihan AutoCheck user.
func NormalizeUpdateConfig(cfg model.UpdateConfig) model.UpdateConfig {
	if strings.TrimSpace(cfg.RepoOwner) == "" {
		def := DefaultUpdateConfig()
		def.LastCheckedAt = cfg.LastCheckedAt
		def.LastSyncedAt = cfg.LastSyncedAt
		return def
	}
	cfg.RepoOwner = strings.TrimSpace(cfg.RepoOwner)
	if strings.TrimSpace(cfg.RepoName) == "" {
		cfg.RepoName = "pkp-generator-windows"
	} else {
		cfg.RepoName = strings.TrimSpace(cfg.RepoName)
	}
	if strings.TrimSpace(cfg.Branch) == "" {
		cfg.Branch = "main"
	} else {
		cfg.Branch = strings.TrimSpace(cfg.Branch)
	}
	return cfg
}

// DefaultAppData mengembalikan data awal yang sudah disesuaikan dengan file PKP Desember 2026 Albait (standar KBBI/EYD V & BKN).
func DefaultAppData() model.AppData {
	profile := model.PegawaiProfile{
		Nama:             "Albait Asfahani Ismail",
		NIP:              "199105112025061005",
		PangkatGol:       "Pengatur, II/c",
		Jabatan:          "Dokumentalis Hukum",
		UnitKerja:        "Pengadilan Negeri Pagar Alam Kelas II",
		UnitKerjaSingkat: "Pengadilan Negeri Pagar Alam",
		Kota:             "Pagar Alam",
	}
	pejabat := model.PejabatInfo{
		Nama: "Herdiansah, S.H.",
		NIP:  "198405252012121010",
	}
	atasan := model.PejabatInfo{
		Nama: "Sukadi, S.H., M.H.",
		NIP:  "198005252007041001",
	}
	sk := model.SKHeader{
		Baris1:  "LAMPIRAN KEPUTUSAN SEKRETARIS",
		Baris2:  "MAHKAMAH AGUNG REPUBLIK INDONESIA",
		Nomor:   "578/SEK/SK/VIII/2020",
		Tanggal: "19 Agustus 2020",
	}

	sasaran := "Terciptanya Proses Peradilan yang Transparan dan Akuntabel serta Pelaksanaan Kegiatan Administrasi pada Bagian Kepaniteraan Pidana"
	checklistDefault := [12]bool{true, true, true, true, true, true, true, true, true, true, true, true}

	master := []model.Indikator{
		{
			Kode:              "IND-1",
			Nama:              "Pelaksanaan Pemeriksaan dan Penelaahan Kelengkapan Berkas Permohonan Izin Penyitaan, Penggeledahan, dan Perpanjangan Penahanan",
			SasaranKegiatan:   sasaran,
			PKTargetMutu:      100,
			PKTargetKuantitas: 268,
			PKSatuan:          "Surat",
			PKBulanChecklist:  checklistDefault,
			PKPaguAnggaran:    "",
			Kegiatan: []model.Kegiatan{
				{
					Kode:       "K1",
					Uraian:     "Mempelajari penerimaan permohonan izin persetujuan penggeledahan di PTSP dan membuat penetapan persetujuan penggeledahan",
					AKTarget:   0,
					Target:     5,
					Satuan:     "surat",
					MutuTarget: 100,
				},
				{
					Kode:       "K2",
					Uraian:     "Mempelajari penerimaan permohonan izin persetujuan penyitaan di PTSP dan membuat penetapan persetujuan penyitaan",
					AKTarget:   0,
					Target:     10,
					Satuan:     "surat",
					MutuTarget: 100,
				},
				{
					Kode:       "K3",
					Uraian:     "Mempelajari penerimaan permohonan izin persetujuan perpanjangan penahanan di PTSP dan membuat penetapan persetujuan perpanjangan penahanan",
					AKTarget:   0,
					Target:     12,
					Satuan:     "surat",
					MutuTarget: 100,
				},
			},
		},
		{
			Kode:              "IND-2",
			Nama:              "Pelaksanaan Pemeriksaan dan Penelaahan Kelengkapan Berkas Perkara Pidana",
			SasaranKegiatan:   sasaran,
			PKTargetMutu:      100,
			PKTargetKuantitas: 172,
			PKSatuan:          "Dokumen",
			PKBulanChecklist:  checklistDefault,
			PKPaguAnggaran:    "",
			Kegiatan: []model.Kegiatan{
				{
					Kode:       "K4",
					Uraian:     "Mempelajari pendaftaran berkas perkara pidana (biasa) dari Penuntut Umum ke aplikasi SIPP dan menulisnya pada buku register",
					AKTarget:   0,
					Target:     10,
					Satuan:     "dokumen",
					MutuTarget: 100,
				},
				{
					Kode:       "K5",
					Uraian:     "Mempelajari pendaftaran berkas perkara pidana anak dari Penuntut Umum ke aplikasi SIPP dan menulisnya pada buku register",
					AKTarget:   0,
					Target:     1,
					Satuan:     "dokumen",
					MutuTarget: 100,
				},
				{
					Kode:       "K6",
					Uraian:     "Menerima dan mendaftarkan berkas perkara lalu lintas ke aplikasi SIPP",
					AKTarget:   0,
					Target:     120,
					Satuan:     "dokumen",
					MutuTarget: 100,
				},
			},
		},
	}

	decInd := calc.CloneIndikatorSlice(master)
	// Realisasi Desember 2026 sesuai file referensi
	decInd[0].Kegiatan[0].Realisasi = 0
	decInd[0].Kegiatan[1].Realisasi = 16
	decInd[0].Kegiatan[2].Realisasi = 12
	decInd[1].Kegiatan[0].Realisasi = 13
	decInd[1].Kegiatan[1].Realisasi = 1
	decInd[1].Kegiatan[2].Realisasi = 114

	decReport := model.MonthlyReport{
		ID:             "2026-12",
		Bulan:          12,
		Tahun:          2026,
		TanggalTTD:     "Pagar Alam, 30 Desember 2026",
		TanggalPK:      "Pagar Alam, 2 Januari 2026",
		Pegawai:        profile,
		PejabatPenilai: pejabat,
		AtasanPenilai:  atasan,
		SKHeader:       sk,
		Indikator:      decInd,
		RekapExtra:     []model.RekapExtraPegawai{},
		UpdatedAt:      time.Now().Format(time.RFC3339),
	}

	return model.AppData{
		Version:         2,
		Profile:         profile,
		PejabatPenilai:  pejabat,
		AtasanPenilai:   atasan,
		SKHeader:        sk,
		MasterIndikator: master,
		PromptConfig: model.PromptConfig{
			CustomSystemRules: DefaultSystemRules,
			APIProvider:       "",
			APIEndpoint:       "",
			APIKey:            "",
			APIModel:          "gemini-2.5-flash",
		},
		PrintConfig:    DefaultPrintConfig(),
		UpdateConfig:   DefaultUpdateConfig(),
		Reports:        []model.MonthlyReport{decReport},
		ActiveReportID: "2026-12",
	}
}

// Open membuka atau membuat file pkp_data.json pada baseDir.
func Open(baseDir string) (*Store, error) {
	if baseDir == "" {
		baseDir = ResolveBaseDir()
	}
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return nil, err
	}
	s := &Store{
		path:     filepath.Join(baseDir, "pkp_data.json"),
		outputDi: filepath.Join(baseDir, "Output_Laporan"),
	}
	if b, err := os.ReadFile(s.path); err == nil {
		var d model.AppData
		if err := json.Unmarshal(b, &d); err == nil && len(d.MasterIndikator) > 0 {
			if strings.TrimSpace(d.PromptConfig.CustomSystemRules) == "" {
				d.PromptConfig.CustomSystemRules = DefaultSystemRules
			}
			d.PrintConfig = NormalizePrintConfig(d.PrintConfig)
			d.UpdateConfig = NormalizeUpdateConfig(d.UpdateConfig)
			if d.Version < 2 {
				d.Version = 2
			}
			s.data = d
			return s, nil
		}
	}
	s.data = DefaultAppData()
	if err := s.saveLocked(); err != nil {
		return nil, err
	}
	return s, nil
}

// DataPath mengembalikan path file database JSON.
func (s *Store) DataPath() string { return s.path }

// OutputDir mengembalikan folder tujuan penyimpanan Excel lokal.
func (s *Store) OutputDir() string { return s.outputDi }

func (s *Store) saveLocked() error {
	b, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func (s *Store) sortReportsLocked() {
	sort.Slice(s.data.Reports, func(i, j int) bool {
		if s.data.Reports[i].Tahun != s.data.Reports[j].Tahun {
			return s.data.Reports[i].Tahun > s.data.Reports[j].Tahun
		}
		return s.data.Reports[i].Bulan > s.data.Reports[j].Bulan
	})
}

// Snapshot mengembalikan salinan aman AppData.
func (s *Store) Snapshot() model.AppData {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b, _ := json.Marshal(s.data)
	var out model.AppData
	_ = json.Unmarshal(b, &out)
	return out
}

// GetReport mencari laporan berdasarkan ID.
func (s *Store) GetReport(id string) (model.MonthlyReport, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, r := range s.data.Reports {
		if r.ID == id {
			return calc.CloneReport(r), true
		}
	}
	return model.MonthlyReport{}, false
}

// UpdateProfile memperbarui profil pegawai, pejabat penilai, atasan, dan SK header.
func (s *Store) UpdateProfile(profile model.PegawaiProfile, pejabat model.PejabatInfo, atasan model.PejabatInfo, sk model.SKHeader, syncActive bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.Profile = profile
	s.data.PejabatPenilai = pejabat
	s.data.AtasanPenilai = atasan
	s.data.SKHeader = sk
	if syncActive {
		for i := range s.data.Reports {
			if s.data.Reports[i].ID == s.data.ActiveReportID {
				s.data.Reports[i].Pegawai = profile
				s.data.Reports[i].PejabatPenilai = pejabat
				s.data.Reports[i].AtasanPenilai = atasan
				s.data.Reports[i].SKHeader = sk
				s.data.Reports[i].UpdatedAt = time.Now().Format(time.RFC3339)
			}
		}
	}
	return s.saveLocked()
}

// UpdateMaster memperbarui daftar Master Indikator & Kegiatan.
func (s *Store) UpdateMaster(indikator []model.Indikator, applyToActive bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.MasterIndikator = calc.CloneIndikatorSlice(indikator)
	if applyToActive {
		for i := range s.data.Reports {
			if s.data.Reports[i].ID == s.data.ActiveReportID {
				// Pertahankan realisasi yang sudah diisi jika kodenya cocok
				oldReal := map[string]struct{ r, ak float64 }{}
				for _, ind := range s.data.Reports[i].Indikator {
					for _, k := range ind.Kegiatan {
						oldReal[strings.ToUpper(k.Kode)] = struct{ r, ak float64 }{k.Realisasi, k.AKRealisasi}
					}
				}
				merged := calc.CloneIndikatorSlice(indikator)
				for ii := range merged {
					for ik := range merged[ii].Kegiatan {
						key := strings.ToUpper(merged[ii].Kegiatan[ik].Kode)
						if prev, ok := oldReal[key]; ok {
							merged[ii].Kegiatan[ik].Realisasi = prev.r
							merged[ii].Kegiatan[ik].AKRealisasi = prev.ak
						}
					}
				}
				s.data.Reports[i].Indikator = merged
				s.data.Reports[i].UpdatedAt = time.Now().Format(time.RFC3339)
			}
		}
	}
	return s.saveLocked()
}

// UpdatePromptConfig menyimpan konfigurasi prompt master & API AI opsional.
func (s *Store) UpdatePromptConfig(cfg model.PromptConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if strings.TrimSpace(cfg.CustomSystemRules) == "" {
		cfg.CustomSystemRules = DefaultSystemRules
	}
	s.data.PromptConfig = cfg
	return s.saveLocked()
}

// CreateReport membuat laporan bulanan baru dari Master atau duplikasi dari laporan lain.
func (s *Store) CreateReport(tahun, bulan int, cloneFromID string, copyRealisasi bool) (model.MonthlyReport, error) {
	if bulan < 1 || bulan > 12 {
		return model.MonthlyReport{}, errors.New("bulan harus di antara 1 sampai 12")
	}
	if tahun < 2000 || tahun > 2100 {
		return model.MonthlyReport{}, errors.New("tahun tidak valid")
	}
	id := calc.MakeReportID(tahun, bulan)

	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range s.data.Reports {
		if r.ID == id {
			return model.MonthlyReport{}, fmt.Errorf("laporan %s %d (%s) sudah ada", calc.MonthName(bulan), tahun, id)
		}
	}

	var ind []model.Indikator
	profile := s.data.Profile
	pejabat := s.data.PejabatPenilai
	atasan := s.data.AtasanPenilai
	sk := s.data.SKHeader
	tanggalPK := calc.DefaultTanggalPK(profile.Kota, tahun)

	var foundSource *model.MonthlyReport
	if cloneFromID != "" {
		for i := range s.data.Reports {
			if s.data.Reports[i].ID == cloneFromID {
				foundSource = &s.data.Reports[i]
				break
			}
		}
	}

	if foundSource != nil {
		ind = calc.CloneIndikatorSlice(foundSource.Indikator)
		if !copyRealisasi {
			for i := range ind {
				for j := range ind[i].Kegiatan {
					ind[i].Kegiatan[j].Realisasi = 0
					ind[i].Kegiatan[j].AKRealisasi = 0
				}
			}
		}
		profile = foundSource.Pegawai
		pejabat = foundSource.PejabatPenilai
		atasan = foundSource.AtasanPenilai
		sk = foundSource.SKHeader
		if foundSource.TanggalPK != "" {
			tanggalPK = foundSource.TanggalPK
		}
	} else {
		ind = calc.CloneIndikatorSlice(s.data.MasterIndikator)
		for i := range ind {
			for j := range ind[i].Kegiatan {
				ind[i].Kegiatan[j].Realisasi = 0
				ind[i].Kegiatan[j].AKRealisasi = 0
			}
		}
	}

	rep := model.MonthlyReport{
		ID:             id,
		Bulan:          bulan,
		Tahun:          tahun,
		TanggalTTD:     calc.DefaultTanggalTTD(profile.Kota, tahun, bulan),
		TanggalPK:      tanggalPK,
		Pegawai:        profile,
		PejabatPenilai: pejabat,
		AtasanPenilai:  atasan,
		SKHeader:       sk,
		Indikator:      ind,
		RekapExtra:     []model.RekapExtraPegawai{},
		UpdatedAt:      time.Now().Format(time.RFC3339),
	}

	s.data.Reports = append(s.data.Reports, rep)
	s.sortReportsLocked()
	s.data.ActiveReportID = rep.ID
	if err := s.saveLocked(); err != nil {
		return model.MonthlyReport{}, err
	}
	return calc.CloneReport(rep), nil
}

// SaveReport menyimpan perubahan pada laporan bulanan (dan opsional memperbarui master).
func (s *Store) SaveReport(rep model.MonthlyReport, alsoUpdateMaster bool) (model.MonthlyReport, error) {
	if rep.Bulan < 1 || rep.Bulan > 12 {
		return model.MonthlyReport{}, errors.New("bulan harus di antara 1 sampai 12")
	}
	if rep.Tahun < 2000 || rep.Tahun > 2100 {
		return model.MonthlyReport{}, errors.New("tahun tidak valid")
	}
	oldID := rep.ID
	newID := calc.MakeReportID(rep.Tahun, rep.Bulan)
	rep.ID = newID
	rep.UpdatedAt = time.Now().Format(time.RFC3339)

	s.mu.Lock()
	defer s.mu.Unlock()

	foundIdx := -1
	for i := range s.data.Reports {
		if s.data.Reports[i].ID == oldID {
			foundIdx = i
		} else if s.data.Reports[i].ID == newID && oldID != newID {
			return model.MonthlyReport{}, fmt.Errorf("laporan periode %s %d sudah ada", calc.MonthName(rep.Bulan), rep.Tahun)
		}
	}

	if foundIdx >= 0 {
		s.data.Reports[foundIdx] = calc.CloneReport(rep)
	} else {
		s.data.Reports = append(s.data.Reports, calc.CloneReport(rep))
	}
	s.sortReportsLocked()
	s.data.ActiveReportID = rep.ID

	if alsoUpdateMaster {
		masterCopy := calc.CloneIndikatorSlice(rep.Indikator)
		for i := range masterCopy {
			for j := range masterCopy[i].Kegiatan {
				masterCopy[i].Kegiatan[j].Realisasi = 0
				masterCopy[i].Kegiatan[j].AKRealisasi = 0
			}
		}
		s.data.MasterIndikator = masterCopy
		s.data.Profile = rep.Pegawai
		s.data.PejabatPenilai = rep.PejabatPenilai
		s.data.AtasanPenilai = rep.AtasanPenilai
		s.data.SKHeader = rep.SKHeader
	}

	if err := s.saveLocked(); err != nil {
		return model.MonthlyReport{}, err
	}
	return calc.CloneReport(rep), nil
}

// DeleteReport menghapus laporan berdasarkan ID.
func (s *Store) DeleteReport(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.data.Reports) <= 1 {
		return errors.New("minimal harus ada 1 laporan tersimpan")
	}
	idx := -1
	for i := range s.data.Reports {
		if s.data.Reports[i].ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		return errors.New("laporan tidak ditemukan")
	}
	s.data.Reports = append(s.data.Reports[:idx], s.data.Reports[idx+1:]...)
	if s.data.ActiveReportID == id {
		s.data.ActiveReportID = s.data.Reports[0].ID
	}
	return s.saveLocked()
}

// SetActiveReport menetapkan ID laporan aktif.
func (s *Store) SetActiveReport(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range s.data.Reports {
		if r.ID == id {
			s.data.ActiveReportID = id
			return s.saveLocked()
		}
	}
	return errors.New("laporan tidak ditemukan")
}

// UpdatePrintConfig menyimpan preferensi ukuran kertas, orientasi, dan skala cetak secara persisten.
func (s *Store) UpdatePrintConfig(cfg model.PrintConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.PrintConfig = NormalizePrintConfig(cfg)
	return s.saveLocked()
}

// UpdateUpdateConfig menyimpan konfigurasi repo update GitHub dan opsi cek otomatis.
func (s *Store) UpdateUpdateConfig(cfg model.UpdateConfig) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	prevChecked := s.data.UpdateConfig.LastCheckedAt
	prevSynced := s.data.UpdateConfig.LastSyncedAt
	norm := NormalizeUpdateConfig(cfg)
	if norm.LastCheckedAt == "" {
		norm.LastCheckedAt = prevChecked
	}
	if norm.LastSyncedAt == "" {
		norm.LastSyncedAt = prevSynced
	}
	s.data.UpdateConfig = norm
	return s.saveLocked()
}

// MarkUpdateChecked menyimpan timestamp pengecekan pembaruan terakhir.
func (s *Store) MarkUpdateChecked(checkedAt string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.UpdateConfig.LastCheckedAt = checkedAt
	return s.saveLocked()
}

// SyncMasterAndProfileToReports menyinkronkan profil, pejabat penilai, atasan, kop SK,
// dan opsional template Master Indikator/Kegiatan (tanpa menghapus realisasi yang sudah diisi).
func (s *Store) SyncMasterAndProfileToReports(scope string, includeMasterKegiatan bool) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	scope = strings.ToLower(strings.TrimSpace(scope))
	if scope == "" {
		scope = "active"
	}
	count := 0
	now := time.Now().Format(time.RFC3339)
	for i := range s.data.Reports {
		if scope == "active" && s.data.Reports[i].ID != s.data.ActiveReportID {
			continue
		}
		s.data.Reports[i].Pegawai = s.data.Profile
		s.data.Reports[i].PejabatPenilai = s.data.PejabatPenilai
		s.data.Reports[i].AtasanPenilai = s.data.AtasanPenilai
		s.data.Reports[i].SKHeader = s.data.SKHeader
		if includeMasterKegiatan {
			oldReal := map[string]struct{ r, ak float64 }{}
			for _, ind := range s.data.Reports[i].Indikator {
				for _, k := range ind.Kegiatan {
					oldReal[strings.ToUpper(k.Kode)] = struct{ r, ak float64 }{k.Realisasi, k.AKRealisasi}
				}
			}
			merged := calc.CloneIndikatorSlice(s.data.MasterIndikator)
			for ii := range merged {
				for ik := range merged[ii].Kegiatan {
					key := strings.ToUpper(merged[ii].Kegiatan[ik].Kode)
					if prev, ok := oldReal[key]; ok {
						merged[ii].Kegiatan[ik].Realisasi = prev.r
						merged[ii].Kegiatan[ik].AKRealisasi = prev.ak
					}
				}
			}
			s.data.Reports[i].Indikator = merged
		}
		s.data.Reports[i].UpdatedAt = now
		count++
	}
	s.data.UpdateConfig.LastSyncedAt = now
	if err := s.saveLocked(); err != nil {
		return 0, err
	}
	return count, nil
}

// NormalizeAllToStandards merapikan profil, pejabat penilai, atasan, master, dan seluruh laporan
// ke kaidah baku KBBI (EYD V) & BKN/ANRI lalu menyimpannya secara persisten ke pkp_data.json.
func (s *Store) NormalizeAllToStandards() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now().Format(time.RFC3339)

	s.data.Profile.Nama = standards.FormatPersonNameEYD(s.data.Profile.Nama)
	s.data.Profile.NIP = standards.FormatNIPBKN(s.data.Profile.NIP, false)
	s.data.Profile.PangkatGol = standards.FormatPangkatBKN(s.data.Profile.PangkatGol)
	s.data.Profile.Jabatan = standards.FormatTitleEYD(s.data.Profile.Jabatan)
	s.data.Profile.UnitKerja = standards.FormatTitleEYD(s.data.Profile.UnitKerja)
	s.data.Profile.UnitKerjaSingkat = standards.FormatTitleEYD(s.data.Profile.UnitKerjaSingkat)
	s.data.Profile.Kota = standards.FormatTitleEYD(s.data.Profile.Kota)

	s.data.PejabatPenilai.Nama = standards.FormatPersonNameEYD(s.data.PejabatPenilai.Nama)
	s.data.PejabatPenilai.NIP = standards.FormatNIPBKN(s.data.PejabatPenilai.NIP, false)
	s.data.AtasanPenilai.Nama = standards.FormatPersonNameEYD(s.data.AtasanPenilai.Nama)
	s.data.AtasanPenilai.NIP = standards.FormatNIPBKN(s.data.AtasanPenilai.NIP, false)

	for i := range s.data.MasterIndikator {
		ind := &s.data.MasterIndikator[i]
		ind.Nama = standards.FormatTitleEYD(ind.Nama)
		ind.SasaranKegiatan = standards.FormatTitleEYD(ind.SasaranKegiatan)
		ind.PKSatuan = standards.FormatUnitLabel(ind.PKSatuan, true)
		for j := range ind.Kegiatan {
			ind.Kegiatan[j].Uraian = standards.FormatSentenceKBBI(ind.Kegiatan[j].Uraian)
			ind.Kegiatan[j].Satuan = standards.FormatUnitLabel(ind.Kegiatan[j].Satuan, false)
		}
	}

	count := 0
	for i := range s.data.Reports {
		s.data.Reports[i] = standards.NormalizeReport(s.data.Reports[i])
		s.data.Reports[i].UpdatedAt = now
		count++
	}
	s.data.PrintConfig.WritingStandard = "kbbi_bkn"
	s.data.UpdateConfig.LastSyncedAt = now
	if err := s.saveLocked(); err != nil {
		return 0, err
	}
	return count, nil
}

// Restore mengganti seluruh database dari payload backup JSON.
func (s *Store) Restore(d model.AppData) error {
	if len(d.Reports) == 0 && len(d.MasterIndikator) == 0 {
		return errors.New("file backup tidak valid atau kosong")
	}
	if strings.TrimSpace(d.PromptConfig.CustomSystemRules) == "" {
		d.PromptConfig.CustomSystemRules = DefaultSystemRules
	}
	d.PrintConfig = NormalizePrintConfig(d.PrintConfig)
	d.UpdateConfig = NormalizeUpdateConfig(d.UpdateConfig)
	if d.Version < 2 {
		d.Version = 2
	}
	if d.ActiveReportID == "" && len(d.Reports) > 0 {
		d.ActiveReportID = d.Reports[0].ID
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data = d
	s.sortReportsLocked()
	return s.saveLocked()
}
