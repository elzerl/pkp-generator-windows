package standards

import (
	"testing"

	"pkp-generator/internal/model"
)

func TestFormatPersonNameEYD(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"HERDIANSAH, S.H.", "Herdiansah, S.H."},
		{"SUKADI, S.H., M.H.", "Sukadi, S.H., M.H."},
		{"budi santoso, SH, MH", "Budi Santoso, S.H., M.H."},
		{"DR. H. AHMAD BIN ALI, S.KOM, M.SI", "Dr. H. Ahmad bin Ali, S.Kom., M.Si."},
		{"dr. SITI AMINAH, S.Pd", "dr. Siti Aminah, S.Pd."},
		{"Albait Asfahani Ismail", "Albait Asfahani Ismail"},
	}
	for _, tc := range cases {
		if got := FormatPersonNameEYD(tc.in); got != tc.want {
			t.Errorf("FormatPersonNameEYD(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestFormatNIPBKN(t *testing.T) {
	if got := FormatNIPBKN("19910511 2025 06 1005", false); got != "199105112025061005" {
		t.Fatalf("got %q", got)
	}
	if got := FormatNIPBKN("NIP.198405252012121010", true); got != "NIP 198405252012121010" {
		t.Fatalf("got %q", got)
	}
	if got := FormatNIPBKN("19800525 200704 1 001", true); got != "NIP 198005252007041001" {
		t.Fatalf("got %q", got)
	}
}

func TestFormatPangkatBKN(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"Pengatur  (II/c)", "Pengatur, II/c"},
		{"Penata Muda Tingkat I (III/B)", "Penata Muda Tingkat I, III/b"},
		{"Pembina, IV/a", "Pembina, IV/a"},
	}
	for _, tc := range cases {
		if got := FormatPangkatBKN(tc.in); got != tc.want {
			t.Errorf("FormatPangkatBKN(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestFormatTitleEYDAndKBBI(t *testing.T) {
	in := "PELAKSANAAN PEMERIKSAAN DAN PENELAAH KELENGKAPAN BERKAS PERMOHONAN IJIN PENYITAAN, PENGGELEDAHAN DAN PERPANJANGAN PENAHANAN"
	want := "Pelaksanaan Pemeriksaan dan Penelaahan Kelengkapan Berkas Permohonan Izin Penyitaan, Penggeledahan dan Perpanjangan Penahanan"
	if got := FormatTitleEYD(in); got != want {
		t.Fatalf("got:\n%s\nwant:\n%s", got, want)
	}

	if got := FormatTitleEYD("pengadilan negeri pagar alam kelas ii"); got != "Pengadilan Negeri Pagar Alam Kelas II" {
		t.Fatalf("unexpected unit title: %q", got)
	}
	if got := FormatSentenceKBBI("menerima berkas perkara diatas meja melalui ptsp dan sipp"); got != "Menerima berkas perkara di atas meja melalui PTSP dan SIPP" {
		t.Fatalf("unexpected sentence: %q", got)
	}
}

func TestNormalizeReportAndDiff(t *testing.T) {
	raw := model.MonthlyReport{
		Pegawai: model.PegawaiProfile{
			Nama:       "Albait Asfahani Ismail",
			NIP:        "19910511 2025 06 1005",
			PangkatGol: "Pengatur  (II/c)",
			Jabatan:    "dokumentalis hukum",
			UnitKerja:  "pengadilan negeri pagar alam kelas ii",
		},
		PejabatPenilai: model.PejabatInfo{
			Nama: "HERDIANSAH, S.H.",
			NIP:  "198405252012121010",
		},
		Indikator: []model.Indikator{
			{
				Kode: "IND-1",
				Nama: "Pelaksanaan Pemeriksaan dan Penelaah Kelengkapan Ijin Penyitaan",
				Kegiatan: []model.Kegiatan{
					{Kode: "K1", Uraian: "mempelajari permohonan ijin di ptsp", Satuan: "Surat"},
				},
			},
		},
	}

	diff := BuildPreviewDiff(raw)
	if len(diff) < 6 {
		t.Fatalf("expected multiple diff items, got %+v", diff)
	}
	norm := NormalizeReport(raw)
	if norm.PejabatPenilai.Nama != "Herdiansah, S.H." {
		t.Fatalf("unexpected pejabat: %q", norm.PejabatPenilai.Nama)
	}
	if norm.Pegawai.NIP != "199105112025061005" {
		t.Fatalf("unexpected NIP: %q", norm.Pegawai.NIP)
	}
	if norm.Pegawai.PangkatGol != "Pengatur, II/c" {
		t.Fatalf("unexpected pangkat: %q", norm.Pegawai.PangkatGol)
	}
	if norm.Indikator[0].Kegiatan[0].Satuan != "surat" {
		t.Fatalf("unexpected satuan: %q", norm.Indikator[0].Kegiatan[0].Satuan)
	}
}
