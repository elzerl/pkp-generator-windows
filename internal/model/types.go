package model

// PegawaiProfile menyimpan identitas pegawai yang dinilai.
type PegawaiProfile struct {
	Nama             string `json:"nama"`
	NIP              string `json:"nip"`
	PangkatGol       string `json:"pangkat_gol"`
	Jabatan          string `json:"jabatan"`
	UnitKerja        string `json:"unit_kerja"`
	UnitKerjaSingkat string `json:"unit_kerja_singkat"`
	Kota             string `json:"kota"`
}

// PejabatInfo menyimpan nama dan NIP pejabat penilai atau atasan penilai.
type PejabatInfo struct {
	Nama string `json:"nama"`
	NIP  string `json:"nip"`
}

// SKHeader menyimpan teks lampiran keputusan pada sheet PK.
type SKHeader struct {
	Baris1  string `json:"baris1"`
	Baris2  string `json:"baris2"`
	Nomor   string `json:"nomor"`
	Tanggal string `json:"tanggal"`
}

// Kegiatan mewakili satu baris kegiatan tugas jabatan dalam sebuah indikator kinerja.
type Kegiatan struct {
	Kode        string  `json:"kode"`
	Uraian      string  `json:"uraian"`
	AKTarget    float64 `json:"ak_target"`
	Target      float64 `json:"target"`
	Satuan      string  `json:"satuan"`
	MutuTarget  float64 `json:"mutu_target"`
	AKRealisasi float64 `json:"ak_realisasi"`
	Realisasi   float64 `json:"realisasi"`
}

// Indikator mewakili satu indikator kinerja (memiliki daftar kegiatan & data PK tahunan).
type Indikator struct {
	Kode              string     `json:"kode"`
	Nama              string     `json:"nama"`
	SasaranKegiatan   string     `json:"sasaran_kegiatan"`
	PKTargetMutu      float64    `json:"pk_target_mutu"`
	PKTargetKuantitas float64    `json:"pk_target_kuantitas"`
	PKSatuan          string     `json:"pk_satuan"`
	PKBulanChecklist  [12]bool   `json:"pk_bulan_checklist"`
	PKPaguAnggaran    string     `json:"pk_pagu_anggaran"`
	Kegiatan          []Kegiatan `json:"kegiatan"`
}

// RekapExtraPegawai adalah baris pegawai tambahan opsional pada sheet REKAP.
type RekapExtraPegawai struct {
	Nama       string  `json:"nama"`
	NIP        string  `json:"nip"`
	AK         float64 `json:"ak"`
	Jabatan    string  `json:"jabatan"`
	Capaian    float64 `json:"capaian"`
	Keterangan string  `json:"keterangan"`
}

// MonthlyReport menyimpan satu laporan PKP bulanan lengkap.
type MonthlyReport struct {
	ID             string              `json:"id"`
	Bulan          int                 `json:"bulan"`
	Tahun          int                 `json:"tahun"`
	TanggalTTD     string              `json:"tanggal_ttd"`
	TanggalPK      string              `json:"tanggal_pk"`
	Pegawai        PegawaiProfile      `json:"pegawai"`
	PejabatPenilai PejabatInfo         `json:"pejabat_penilai"`
	AtasanPenilai  PejabatInfo         `json:"atasan_penilai"`
	SKHeader       SKHeader            `json:"sk_header"`
	Indikator      []Indikator         `json:"indikator"`
	RekapExtra     []RekapExtraPegawai `json:"rekap_extra"`
	UpdatedAt      string              `json:"updated_at"`
}

// PromptConfig menyimpan aturan tambahan Prompt Master dan konfigurasi API AI opsional.
type PromptConfig struct {
	CustomSystemRules string `json:"custom_system_rules"`
	APIProvider       string `json:"api_provider"` // "", "gemini", "openai", "ollama"
	APIEndpoint       string `json:"api_endpoint"`
	APIKey            string `json:"api_key"`
	APIModel          string `json:"api_model"`
}

