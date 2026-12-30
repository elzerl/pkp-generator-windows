package prompt

import (
	"math"
	"strings"
	"testing"

	"pkp-generator/internal/store"
)

func TestBuildPromptMasterContainsActivities(t *testing.T) {
	data := store.DefaultAppData()
	promptText := BuildPromptMaster(data, data.Reports[0], "Januari 2027: penyitaan 15")
	checks := []string{"K1", "K6", "IND-1", "IND-2", "Januari 2027: penyitaan 15", "update_realisasi", "Desember 2026"}
	for _, c := range checks {
		if !strings.Contains(promptText, c) {
			t.Errorf("Prompt Master missing expected text: %q", c)
		}
	}
}

func TestExtractJSONWithProseAndFence(t *testing.T) {
	raw := "Berikut hasil pemetaan JSON sesuai catatan Anda:\n\n```json\n{\n  \"bulan\": 1,\n  \"catatan_ai\": \"tanda kurung } di dalam string\",\n  \"update_realisasi\": [{\"kode\": \"K1\", \"realisasi\": 3}]\n}\n```\n\nSemoga membantu!"
	got, err := ExtractJSON(raw)
	if err != nil {
		t.Fatalf("ExtractJSON failed: %v", err)
	}
	if !strings.Contains(got, `"realisasi": 3`) {
		t.Fatalf("unexpected extracted JSON: %s", got)
	}
}

func TestExtractJSONBalancedWithoutFence(t *testing.T) {
	raw := "Hasil: {\"bulan\": 2, \"update_realisasi\": [{\"kode\": \"K2\", \"realisasi\": 12}]} selesai."
	got, err := ExtractJSON(raw)
	if err != nil {
		t.Fatalf("ExtractJSON failed: %v", err)
	}
	if !strings.HasPrefix(got, "{") || !strings.HasSuffix(got, "}") {
		t.Fatalf("unexpected result: %s", got)
	}
}

func TestPreviewAIResponseUpdatesAndAdds(t *testing.T) {
	data := store.DefaultAppData()
	base := data.Reports[0]

	aiOut := "```json\n" + `{
  "bulan": 1,
  "tahun": 2027,
  "simpan_ke_master": true,
  "update_realisasi": [
    {"kode": "K1", "realisasi": 5},
    {"kode": "K2", "realisasi": 10},
    {"kode": "K3", "realisasi": 12},
    {"kode": "K4", "realisasi": 10},
    {"kode": "K5", "realisasi": 1},
    {"kode": "K6", "realisasi": 120}
  ],
  "tambah_kegiatan": [
    {"indikator_kode": "IND-2", "uraian": "Mengarsipkan putusan perkara pidana", "target": 10, "satuan": "dokumen", "realisasi": 10}
  ]
}` + "\n```"

	prev, err := PreviewAIResponse(base, aiOut)
	if err != nil {
		t.Fatalf("PreviewAIResponse failed: %v", err)
	}
	if prev.ResultReport.ID != "2027-01" {
		t.Fatalf("expected report ID 2027-01, got %s", prev.ResultReport.ID)
	}
	if prev.ResultReport.TanggalTTD != "Pagar Alam, 29 Januari 2027" {
		t.Fatalf("expected auto weekday date 29 Jan 2027, got %q", prev.ResultReport.TanggalTTD)
	}
	if !prev.SimpanKeMaster {
		t.Fatalf("expected SimpanKeMaster true")
	}
	if len(prev.ResultReport.Indikator[1].Kegiatan) != 4 {
		t.Fatalf("expected 4 kegiatan in IND-2, got %d", len(prev.ResultReport.Indikator[1].Kegiatan))
	}
	if math.Abs(prev.AfterSummary.NilaiAkhir-100.0) > 1e-5 {
		t.Fatalf("expected score 100.0, got %.4f", prev.AfterSummary.NilaiAkhir)
	}
	if prev.AfterSummary.Predikat != "(Sangat Baik)" {
		t.Fatalf("expected (Sangat Baik), got %s", prev.AfterSummary.Predikat)
	}
}
