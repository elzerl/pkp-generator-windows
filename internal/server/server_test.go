package server

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"pkp-generator/internal/store"
)

func TestServerEndToEndFlow(t *testing.T) {
	st, err := store.Open(t.TempDir())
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
	resp.Body.Close()

	// 2. State returns Desember 2026 score 97.5
	resp, err = http.Get(ts.URL + "/api/state")
	if err != nil {
		t.Fatalf("GET /api/state failed: %v", err)
	}
	var state struct {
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

	// 5. Download Excel for 2027-01
	resp, err = http.Get(ts.URL + "/api/reports/2027-01/excel")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("GET /api/reports/2027-01/excel failed: %v / %v", resp, err)
	}
	ct := resp.Header.Get("Content-Type")
	resp.Body.Close()
	if !IsXLSXContentType(ct) {
		t.Fatalf("unexpected content-type: %q", ct)
	}
	// Pastikan 2026-12 tetap aman ada
	if _, ok := st.GetReport("2026-12"); !ok {
		t.Fatalf("original 2026-12 report should be preserved")
	}
}
