package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/xuri/excelize/v2"

	"pkp-generator/internal/store"
)

func TestServerEndToEndFlow(t *testing.T) {
	dir := t.TempDir()
	st, err := store.Open(dir)
	if err != nil {
		t.Fatalf("store.Open failed: %v", err)
	}
	srv := New(st, nil)
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	// 1. Health check
	resp, err := http.Get(ts.URL + "/api/health")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("health check failed: %v / %v", resp, err)
	}
	var health map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	if health["version"] != "1.1.0" {
		t.Fatalf("expected version 1.1.0, got %q", health["version"])
	}

	// 2. State returns Desember 2026 score 97.5 & default print_config folio
	resp, err = http.Get(ts.URL + "/api/state")
	if err != nil {
		t.Fatalf("GET /api/state failed: %v", err)
	}
	var state struct {
		AppVersion string `json:"app_version"`
		Data       struct {
			PrintConfig struct {
				PaperSize string `json:"paper_size"`
			} `json:"print_config"`
		} `json:"data"`
		Summaries map[string]struct {
			NilaiAkhir float64 `json:"nilai_akhir"`
			Predikat   string  `json:"predikat"`
		} `json:"summaries"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&state)
	resp.Body.Close()
	if state.Summaries["2026-12"].NilaiAkhir != 97.5 || state.Summaries["2026-12"].Predikat != "(Sangat Baik)" {
		t.Fatalf("unexpected summary: %+v", state.Summaries["2026-12"])
	}
	if state.Data.PrintConfig.PaperSize != "folio" {
		t.Fatalf("expected default paper_size folio, got %q", state.Data.PrintConfig.PaperSize)
	}

	// 3. Prompt Master generation
	reqBody := `{"report_id":"2026-12","user_note":"Januari 2027: K1=5, K2=10"}`
	resp, err = http.Post(ts.URL+"/api/prompt-master", "application/json", strings.NewReader(reqBody))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("POST /api/prompt-master failed: %v / %v", resp, err)
	}
	var pm map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&pm)
	resp.Body.Close()
	if !strings.Contains(pm["prompt"], "K1") || !strings.Contains(pm["prompt"], "Januari 2027: K1=5, K2=10") {
		t.Fatalf("prompt missing expected content")
	}

	// 4. AI Apply creates/updates report 2027-01 without overwriting 2026-12
	aiPayload := map[string]any{
		"report_id":     "2026-12",
		"raw_ai_output": "```json\n{\"bulan\":1,\"tahun\":2027,\"update_realisasi\":[{\"kode\":\"K1\",\"realisasi\":5},{\"kode\":\"K2\",\"realisasi\":10}]}\n```",
	}
	buf, _ := json.Marshal(aiPayload)
	resp, err = http.Post(ts.URL+"/api/ai/apply", "application/json", bytes.NewReader(buf))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("POST /api/ai/apply failed: %v / %v", resp, err)
	}
	resp.Body.Close()

	// 5. Switch persistent PrintConfig to A4 via PUT /api/print-config and verify persistence across re-open
	req, _ := http.NewRequest(http.MethodPut, ts.URL+"/api/print-config", strings.NewReader(`{"paper_size":"a4","orientation":"landscape","fit_mode":"fit_one_page"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err = http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("PUT /api/print-config failed: %v / %v", resp, err)
	}
	resp.Body.Close()

	st2, err := store.Open(dir)
	if err != nil || st2.Snapshot().PrintConfig.PaperSize != "a4" {
		t.Fatalf("expected persisted paper_size=a4 after reopen, got %+v err=%v", st2.Snapshot().PrintConfig, err)
	}

	// 6. Download Excel for 2027-01 and verify A4 paperSize=9 inside XLSX
	resp, err = http.Get(ts.URL + "/api/reports/2027-01/excel")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("GET /api/reports/2027-01/excel failed: %v / %v", resp, err)
	}
	ct := resp.Header.Get("Content-Type")
	f, err := excelize.OpenReader(resp.Body)
	resp.Body.Close()
	if !IsXLSXContentType(ct) || err != nil {
		t.Fatalf("unexpected content-type %q or open err: %v", ct, err)
	}
	layout, _ := f.GetPageLayout("PCKA.SDMA")
	_ = f.Close()
	if layout.Size == nil || *layout.Size != 9 {
		t.Fatalf("expected A4 paperSize=9 in downloaded XLSX, got %v", layout.Size)
	}

	// 7. POST /api/sync syncs all reports
	resp, err = http.Post(ts.URL+"/api/sync", "application/json", strings.NewReader(`{"scope":"all","include_master_kegiatan":false}`))
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("POST /api/sync failed: %v / %v", resp, err)
	}
	var syncRes struct {
		SyncedCount int `json:"synced_count"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&syncRes)
	resp.Body.Close()
	if syncRes.SyncedCount != 2 {
		t.Fatalf("expected synced_count=2, got %d", syncRes.SyncedCount)
	}

	// Pastikan 2026-12 tetap aman ada
	if _, ok := st.GetReport("2026-12"); !ok {
		t.Fatalf("original 2026-12 report should be preserved")
	}
}
