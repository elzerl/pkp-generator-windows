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

	// 1. Health check v1.4.0
	resp, err := http.Get(ts.URL + "/api/health")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("health check failed: %v / %v", resp, err)
	}
	var health map[string]string
	_ = json.NewDecoder(resp.Body).Decode(&health)
	resp.Body.Close()
	if health["version"] != "1.4.0" {
		t.Fatalf("expected version 1.4.0, got %q", health["version"])
	}

	// 1b. Embedded icon & manifest assets return 200 OK with non-empty body
	for _, asset := range []string{"/favicon.ico", "/favicon.svg", "/icon-256.png", "/manifest.webmanifest"} {
		ar, err := http.Get(ts.URL + asset)
		if err != nil || ar.StatusCode != 200 {
			t.Fatalf("GET %s failed: %v / %v", asset, ar, err)
		}
		var abuf bytes.Buffer
		_, _ = abuf.ReadFrom(ar.Body)
		ar.Body.Close()
		if abuf.Len() == 0 {
			t.Fatalf("GET %s returned empty body", asset)
		}
	}

	// 1c. Verify no-cache header on HTML root
	hr, err := http.Get(ts.URL + "/")
	if err != nil || hr.StatusCode != 200 {
		t.Fatalf("GET / failed: %v / %v", hr, err)
	}
	cc := hr.Header.Get("Cache-Control")
	hr.Body.Close()
	if !strings.Contains(cc, "no-cache") {
		t.Fatalf("expected no-cache Cache-Control on /, got %q", cc)
	}

	// 2. State returns Desember 2026 score 97.5 & default print_config folio + kbbi_bkn + modern_navy
	resp, err = http.Get(ts.URL + "/api/state")
	if err != nil {
		t.Fatalf("GET /api/state failed: %v", err)
	}
	var state struct {
		AppVersion string `json:"app_version"`
		Data       struct {
			PrintConfig struct {
				PaperSize       string `json:"paper_size"`
				WritingStandard string `json:"writing_standard"`
				ExcelTheme      string `json:"excel_theme"`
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
	if state.Data.PrintConfig.PaperSize != "folio" || state.Data.PrintConfig.WritingStandard != "kbbi_bkn" || state.Data.PrintConfig.ExcelTheme != "modern_navy" {
		t.Fatalf("unexpected default print_config: %+v", state.Data.PrintConfig)
	}

	// 3. Inject non-standard name/rank, check /api/standards/preview, then /api/standards/normalize
	rep, _ := st.GetReport("2026-12")
	rep.PejabatPenilai.Nama = "HERDIANSAH, SH"
	rep.Pegawai.PangkatGol = "Pengatur  (II/c)"
	_, _ = st.SaveReport(rep, true)

	resp, err = http.Get(ts.URL + "/api/standards/preview")
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("GET /api/standards/preview failed: %v / %v", resp, err)
	}
	var prevRes struct {
		Changes []struct {
			Field, Before, After string
		} `json:"changes"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&prevRes)
	resp.Body.Close()
	if len(prevRes.Changes) < 2 {
		t.Fatalf("expected >=2 standard diff changes, got %+v", prevRes.Changes)
	}

	resp, err = http.Post(ts.URL+"/api/standards/normalize", "application/json", nil)
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("POST /api/standards/normalize failed: %v / %v", resp, err)
	}
	resp.Body.Close()
	afterRep, _ := st.GetReport("2026-12")
	if afterRep.PejabatPenilai.Nama != "Herdiansah, S.H." || afterRep.Pegawai.PangkatGol != "Pengatur, II/c" {
		t.Fatalf("normalize failed: pejabat=%q pangkat=%q", afterRep.PejabatPenilai.Nama, afterRep.Pegawai.PangkatGol)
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

	// 5. Switch persistent PrintConfig to A4 + kbbi_bkn + classic_bw via PUT /api/print-config
	req, _ := http.NewRequest(http.MethodPut, ts.URL+"/api/print-config", strings.NewReader(`{"paper_size":"a4","orientation":"landscape","fit_mode":"fit_one_page","writing_standard":"kbbi_bkn","excel_theme":"classic_bw"}`))
	req.Header.Set("Content-Type", "application/json")
	resp, err = http.DefaultClient.Do(req)
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("PUT /api/print-config failed: %v / %v", resp, err)
	}
	resp.Body.Close()

	st2, err := store.Open(dir)
	if err != nil || st2.Snapshot().PrintConfig.PaperSize != "a4" || st2.Snapshot().PrintConfig.WritingStandard != "kbbi_bkn" || st2.Snapshot().PrintConfig.ExcelTheme != "classic_bw" {
		t.Fatalf("expected persisted a4/kbbi_bkn/classic_bw after reopen, got %+v err=%v", st2.Snapshot().PrintConfig, err)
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
}