// PrintConfig menyimpan preferensi ukuran kertas, orientasi, skala cetak, standar penulisan, dan tema warna Excel secara persisten.
type PrintConfig struct {
	PaperSize       string `json:"paper_size"`       // "folio" | "a4"
	Orientation     string `json:"orientation"`      // "landscape" | "portrait"
	FitMode         string `json:"fit_mode"`         // "fit_width" | "auto" | "fit_one_page"
	WritingStandard string `json:"writing_standard"` // "kbbi_bkn" | "raw"
	ExcelTheme      string `json:"excel_theme"`      // "modern_navy" | "classic_bw"
}

// StandardFieldChange mewakili satu contoh perubahan ejaan/format ke standar KBBI (EYD V) & BKN.
type StandardFieldChange struct {
	Field  string `json:"field"`
	Before string `json:"before"`
	After  string `json:"after"`
	Rule   string `json:"rule"`
}

// UpdateConfig menyimpan pengaturan notifikasi pembaruan dan sinkronisasi GitHub.
type UpdateConfig struct {
	RepoOwner          string `json:"repo_owner"`
	RepoName           string `json:"repo_name"`
	Branch             string `json:"branch"`
	AutoCheckOnStartup bool   `json:"auto_check_on_startup"`
	LastCheckedAt      string `json:"last_checked_at"`
	LastSyncedAt       string `json:"last_synced_at"`
}

// UpdateManifest merepresentasikan file version.json di repository GitHub.
type UpdateManifest struct {
	Version     string   `json:"version"`
	ReleasedAt  string   `json:"released_at"`
	DownloadURL string   `json:"download_url"`
	SHA256      string   `json:"sha256"`
	SetupURL    string   `json:"setup_url,omitempty"`
	SetupSHA256 string   `json:"setup_sha256,omitempty"`
	Changelog   []string `json:"changelog"`
}

// UpdateCheckResult adalah hasil pengecekan pembaruan ke GitHub.
type UpdateCheckResult struct {
	CurrentVersion  string   `json:"current_version"`
	LatestVersion   string   `json:"latest_version"`
	UpdateAvailable bool     `json:"update_available"`
	DownloadURL     string   `json:"download_url"`
	SetupURL        string   `json:"setup_url,omitempty"`
	SetupSHA256     string   `json:"setup_sha256,omitempty"`
	ReleasedAt      string   `json:"released_at"`
	SHA256          string   `json:"sha256"`
	Changelog       []string `json:"changelog"`
	CheckedAt       string   `json:"checked_at"`
	Source          string   `json:"source"`
}

// ProfileWorkspace menyimpan ruang kerja lengkap satu pegawai (profil, pejabat, master, dan seluruh laporan bulanannya).
type ProfileWorkspace struct {
	ID              string          `json:"id"`
	Label           string          `json:"label"`
	Profile         PegawaiProfile  `json:"profile"`
	PejabatPenilai  PejabatInfo     `json:"pejabat_penilai"`
	AtasanPenilai   PejabatInfo     `json:"atasan_penilai"`
	SKHeader        SKHeader        `json:"sk_header"`
	MasterIndikator []Indikator     `json:"master_indikator"`
	Reports         []MonthlyReport `json:"reports"`
	ActiveReportID  string          `json:"active_report_id"`
	CreatedAt       string          `json:"created_at"`
	UpdatedAt       string          `json:"updated_at"`
}

// ProfileSummary menyajikan ringkasan daftar profil pegawai untuk switcher sidebar & tab kelola profil.
type ProfileSummary struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	Nama        string `json:"nama"`
	NIP         string `json:"nip"`
	Jabatan     string `json:"jabatan"`
	UnitKerja   string `json:"unit_kerja"`
	ReportCount int    `json:"report_count"`
	Active      bool   `json:"active"`
}

// BackupMeta menyimpan metadata file snapshot backup bulanan / pra-update / manual.
type BackupMeta struct {
	ID           string `json:"id"`
	Filename     string `json:"filename"`
	Kind         string `json:"kind"` // "monthly" | "pre-update" | "pre-restore" | "manual"
	Period       string `json:"period"`
	AppVersion   string `json:"app_version"`
	Note         string `json:"note"`
	CreatedAt    string `json:"created_at"`
	ProfileCount int    `json:"profile_count"`
	ReportCount  int    `json:"report_count"`
	SizeBytes    int64  `json:"size_bytes"`
	Location     string `json:"location"` // "vault" | "local"
}

