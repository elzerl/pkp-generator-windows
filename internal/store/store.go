package store

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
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

const (
	latestAutoBackupFilename = "latest_auto_backup.json"
	currentSchemaVersion     = 3
)

var nonSlugRe = regexp.MustCompile(`[^a-z0-9]+`)

// Store mengelola penyimpanan data lokal portabel (multi-profil) beserta vault backup bulanan persisten.
type Store struct {
	mu                sync.RWMutex
	path              string
	outputDi          string
	backupDir         string
	vaultDir          string
	appVersion        string
	restoredFromVault bool
	data              model.AppData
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

// ResolvePersistentVaultDir mengembalikan folder vault backup persisten lintas update/install ulang (%AppData%\PKPGenerator\Backups).
func ResolvePersistentVaultDir() string {
	if cfgDir, err := os.UserConfigDir(); err == nil && strings.TrimSpace(cfgDir) != "" {
		return filepath.Join(cfgDir, "PKPGenerator", "Backups")
	}
	return ""
}

func testDirWritable(dir string) bool {
	tmp := filepath.Join(dir, ".pkp_write_test")
	if err := os.WriteFile(tmp, []byte("ok"), 0o600); err != nil {
		return false
	}
	_ = os.Remove(tmp)
	return true
}

// DefaultPrintConfig mengembalikan pengaturan kertas & tema Excel default (Folio F4, Landscape, Tinggi Bebas/Fit Width, KBBI/BKN, Modern Navy).
func DefaultPrintConfig() model.PrintConfig {
	return model.PrintConfig{
		PaperSize:       "folio",
		Orientation:     "landscape",
		FitMode:         "fit_width",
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

// NormalizePrintConfig menormalkan field PrintConfig agar selalu valid (default FitMode = fit_width agar tinggi bebas multi-lembar).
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

// DefaultAppData mengembalikan data awal v3 (multi-profil) sesuai file PKP Desember 2026 Albait (standar KBBI/EYD V & BKN).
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

	now := time.Now().Format(time.RFC3339)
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
		UpdatedAt:      now,
	}

	ws := model.ProfileWorkspace{
		ID:              "pegawai-1",
		Label:           profile.Nama,
		Profile:         profile,
		PejabatPenilai:  pejabat,
		AtasanPenilai:   atasan,
		SKHeader:        sk,
		MasterIndikator: master,
		Reports:         []model.MonthlyReport{decReport},
		ActiveReportID:  "2026-12",
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	return model.AppData{
		Version:         currentSchemaVersion,
		ActiveProfileID: ws.ID,
		Profiles:        []model.ProfileWorkspace{ws},
		Profile:         profile,
		PejabatPenilai:  pejabat,
		AtasanPenilai:   atasan,
		SKHeader:        sk,
		MasterIndikator: calc.CloneIndikatorSlice(master),
		PromptConfig: model.PromptConfig{
			CustomSystemRules: DefaultSystemRules,
			APIProvider:       "",
			APIEndpoint:       "",
			APIKey:            "",
			APIModel:          "gemini-2.5-flash",
		},
		PrintConfig:    DefaultPrintConfig(),
		UpdateConfig:   DefaultUpdateConfig(),
		Reports:        []model.MonthlyReport{calc.CloneReport(decReport)},
		ActiveReportID: "2026-12",
	}
}

func cloneReportsSlice(src []model.MonthlyReport) []model.MonthlyReport {
	if src == nil {
		return nil
	}
	out := make([]model.MonthlyReport, len(src))
	for i, r := range src {
		out[i] = calc.CloneReport(r)
	}
	return out
}

func migrateAppData(d *model.AppData) {
	if strings.TrimSpace(d.PromptConfig.CustomSystemRules) == "" {
		d.PromptConfig.CustomSystemRules = DefaultSystemRules
	}
	// Migrasi v1/v2 -> v3: buka kunci tinggi halaman cetak default (fit_one_page -> fit_width)
	if d.Version < 3 {
		if d.PrintConfig.FitMode == "" || strings.EqualFold(strings.TrimSpace(d.PrintConfig.FitMode), "fit_one_page") {
			d.PrintConfig.FitMode = "fit_width"
		}
		d.Version = currentSchemaVersion
	}
	d.PrintConfig = NormalizePrintConfig(d.PrintConfig)
	d.UpdateConfig = NormalizeUpdateConfig(d.UpdateConfig)

	if len(d.Profiles) == 0 {
		now := time.Now().Format(time.RFC3339)
		label := strings.TrimSpace(d.Profile.Nama)
		if label == "" {
			label = "Pegawai 1"
		}
		activeRep := d.ActiveReportID
		if activeRep == "" && len(d.Reports) > 0 {
			activeRep = d.Reports[0].ID
		}
		d.Profiles = []model.ProfileWorkspace{
			{
				ID:              "pegawai-1",
				Label:           label,
				Profile:         d.Profile,
				PejabatPenilai:  d.PejabatPenilai,
				AtasanPenilai:   d.AtasanPenilai,
				SKHeader:        d.SKHeader,
				MasterIndikator: calc.CloneIndikatorSlice(d.MasterIndikator),
				Reports:         cloneReportsSlice(d.Reports),
				ActiveReportID:  activeRep,
				CreatedAt:       now,
				UpdatedAt:       now,
			},
		}
		d.ActiveProfileID = "pegawai-1"
	}

	idx := findProfileIndexInData(d, d.ActiveProfileID)
	if idx < 0 {
		idx = 0
		d.ActiveProfileID = d.Profiles[0].ID
	}
	applyProfileIndexToTopLevel(d, idx)
}

func findProfileIndexInData(d *model.AppData, profileID string) int {
	for i := range d.Profiles {
		if d.Profiles[i].ID == profileID {
			return i
		}
	}
	return -1
}

func applyProfileIndexToTopLevel(d *model.AppData, idx int) {
	if idx < 0 || idx >= len(d.Profiles) {
		return
	}
	ws := &d.Profiles[idx]
	if ws.ActiveReportID == "" && len(ws.Reports) > 0 {
		ws.ActiveReportID = ws.Reports[0].ID
	}
	d.ActiveProfileID = ws.ID
	d.Profile = ws.Profile
	d.PejabatPenilai = ws.PejabatPenilai
	d.AtasanPenilai = ws.AtasanPenilai
	d.SKHeader = ws.SKHeader
	d.MasterIndikator = calc.CloneIndikatorSlice(ws.MasterIndikator)
	d.Reports = cloneReportsSlice(ws.Reports)
	d.ActiveReportID = ws.ActiveReportID
}

func (s *Store) syncTopLevelToActiveProfileLocked() {
	if len(s.data.Profiles) == 0 {
		migrateAppData(&s.data)
		return
	}
	idx := findProfileIndexInData(&s.data, s.data.ActiveProfileID)
	if idx < 0 {
		idx = 0
		s.data.ActiveProfileID = s.data.Profiles[0].ID
	}
	ws := &s.data.Profiles[idx]
	if label := strings.TrimSpace(s.data.Profile.Nama); label != "" {
		ws.Label = label
	}
	ws.Profile = s.data.Profile
	ws.PejabatPenilai = s.data.PejabatPenilai
	ws.AtasanPenilai = s.data.AtasanPenilai
	ws.SKHeader = s.data.SKHeader
	ws.MasterIndikator = calc.CloneIndikatorSlice(s.data.MasterIndikator)
	ws.Reports = cloneReportsSlice(s.data.Reports)
	ws.ActiveReportID = s.data.ActiveReportID
	ws.UpdatedAt = time.Now().Format(time.RFC3339)
}

func (s *Store) loadActiveProfileToTopLevelLocked() {
	idx := findProfileIndexInData(&s.data, s.data.ActiveProfileID)
	if idx < 0 && len(s.data.Profiles) > 0 {
		idx = 0
	}
	applyProfileIndexToTopLevel(&s.data, idx)
}

func parseAppDataPayload(raw []byte) (model.AppData, bool, error) {
	// Coba format BackupEnvelope terlebih dahulu
	var env model.BackupEnvelope
	if err := json.Unmarshal(raw, &env); err == nil && (len(env.Data.MasterIndikator) > 0 || len(env.Data.Reports) > 0 || len(env.Data.Profiles) > 0) {
		return env.Data, true, nil
	}
	// Fallback: format raw AppData (v1, v2, v3)
	var d model.AppData
	if err := json.Unmarshal(raw, &d); err != nil {
		return model.AppData{}, false, err
	}
	if len(d.MasterIndikator) == 0 && len(d.Reports) == 0 && len(d.Profiles) == 0 {
		return model.AppData{}, false, errors.New("file backup tidak berisi data laporan maupun profil yang valid")
	}
	return d, false, nil
}

// Open membuka atau membuat pkp_data.json secara terisolasi (tanpa menyentuh vault global user).
func Open(baseDir string) (*Store, error) {
	return OpenWithVault(baseDir, "", "")
}

// OpenWithVault membuka pkp_data.json pada baseDir, dan bila belum ada akan memulihkan otomatis
// dari vaultDir/latest_auto_backup.json (aman saat pindah folder, install Setup App, atau update).
func OpenWithVault(baseDir, vaultDir, appVersion string) (*Store, error) {
	if baseDir == "" {
		baseDir = ResolveBaseDir()
	}
	if err := os.MkdirAll(baseDir, 0o755); err != nil {
		return nil, err
	}
	if strings.TrimSpace(appVersion) == "" {
		appVersion = "1.5.0"
	}
	backupDir := filepath.Join(baseDir, "Backups")
	if strings.TrimSpace(vaultDir) == "" {
		vaultDir = backupDir
	}
	_ = os.MkdirAll(backupDir, 0o755)
	_ = os.MkdirAll(vaultDir, 0o755)

	s := &Store{
		path:       filepath.Join(baseDir, "pkp_data.json"),
		outputDi:   filepath.Join(baseDir, "Output_Laporan"),
		backupDir:  backupDir,
		vaultDir:   vaultDir,
		appVersion: appVersion,
	}

	if b, err := os.ReadFile(s.path); err == nil {
		if d, _, err := parseAppDataPayload(b); err == nil {
			migrateAppData(&d)
			s.data = d
			_ = s.saveLocked()
			return s, nil
		}
	}

	// Coba pemulihan otomatis dari vault persisten bila file lokal belum ada
	if vaultDir != "" && vaultDir != backupDir {
		vaultLatest := filepath.Join(vaultDir, latestAutoBackupFilename)
		if b, err := os.ReadFile(vaultLatest); err == nil {
			if d, _, err := parseAppDataPayload(b); err == nil {
				migrateAppData(&d)
				s.data = d
				s.restoredFromVault = true
				if err := s.saveLocked(); err != nil {
					return nil, err
				}
				return s, nil
			}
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

// BackupDir mengembalikan folder backup lokal di sebelah database.
func (s *Store) BackupDir() string { return s.backupDir }

// VaultDir mengembalikan folder vault backup persisten lintas update.
func (s *Store) VaultDir() string { return s.vaultDir }

// RestoredFromVault menandakan apakah database lokal baru saja dipulihkan otomatis dari vault persisten.
func (s *Store) RestoredFromVault() bool { return s.restoredFromVault }

func writeFileAtomic(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (s *Store) countTotalReportsLocked() int {
	total := 0
	for _, p := range s.data.Profiles {
		total += len(p.Reports)
	}
	if total == 0 {
		return len(s.data.Reports)
	}
	return total
}

func (s *Store) buildEnvelopeLocked(filename, kind, period, note string) (model.BackupEnvelope, []byte, error) {
	dataCopy := s.cloneDataLocked()
	meta := model.BackupMeta{
		ID:           filename,
		Filename:     filename,
		Kind:         kind,
		Period:       period,
		AppVersion:   s.appVersion,
		Note:         note,
		CreatedAt:    time.Now().Format(time.RFC3339),
		ProfileCount: len(dataCopy.Profiles),
		ReportCount:  s.countTotalReportsLocked(),
		Location:     "vault",
	}
	env := model.BackupEnvelope{Meta: meta, Data: dataCopy}
	raw, err := json.MarshalIndent(env, "", "  ")
	if err != nil {
		return model.BackupEnvelope{}, nil, err
	}
	meta.SizeBytes = int64(len(raw))
	env.Meta = meta
	raw, err = json.MarshalIndent(env, "", "  ")
	if err != nil {
		return model.BackupEnvelope{}, nil, err
	}
	env.Meta.SizeBytes = int64(len(raw))
	return env, raw, nil
}

func (s *Store) writeMirrorBackupLocked(filename string, raw []byte) error {
	var firstErr error
	if s.backupDir != "" {
		if err := writeFileAtomic(filepath.Join(s.backupDir, filename), raw); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	if s.vaultDir != "" && s.vaultDir != s.backupDir {
		if err := writeFileAtomic(filepath.Join(s.vaultDir, filename), raw); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func (s *Store) writeAutoBackupsLocked() {
	// 1. Cermin terbaru lintas update/install
	if _, raw, err := s.buildEnvelopeLocked(latestAutoBackupFilename, "auto", s.data.ActiveReportID, "Cadangan otomatis terbaru lintas update"); err == nil {
		_ = s.writeMirrorBackupLocked(latestAutoBackupFilename, raw)
	}
	// 2. Snapshot bulanan untuk periode laporan aktif (mis. monthly_2026-12.json)
	period := strings.TrimSpace(s.data.ActiveReportID)
	if period != "" && len(period) == 7 && period[4] == '-' {
		fname := "monthly_" + period + ".json"
		note := fmt.Sprintf("Backup bulanan otomatis periode %s", period)
		if _, raw, err := s.buildEnvelopeLocked(fname, "monthly", period, note); err == nil {
			_ = s.writeMirrorBackupLocked(fname, raw)
		}
	}
}

func (s *Store) cloneDataLocked() model.AppData {
	b, _ := json.Marshal(s.data)
	var out model.AppData
	_ = json.Unmarshal(b, &out)
	return out
}

func (s *Store) saveLocked() error {
	s.syncTopLevelToActiveProfileLocked()
	b, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	if err := writeFileAtomic(s.path, b); err != nil {
		return err
	}
	// Best-effort backup otomatis agar tidak pernah memblokir penyimpanan utama
	s.writeAutoBackupsLocked()
	return nil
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
	return s.cloneDataLocked()
}

// BuildBackupEnvelopeBytes menghasilkan payload BackupEnvelope lengkap siap unduh.
func (s *Store) BuildBackupEnvelopeBytes(note string) ([]byte, string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	dateStr := time.Now().Format("2006-01-02")
	filename := fmt.Sprintf("pkp_backup_all_%s.json", dateStr)
	_, raw, err := s.buildEnvelopeLocked(filename, "manual", s.data.ActiveReportID, note)
	return raw, filename, err
}

// ===== Multi-Profil CRUD =====

func (s *Store) generateUniqueProfileIDLocked(nama string) string {
	slug := nonSlugRe.ReplaceAllString(strings.ToLower(strings.TrimSpace(nama)), "-")
	slug = strings.Trim(slug, "-")
	if slug == "" {
		slug = "pegawai"
	}
	if len(slug) > 24 {
		slug = strings.Trim(slug[:24], "-")
	}
	candidate := slug
	seq := 2
	for findProfileIndexInData(&s.data, candidate) >= 0 {
		candidate = fmt.Sprintf("%s-%d", slug, seq)
		seq++
	}
	return candidate
}

// ProfileSummaries mengembalikan daftar ringkasan seluruh profil pegawai yang tersimpan.
func (s *Store) ProfileSummaries() []model.ProfileSummary {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.ProfileSummary, 0, len(s.data.Profiles))
	for _, ws := range s.data.Profiles {
		nama := ws.Profile.Nama
		if strings.TrimSpace(nama) == "" {
			nama = ws.Label
		}
		out = append(out, model.ProfileSummary{
			ID:          ws.ID,
			Label:       ws.Label,
			Nama:        nama,
			NIP:         ws.Profile.NIP,
			Jabatan:     ws.Profile.Jabatan,
			UnitKerja:   ws.Profile.UnitKerja,
			ReportCount: len(ws.Reports),
			Active:      ws.ID == s.data.ActiveProfileID,
		})
	}
	return out
}

// SwitchProfile berpindah ke ruang kerja profil pegawai lain tanpa menghapus data profil sebelumnya.
func (s *Store) SwitchProfile(profileID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.syncTopLevelToActiveProfileLocked()
	idx := findProfileIndexInData(&s.data, profileID)
	if idx < 0 {
		return errors.New("profil pegawai tidak ditemukan")
	}
	s.data.ActiveProfileID = s.data.Profiles[idx].ID
	s.loadActiveProfileToTopLevelLocked()
	return s.saveLocked()
}

// CreateProfile menambahkan profil pegawai baru (menyalin master kegiatan atau mulai kosong siap edit) lalu mengaktifkannya.
func (s *Store) CreateProfile(profile model.PegawaiProfile, pejabat, atasan model.PejabatInfo, cloneFromProfileID string, tahun, bulan int) (model.ProfileWorkspace, error) {
	if strings.TrimSpace(profile.Nama) == "" {
		return model.ProfileWorkspace{}, errors.New("nama pegawai wajib diisi")
	}
	if tahun < 2000 || tahun > 2100 {
		tahun = time.Now().Year()
	}
	if bulan < 1 || bulan > 12 {
		bulan = int(time.Now().Month())
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.syncTopLevelToActiveProfileLocked()

	now := time.Now().Format(time.RFC3339)
	var src *model.ProfileWorkspace
	if cloneFromProfileID != "" && cloneFromProfileID != "blank" {
		if idx := findProfileIndexInData(&s.data, cloneFromProfileID); idx >= 0 {
			src = &s.data.Profiles[idx]
		}
	}

	sk := s.data.SKHeader
	if src != nil {
		sk = src.SKHeader
		if strings.TrimSpace(pejabat.Nama) == "" {
			pejabat = src.PejabatPenilai
		}
		if strings.TrimSpace(atasan.Nama) == "" {
			atasan = src.AtasanPenilai
		}
		if strings.TrimSpace(profile.UnitKerja) == "" {
			profile.UnitKerja = src.Profile.UnitKerja
		}
		if strings.TrimSpace(profile.UnitKerjaSingkat) == "" {
			profile.UnitKerjaSingkat = src.Profile.UnitKerjaSingkat
		}
		if strings.TrimSpace(profile.Kota) == "" {
			profile.Kota = src.Profile.Kota
		}
	}
	if strings.TrimSpace(profile.UnitKerjaSingkat) == "" {
		profile.UnitKerjaSingkat = profile.UnitKerja
	}
	if strings.TrimSpace(profile.Kota) == "" {
		profile.Kota = "Pagar Alam"
	}

	var master []model.Indikator
	if src != nil && len(src.MasterIndikator) > 0 {
		master = calc.CloneIndikatorSlice(src.MasterIndikator)
		for i := range master {
			for j := range master[i].Kegiatan {
				master[i].Kegiatan[j].Realisasi = 0
				master[i].Kegiatan[j].AKRealisasi = 0
			}
		}
	} else {
		// Template kosong minimal 1 indikator & 1 kegiatan agar siap langsung diedit
		master = []model.Indikator{
			{
				Kode:              "IND-1",
				Nama:              "Pelaksanaan Tugas Pokok Jabatan",
				SasaranKegiatan:   "Terlaksananya tugas dan fungsi jabatan secara tepat waktu dan akuntabel",
				PKTargetMutu:      100,
				PKTargetKuantitas: 120,
				PKSatuan:          "Dokumen",
				PKBulanChecklist:  [12]bool{true, true, true, true, true, true, true, true, true, true, true, true},
				Kegiatan: []model.Kegiatan{
					{
						Kode:       "K1",
						Uraian:     "Melaksanakan kegiatan tugas jabatan utama (ubah sesuai uraian tugas Anda)",
						Target:     10,
						Satuan:     "dokumen",
						MutuTarget: 100,
					},
				},
			},
		}
	}

	repID := calc.MakeReportID(tahun, bulan)
	firstRep := model.MonthlyReport{
		ID:             repID,
		Bulan:          bulan,
		Tahun:          tahun,
		TanggalTTD:     calc.DefaultTanggalTTD(profile.Kota, tahun, bulan),
		TanggalPK:      calc.DefaultTanggalPK(profile.Kota, tahun),
		Pegawai:        profile,
		PejabatPenilai: pejabat,
		AtasanPenilai:  atasan,
		SKHeader:       sk,
		Indikator:      calc.CloneIndikatorSlice(master),
		RekapExtra:     []model.RekapExtraPegawai{},
		UpdatedAt:      now,
	}

	ws := model.ProfileWorkspace{
		ID:              s.generateUniqueProfileIDLocked(profile.Nama),
		Label:           strings.TrimSpace(profile.Nama),
		Profile:         profile,
		PejabatPenilai:  pejabat,
		AtasanPenilai:   atasan,
		SKHeader:        sk,
		MasterIndikator: master,
		Reports:         []model.MonthlyReport{firstRep},
		ActiveReportID:  repID,
		CreatedAt:       now,
		UpdatedAt:       now,
	}

	s.data.Profiles = append(s.data.Profiles, ws)
	s.data.ActiveProfileID = ws.ID
	s.loadActiveProfileToTopLevelLocked()
	if err := s.saveLocked(); err != nil {
		return model.ProfileWorkspace{}, err
	}
	return ws, nil
}

// DuplicateProfile menduplikasi profil yang ada (beserta master kegiatan, tanpa menyalin angka realisasi lama).
func (s *Store) DuplicateProfile(sourceID, newNama, newNIP, newPangkat, newJabatan string) (model.ProfileWorkspace, error) {
	s.mu.RLock()
	idx := findProfileIndexInData(&s.data, sourceID)
	if idx < 0 {
		s.mu.RUnlock()
		return model.ProfileWorkspace{}, errors.New("profil sumber tidak ditemukan")
	}
	src := s.data.Profiles[idx]
	s.mu.RUnlock()

	prof := src.Profile
	if strings.TrimSpace(newNama) != "" {
		prof.Nama = strings.TrimSpace(newNama)
	} else {
		prof.Nama = strings.TrimSpace(src.Profile.Nama) + " (Salinan)"
	}
	if strings.TrimSpace(newNIP) != "" {
		prof.NIP = strings.TrimSpace(newNIP)
	}
	if strings.TrimSpace(newPangkat) != "" {
		prof.PangkatGol = strings.TrimSpace(newPangkat)
	}
	if strings.TrimSpace(newJabatan) != "" {
		prof.Jabatan = strings.TrimSpace(newJabatan)
	}

	now := time.Now()
	tahun, bulan := now.Year(), int(now.Month())
	if len(src.Reports) > 0 {
		tahun = src.Reports[0].Tahun
		bulan = src.Reports[0].Bulan
	}
	return s.CreateProfile(prof, src.PejabatPenilai, src.AtasanPenilai, src.ID, tahun, bulan)
}

// DeleteProfile menghapus profil pegawai (minimal harus tersisa 1 profil).
func (s *Store) DeleteProfile(profileID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.syncTopLevelToActiveProfileLocked()
	if len(s.data.Profiles) <= 1 {
		return errors.New("minimal harus tersisa 1 profil pegawai")
	}
	idx := findProfileIndexInData(&s.data, profileID)
	if idx < 0 {
		return errors.New("profil pegawai tidak ditemukan")
	}
	s.data.Profiles = append(s.data.Profiles[:idx], s.data.Profiles[idx+1:]...)
	if s.data.ActiveProfileID == profileID {
		s.data.ActiveProfileID = s.data.Profiles[0].ID
	}
	s.loadActiveProfileToTopLevelLocked()
	return s.saveLocked()
}

// ===== Backup Vault Manajemen =====

func sanitizeBackupID(id string) (string, error) {
	base := filepath.Base(strings.TrimSpace(id))
	if base == "" || base == "." || base == ".." || base != strings.TrimSpace(id) {
		return "", errors.New("nama file backup tidak valid")
	}
	if !strings.HasSuffix(strings.ToLower(base), ".json") {
		return "", errors.New("file backup harus berformat .json")
	}
	return base, nil
}

// CreateBackup membuat snapshot backup bernama jelas ke folder lokal dan vault persisten.
func (s *Store) CreateBackup(kind, period, note string) (model.BackupMeta, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.syncTopLevelToActiveProfileLocked()
	kind = strings.ToLower(strings.TrimSpace(kind))
	if kind == "" {
		kind = "manual"
	}
	if strings.TrimSpace(period) == "" {
		period = s.data.ActiveReportID
	}
	var filename string
	switch kind {
	case "monthly":
		safeP := strings.ReplaceAll(strings.TrimSpace(period), "/", "-")
		filename = fmt.Sprintf("monthly_%s.json", safeP)
		if strings.TrimSpace(note) == "" {
			note = fmt.Sprintf("Backup bulanan periode %s", safeP)
		}
	case "pre-update", "pre-restore", "manual":
		filename = fmt.Sprintf("%s_%s.json", kind, time.Now().Format("20060102-150405"))
	default:
		kind = "manual"
		filename = fmt.Sprintf("manual_%s.json", time.Now().Format("20060102-150405"))
	}
	env, raw, err := s.buildEnvelopeLocked(filename, kind, period, note)
	if err != nil {
		return model.BackupMeta{}, err
	}
	if err := s.writeMirrorBackupLocked(filename, raw); err != nil {
		return model.BackupMeta{}, err
	}
	env.Meta.Location = "vault"
	return env.Meta, nil
}

// ListBackups mengembalikan daftar seluruh file backup dari vault persisten dan folder lokal.
func (s *Store) ListBackups() ([]model.BackupMeta, error) {
	s.mu.RLock()
	vaultDir := s.vaultDir
	localDir := s.backupDir
	s.mu.RUnlock()

	seen := map[string]model.BackupMeta{}
	scanDir := func(dir, loc string) {
		if dir == "" {
			return
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return
		}
		for _, e := range entries {
			if e.IsDir() {
				continue
			}
			name := e.Name()
			if name == latestAutoBackupFilename || !strings.HasSuffix(strings.ToLower(name), ".json") {
				continue
			}
			if _, exists := seen[name]; exists {
				continue
			}
			full := filepath.Join(dir, name)
			info, err := e.Info()
			if err != nil {
				continue
			}
			raw, err := os.ReadFile(full)
			if err != nil {
				continue
			}
			meta := model.BackupMeta{
				ID:        name,
				Filename:  name,
				Kind:      "manual",
				CreatedAt: info.ModTime().Format(time.RFC3339),
				SizeBytes: info.Size(),
				Location:  loc,
			}
			var env model.BackupEnvelope
			if err := json.Unmarshal(raw, &env); err == nil && env.Meta.Filename != "" {
				meta = env.Meta
				meta.ID = name
				meta.Filename = name
				meta.SizeBytes = info.Size()
				meta.Location = loc
			} else if d, _, err := parseAppDataPayload(raw); err == nil {
				meta.ProfileCount = len(d.Profiles)
				if meta.ProfileCount == 0 {
					meta.ProfileCount = 1
				}
				meta.ReportCount = len(d.Reports)
			}
			seen[name] = meta
		}
	}

	// Utamakan vault persisten agar lokasi akurat
	scanDir(vaultDir, "vault")
	if localDir != vaultDir {
		scanDir(localDir, "local")
	}

	out := make([]model.BackupMeta, 0, len(seen))
	for _, m := range seen {
		out = append(out, m)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt > out[j].CreatedAt
	})
	return out, nil
}

// ReadBackupBytes membaca isi file backup berdasarkan ID filename secara aman.
func (s *Store) ReadBackupBytes(id string) ([]byte, string, error) {
	safe, err := sanitizeBackupID(id)
	if err != nil {
		return nil, "", err
	}
	s.mu.RLock()
	vaultDir := s.vaultDir
	localDir := s.backupDir
	s.mu.RUnlock()

	candidates := []string{filepath.Join(vaultDir, safe)}
	if localDir != "" && localDir != vaultDir {
		candidates = append(candidates, filepath.Join(localDir, safe))
	}
	for _, p := range candidates {
		if raw, err := os.ReadFile(p); err == nil {
			return raw, safe, nil
		}
	}
	return nil, "", errors.New("file backup tidak ditemukan")
}

// RestoreFromBytes memulihkan database dari BackupEnvelope maupun AppData lama (v1–v3), dengan backup pengaman pre-restore.
func (s *Store) RestoreFromBytes(raw []byte) error {
	d, _, err := parseAppDataPayload(raw)
	if err != nil {
		return errors.New("file backup tidak valid atau kosong")
	}
	migrateAppData(&d)

	// Buat backup pengaman kondisi saat ini sebelum menimpa data
	_, _ = s.CreateBackup("pre-restore", "", "Cadangan otomatis sebelum restore backup")

	s.mu.Lock()
	defer s.mu.Unlock()
	s.data = d
	s.sortReportsLocked()
	return s.saveLocked()
}

// RestoreBackupByID memulihkan database dari salah satu file backup yang tersimpan di vault/lokal.
func (s *Store) RestoreBackupByID(id string) error {
	raw, _, err := s.ReadBackupBytes(id)
	if err != nil {
		return err
	}
	return s.RestoreFromBytes(raw)
}

// DeleteBackup menghapus file snapshot backup dari folder lokal dan vault.
func (s *Store) DeleteBackup(id string) error {
	safe, err := sanitizeBackupID(id)
	if err != nil {
		return err
	}
	if safe == latestAutoBackupFilename {
		return errors.New("cadangan otomatis terbaru tidak dapat dihapus")
	}
	s.mu.Lock()
	vaultDir := s.vaultDir
	localDir := s.backupDir
	s.mu.Unlock()

	removed := false
	for _, dir := range []string{localDir, vaultDir} {
		if dir == "" {
			continue
		}
		p := filepath.Join(dir, safe)
		if err := os.Remove(p); err == nil {
			removed = true
		}
	}
	if !removed {
		return errors.New("file backup tidak ditemukan")
	}
	return nil
}

// ===== Operasi Laporan & Profil Aktif =====

// GetReport mencari laporan berdasarkan ID pada profil aktif.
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

// UpdateProfile memperbarui profil pegawai, pejabat penilai, atasan, dan SK header pada profil aktif.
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

// UpdateMaster memperbarui daftar Master Indikator & Kegiatan pada profil aktif.
func (s *Store) UpdateMaster(indikator []model.Indikator, applyToActive bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data.MasterIndikator = calc.CloneIndikatorSlice(indikator)
	if applyToActive {
		for i := range s.data.Reports {
			if s.data.Reports[i].ID == s.data.ActiveReportID {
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

// CreateReport membuat laporan bulanan baru dari Master atau duplikasi dari laporan lain pada profil aktif.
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

// SaveReport menyimpan perubahan pada laporan bulanan profil aktif (dan opsional memperbarui master).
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

// DeleteReport menghapus laporan berdasarkan ID pada profil aktif.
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

// SetActiveReport menetapkan ID laporan aktif pada profil aktif.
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

// UpdatePrintConfig menyimpan preferensi ukuran kertas, orientasi, skala cetak, dan tema secara persisten.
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
// dan opsional template Master Indikator/Kegiatan pada profil aktif (tanpa menghapus realisasi yang sudah diisi).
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

// NormalizeAllToStandards merapikan seluruh profil pegawai, master, dan laporan tersimpan
// ke kaidah baku KBBI (EYD V) & BKN/ANRI lalu menyimpannya secara persisten.
func (s *Store) NormalizeAllToStandards() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.syncTopLevelToActiveProfileLocked()
	now := time.Now().Format(time.RFC3339)

	count := 0
	for pi := range s.data.Profiles {
		ws := &s.data.Profiles[pi]
		ws.Profile.Nama = standards.FormatPersonNameEYD(ws.Profile.Nama)
		ws.Profile.NIP = standards.FormatNIPBKN(ws.Profile.NIP, false)
		ws.Profile.PangkatGol = standards.FormatPangkatBKN(ws.Profile.PangkatGol)
		ws.Profile.Jabatan = standards.FormatTitleEYD(ws.Profile.Jabatan)
		ws.Profile.UnitKerja = standards.FormatTitleEYD(ws.Profile.UnitKerja)
		ws.Profile.UnitKerjaSingkat = standards.FormatTitleEYD(ws.Profile.UnitKerjaSingkat)
		ws.Profile.Kota = standards.FormatTitleEYD(ws.Profile.Kota)
		if ws.Profile.Nama != "" {
			ws.Label = ws.Profile.Nama
		}
		ws.PejabatPenilai.Nama = standards.FormatPersonNameEYD(ws.PejabatPenilai.Nama)
		ws.PejabatPenilai.NIP = standards.FormatNIPBKN(ws.PejabatPenilai.NIP, false)
		ws.AtasanPenilai.Nama = standards.FormatPersonNameEYD(ws.AtasanPenilai.Nama)
		ws.AtasanPenilai.NIP = standards.FormatNIPBKN(ws.AtasanPenilai.NIP, false)

		for i := range ws.MasterIndikator {
			ind := &ws.MasterIndikator[i]
			ind.Nama = standards.FormatTitleEYD(ind.Nama)
			ind.SasaranKegiatan = standards.FormatTitleEYD(ind.SasaranKegiatan)
			ind.PKSatuan = standards.FormatUnitLabel(ind.PKSatuan, true)
			for j := range ind.Kegiatan {
				ind.Kegiatan[j].Uraian = standards.FormatSentenceKBBI(ind.Kegiatan[j].Uraian)
				ind.Kegiatan[j].Satuan = standards.FormatUnitLabel(ind.Kegiatan[j].Satuan, false)
			}
		}

		for i := range ws.Reports {
			ws.Reports[i] = standards.NormalizeReport(ws.Reports[i])
			ws.Reports[i].UpdatedAt = now
			count++
		}
		ws.UpdatedAt = now
	}

	s.loadActiveProfileToTopLevelLocked()
	s.data.PrintConfig.WritingStandard = "kbbi_bkn"
	s.data.UpdateConfig.LastSyncedAt = now
	if err := s.saveLocked(); err != nil {
		return 0, err
	}
	return count, nil
}

// Restore mengganti seluruh database dari payload backup JSON (kompatibilitas langsung).
func (s *Store) Restore(d model.AppData) error {
	raw, err := json.Marshal(d)
	if err != nil {
		return err
	}
	return s.RestoreFromBytes(raw)
}