// BackupEnvelope membungkus snapshot AppData lengkap beserta metadata backup.
type BackupEnvelope struct {
	Meta BackupMeta `json:"meta"`
	Data AppData    `json:"data"`
}

// AppData adalah struktur database JSON portabel lokal aplikasi.
// Field top-level selalu disinkronkan dengan profil aktif demi kompatibilitas mundur penuh.
type AppData struct {
	Version         int                `json:"version"`
	ActiveProfileID string             `json:"active_profile_id"`
	Profiles        []ProfileWorkspace `json:"profiles"`
	Profile         PegawaiProfile     `json:"profile"`
	PejabatPenilai  PejabatInfo        `json:"pejabat_penilai"`
	AtasanPenilai   PejabatInfo        `json:"atasan_penilai"`
	SKHeader        SKHeader           `json:"sk_header"`
	MasterIndikator []Indikator        `json:"master_indikator"`
	PromptConfig    PromptConfig       `json:"prompt_config"`
	PrintConfig     PrintConfig        `json:"print_config"`
	UpdateConfig    UpdateConfig       `json:"update_config"`
	Reports         []MonthlyReport    `json:"reports"`
	ActiveReportID  string             `json:"active_report_id"`
}

// KegiatanSummary menyimpan hasil hitung satu baris kegiatan.
type KegiatanSummary struct {
	Kode          string  `json:"kode"`
	KualRealisasi float64 `json:"kual_realisasi"`
	NilaiCapaian  float64 `json:"nilai_capaian"`
	TargetZero    bool    `json:"target_zero"`
}

// IndikatorSummary menyimpan subtotal satu indikator kinerja.
type IndikatorSummary struct {
	Kode     string            `json:"kode"`
	Nama     string            `json:"nama"`
	Subtotal float64           `json:"subtotal"`
	Kegiatan []KegiatanSummary `json:"kegiatan"`
}

// ReportSummary menyimpan ringkasan hasil hitung laporan bulanan.
type ReportSummary struct {
	ReportID        string             `json:"report_id"`
	Indikator       []IndikatorSummary `json:"indikator"`
	NilaiAkhir      float64            `json:"nilai_akhir"`
	Predikat        string             `json:"predikat"`
	PredikatBersih  string             `json:"predikat_bersih"`
	JumlahIndikator int                `json:"jumlah_indikator"`
	JumlahKegiatan  int                `json:"jumlah_kegiatan"`
	HasWarning      bool               `json:"has_warning"`
}

// AIUpdateRealisasi memperbarui realisasi (dan opsional AK/target) satu kegiatan.
type AIUpdateRealisasi struct {
	Kode        string   `json:"kode"`
	Uraian      string   `json:"uraian,omitempty"`
	Realisasi   *float64 `json:"realisasi,omitempty"`
	AKRealisasi *float64 `json:"ak_realisasi,omitempty"`
	Target      *float64 `json:"target,omitempty"`
	Satuan      *string  `json:"satuan,omitempty"`
}

// AIUbahKegiatan mengubah definisi kegiatan yang sudah ada.
type AIUbahKegiatan struct {
	Kode     string   `json:"kode"`
	Uraian   *string  `json:"uraian,omitempty"`
	Target   *float64 `json:"target,omitempty"`
	Satuan   *string  `json:"satuan,omitempty"`
	AKTarget *float64 `json:"ak_target,omitempty"`
	Mutu     *float64 `json:"mutu_target,omitempty"`
}

// AITambahKegiatan menambahkan kegiatan baru ke sebuah indikator.
type AITambahKegiatan struct {
	IndikatorKode string   `json:"indikator_kode"`
	Kode          string   `json:"kode,omitempty"`
	Uraian        string   `json:"uraian"`
	Target        float64  `json:"target"`
	Satuan        string   `json:"satuan"`
	AKTarget      float64  `json:"ak_target,omitempty"`
	MutuTarget    *float64 `json:"mutu_target,omitempty"`
	Realisasi     float64  `json:"realisasi,omitempty"`
	AKRealisasi   float64  `json:"ak_realisasi,omitempty"`
}

// AITambahIndikator menambahkan indikator kinerja baru.
type AITambahIndikator struct {
	Kode              string   `json:"kode,omitempty"`
	Nama              string   `json:"nama"`
	SasaranKegiatan   string   `json:"sasaran_kegiatan,omitempty"`
	PKTargetMutu      *float64 `json:"pk_target_mutu,omitempty"`
	PKTargetKuantitas float64  `json:"pk_target_kuantitas,omitempty"`
	PKSatuan          string   `json:"pk_satuan,omitempty"`
}

// AIUbahIndikator mengubah indikator kinerja yang sudah ada.
type AIUbahIndikator struct {
	Kode              string   `json:"kode"`
	Nama              *string  `json:"nama,omitempty"`
	SasaranKegiatan   *string  `json:"sasaran_kegiatan,omitempty"`
	PKTargetMutu      *float64 `json:"pk_target_mutu,omitempty"`
	PKTargetKuantitas *float64 `json:"pk_target_kuantitas,omitempty"`
	PKSatuan          *string  `json:"pk_satuan,omitempty"`
}

// AIUpdateProfil mengubah sebagian field profil pegawai / pejabat penilai.
type AIUpdateProfil struct {
	Nama             *string `json:"nama,omitempty"`
	NIP              *string `json:"nip,omitempty"`
	PangkatGol       *string `json:"pangkat_gol,omitempty"`
	Jabatan          *string `json:"jabatan,omitempty"`
	UnitKerja        *string `json:"unit_kerja,omitempty"`
	UnitKerjaSingkat *string `json:"unit_kerja_singkat,omitempty"`
	Kota             *string `json:"kota,omitempty"`
	PejabatNama      *string `json:"pejabat_nama,omitempty"`
	PejabatNIP       *string `json:"pejabat_nip,omitempty"`
	AtasanNama       *string `json:"atasan_nama,omitempty"`
	AtasanNIP        *string `json:"atasan_nip,omitempty"`
}

// AIPayload adalah skema perintah JSON yang dikembalikan oleh AI dari Prompt Master.
type AIPayload struct {
	Bulan           *int                `json:"bulan,omitempty"`
	Tahun           *int                `json:"tahun,omitempty"`
	TanggalTTD      *string             `json:"tanggal_ttd,omitempty"`
	TanggalPK       *string             `json:"tanggal_pk,omitempty"`
	SimpanKeMaster  *bool               `json:"simpan_ke_master,omitempty"`
	UpdateRealisasi []AIUpdateRealisasi `json:"update_realisasi,omitempty"`
	UbahKegiatan    []AIUbahKegiatan    `json:"ubah_kegiatan,omitempty"`
	TambahKegiatan  []AITambahKegiatan  `json:"tambah_kegiatan,omitempty"`
	HapusKegiatan   []string            `json:"hapus_kegiatan,omitempty"`
	TambahIndikator []AITambahIndikator `json:"tambah_indikator,omitempty"`
	UbahIndikator   []AIUbahIndikator   `json:"ubah_indikator,omitempty"`
	HapusIndikator  []string            `json:"hapus_indikator,omitempty"`
	UpdateProfil    *AIUpdateProfil     `json:"update_profil,omitempty"`
	CatatanAI       string              `json:"catatan_ai,omitempty"`
}

// AIPreviewResult berisi hasil pratinjau diff dan kalkulasi sebelum diterapkan.
type AIPreviewResult struct {
	ExtractedJSON  string        `json:"extracted_json"`
	Payload        AIPayload     `json:"payload"`
	Changes        []string      `json:"changes"`
	Warnings       []string      `json:"warnings"`
	BeforeSummary  ReportSummary `json:"before_summary"`
	AfterSummary   ReportSummary `json:"after_summary"`
	ResultReport   MonthlyReport `json:"result_report"`
	SimpanKeMaster bool          `json:"simpan_ke_master"`
}
