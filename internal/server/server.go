package server

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"pkp-generator/internal/calc"
	"pkp-generator/internal/excel"
	"pkp-generator/internal/model"
	"pkp-generator/internal/prompt"
	"pkp-generator/internal/standards"
	"pkp-generator/internal/store"
	"pkp-generator/internal/updater"
	"pkp-generator/web"
)

// Server membungkus HTTP handler dan akses store untuk aplikasi desktop.
type Server struct {
	store      *store.Store
	mux        *http.ServeMux
	onShutdown func()
}

// New membangun instance Server baru.
func New(st *store.Store, onShutdown func()) *Server {
	s := &Server{
		store:      st,
		mux:        http.NewServeMux(),
		onShutdown: onShutdown,
	}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler {
	return s.mux
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /api/health", s.handleHealth)
	s.mux.HandleFunc("GET /api/state", s.handleGetState)
	s.mux.HandleFunc("POST /api/profiles", s.handleCreateProfile)
	s.mux.HandleFunc("POST /api/profiles/active", s.handleSwitchProfile)
	s.mux.HandleFunc("POST /api/profiles/{id}/duplicate", s.handleDuplicateProfile)
	s.mux.HandleFunc("DELETE /api/profiles/{id}", s.handleDeleteProfile)
	s.mux.HandleFunc("PUT /api/profile", s.handleUpdateProfile)
	s.mux.HandleFunc("PUT /api/master", s.handleUpdateMaster)
	s.mux.HandleFunc("PUT /api/print-config", s.handleUpdatePrintConfig)
	s.mux.HandleFunc("PUT /api/update-config", s.handleUpdateUpdateConfig)
	s.mux.HandleFunc("GET /api/update/check", s.handleCheckUpdate)
	s.mux.HandleFunc("POST /api/update/apply", s.handleApplyUpdate)
	s.mux.HandleFunc("POST /api/sync", s.handleSync)
	s.mux.HandleFunc("GET /api/standards/preview", s.handleStandardsPreview)
	s.mux.HandleFunc("POST /api/standards/normalize", s.handleStandardsNormalize)
	s.mux.HandleFunc("POST /api/reports", s.handleCreateReport)
	s.mux.HandleFunc("POST /api/reports/active", s.handleSetActiveReport)
	s.mux.HandleFunc("PUT /api/reports/{id}", s.handleUpdateReport)
	s.mux.HandleFunc("DELETE /api/reports/{id}", s.handleDeleteReport)
	s.mux.HandleFunc("GET /api/reports/{id}/excel", s.handleDownloadExcel)
	s.mux.HandleFunc("POST /api/reports/{id}/save-excel", s.handleSaveExcel)
	s.mux.HandleFunc("POST /api/prompt-master", s.handlePromptMaster)
	s.mux.HandleFunc("PUT /api/prompt-config", s.handleUpdatePromptConfig)
	s.mux.HandleFunc("POST /api/ai/preview", s.handleAIPreview)
	s.mux.HandleFunc("POST /api/ai/apply", s.handleAIApply)
	s.mux.HandleFunc("POST /api/ai/direct", s.handleAIDirect)
	s.mux.HandleFunc("GET /api/backups", s.handleListBackups)
	s.mux.HandleFunc("POST /api/backups", s.handleCreateBackup)
	s.mux.HandleFunc("POST /api/backups/{id}/restore", s.handleRestoreBackupByID)
	s.mux.HandleFunc("GET /api/backups/{id}/download", s.handleDownloadBackupByID)
	s.mux.HandleFunc("DELETE /api/backups/{id}", s.handleDeleteBackup)
	s.mux.HandleFunc("GET /api/backup", s.handleBackup)
	s.mux.HandleFunc("POST /api/restore", s.handleRestore)
	s.mux.HandleFunc("POST /api/shutdown", s.handleShutdown)

	staticFS, err := fs.Sub(web.StaticFS, "static")
	if err == nil {
		fileServer := http.FileServer(http.FS(staticFS))
		s.mux.Handle("GET /", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			ext := strings.ToLower(filepath.Ext(r.URL.Path))
			switch ext {
			case "", ".html", ".js", ".css", ".webmanifest":
				w.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
				w.Header().Set("Pragma", "no-cache")
				w.Header().Set("Expires", "0")
			case ".ico", ".png", ".svg":
				w.Header().Set("Cache-Control", "no-cache")
			}
			fileServer.ServeHTTP(w, r)
		}))
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func decodeJSON(r *http.Request, dst any) error {
	defer r.Body.Close()
	dec := json.NewDecoder(r.Body)
	return dec.Decode(dst)
}

func (s *Server) buildStatePayload() map[string]any {
	data := s.store.Snapshot()
	summaries := make(map[string]model.ReportSummary, len(data.Reports))
	for _, rep := range data.Reports {
		summaries[rep.ID] = calc.EvaluateReport(rep)
	}
	return map[string]any{
		"app_version":         updater.CurrentVersion,
		"data":                data,
		"summaries":           summaries,
		"profile_summaries":   s.store.ProfileSummaries(),
		"data_path":           s.store.DataPath(),
		"output_dir":          s.store.OutputDir(),
		"backup_dir":          s.store.BackupDir(),
		"vault_dir":           s.store.VaultDir(),
		"restored_from_vault": s.store.RestoredFromVault(),
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{
		"app":     "pkp-generator",
		"version": updater.CurrentVersion,
		"status":  "ok",
	})
}

func (s *Server) handleGetState(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.buildStatePayload())
}

func (s *Server) handleUpdateProfile(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Profile        model.PegawaiProfile `json:"profile"`
		PejabatPenilai model.PejabatInfo    `json:"pejabat_penilai"`
		AtasanPenilai  model.PejabatInfo    `json:"atasan_penilai"`
		SKHeader       model.SKHeader       `json:"sk_header"`
		SyncActive     bool                 `json:"sync_active"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "Format data profil tidak valid: "+err.Error())
		return
	}
	if err := s.store.UpdateProfile(req.Profile, req.PejabatPenilai, req.AtasanPenilai, req.SKHeader, req.SyncActive); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.buildStatePayload())
}

func (s *Server) handleUpdateMaster(w http.ResponseWriter, r *http.Request) {
	var req struct {
		MasterIndikator []model.Indikator `json:"master_indikator"`
		ApplyToActive   bool              `json:"apply_to_active"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "Format data master tidak valid: "+err.Error())
		return
	}
	if err := s.store.UpdateMaster(req.MasterIndikator, req.ApplyToActive); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.buildStatePayload())
}

func (s *Server) handleCreateReport(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Tahun         int    `json:"tahun"`
		Bulan         int    `json:"bulan"`
		CloneFromID   string `json:"clone_from_id"`
		CopyRealisasi bool   `json:"copy_realisasi"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "Format permintaan tidak valid: "+err.Error())
		return
	}
	rep, err := s.store.CreateReport(req.Tahun, req.Bulan, req.CloneFromID, req.CopyRealisasi)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	payload := s.buildStatePayload()
	payload["created_id"] = rep.ID
	writeJSON(w, http.StatusCreated, payload)
}

func (s *Server) handleSetActiveReport(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.store.SetActiveReport(req.ID); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.buildStatePayload())
}

func (s *Server) handleUpdateReport(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req struct {
		Report           model.MonthlyReport `json:"report"`
		AlsoUpdateMaster bool                `json:"also_update_master"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "Format data laporan tidak valid: "+err.Error())
		return
	}
	if req.Report.ID == "" {
		req.Report.ID = id
	}
	saved, err := s.store.SaveReport(req.Report, req.AlsoUpdateMaster)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	payload := s.buildStatePayload()
	payload["saved_id"] = saved.ID
	writeJSON(w, http.StatusOK, payload)
}

func (s *Server) handleDeleteReport(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.store.DeleteReport(id); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.buildStatePayload())
}

func (s *Server) handlePromptMaster(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ReportID string `json:"report_id"`
		UserNote string `json:"user_note"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	data := s.store.Snapshot()
	if req.ReportID == "" {
		req.ReportID = data.ActiveReportID
	}
	rep, ok := s.store.GetReport(req.ReportID)
	if !ok {
		writeErr(w, http.StatusNotFound, "Laporan tidak ditemukan")
		return
	}
	promptText := prompt.BuildPromptMaster(data, rep, req.UserNote)
	writeJSON(w, http.StatusOK, map[string]string{
		"prompt":    promptText,
		"report_id": rep.ID,
	})
}

func (s *Server) handleUpdatePromptConfig(w http.ResponseWriter, r *http.Request) {
	var cfg model.PromptConfig
	if err := decodeJSON(r, &cfg); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.store.UpdatePromptConfig(cfg); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.buildStatePayload())
}

func (s *Server) handleAIPreview(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ReportID    string `json:"report_id"`
		RawAIOutput string `json:"raw_ai_output"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.ReportID == "" {
		req.ReportID = s.store.Snapshot().ActiveReportID
	}
	rep, ok := s.store.GetReport(req.ReportID)
	if !ok {
		writeErr(w, http.StatusNotFound, "Laporan aktif tidak ditemukan")
		return
	}
	prev, err := prompt.PreviewAIResponse(rep, req.RawAIOutput)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, prev)
}

func (s *Server) handleAIApply(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ReportID         string `json:"report_id"`
		RawAIOutput      string `json:"raw_ai_output"`
		AlsoUpdateMaster *bool  `json:"also_update_master"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.ReportID == "" {
		req.ReportID = s.store.Snapshot().ActiveReportID
	}
	rep, ok := s.store.GetReport(req.ReportID)
	if !ok {
		writeErr(w, http.StatusNotFound, "Laporan aktif tidak ditemukan")
		return
	}
	prev, err := prompt.PreviewAIResponse(rep, req.RawAIOutput)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	saveMaster := prev.SimpanKeMaster
	if req.AlsoUpdateMaster != nil {
		saveMaster = *req.AlsoUpdateMaster
	}

	// Pertahankan ID laporan lama bila periode berubah sehingga membuat/memperbarui target periode dengan rapi
	targetRep := prev.ResultReport
	if targetRep.ID != rep.ID {
		// Jika laporan periode tujuan sudah ada, timpa isinya; jika belum, buat entry baru agar riwayat lama aman
		if _, exists := s.store.GetReport(targetRep.ID); !exists {
			if _, err := s.store.SaveReport(targetRep, saveMaster); err != nil {
				writeErr(w, http.StatusInternalServerError, err.Error())
				return
			}
			payload := s.buildStatePayload()
			payload["applied_id"] = targetRep.ID
			payload["changes"] = prev.Changes
			payload["warnings"] = prev.Warnings
			writeJSON(w, http.StatusOK, payload)
			return
		}
	}

	saved, err := s.store.SaveReport(targetRep, saveMaster)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	payload := s.buildStatePayload()
	payload["applied_id"] = saved.ID
	payload["changes"] = prev.Changes
	payload["warnings"] = prev.Warnings
	writeJSON(w, http.StatusOK, payload)
}

func (s *Server) handleAIDirect(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ReportID string `json:"report_id"`
		UserNote string `json:"user_note"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	data := s.store.Snapshot()
	if req.ReportID == "" {
		req.ReportID = data.ActiveReportID
	}
	rep, ok := s.store.GetReport(req.ReportID)
	if !ok {
		writeErr(w, http.StatusNotFound, "Laporan tidak ditemukan")
		return
	}
	promptText := prompt.BuildPromptMaster(data, rep, req.UserNote)
	rawResp, err := prompt.CallDirectAI(r.Context(), data.PromptConfig, promptText)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	prev, err := prompt.PreviewAIResponse(rep, rawResp)
	if err != nil {
		writeJSON(w, http.StatusOK, map[string]any{
			"raw_response": rawResp,
			"parse_error":  err.Error(),
		})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"raw_response": rawResp,
		"preview":      prev,
	})
}

func (s *Server) handleUpdatePrintConfig(w http.ResponseWriter, r *http.Request) {
	var cfg model.PrintConfig
	if err := decodeJSON(r, &cfg); err != nil {
		writeErr(w, http.StatusBadRequest, "Format pengaturan kertas tidak valid: "+err.Error())
		return
	}
	if err := s.store.UpdatePrintConfig(cfg); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.buildStatePayload())
}

func (s *Server) handleUpdateUpdateConfig(w http.ResponseWriter, r *http.Request) {
	var cfg model.UpdateConfig
	if err := decodeJSON(r, &cfg); err != nil {
		writeErr(w, http.StatusBadRequest, "Format pengaturan pembaruan tidak valid: "+err.Error())
		return
	}
	if err := s.store.UpdateUpdateConfig(cfg); err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.buildStatePayload())
}

func (s *Server) handleCheckUpdate(w http.ResponseWriter, r *http.Request) {
	data := s.store.Snapshot()
	res, err := updater.CheckUpdate(r.Context(), data.UpdateConfig)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	_ = s.store.MarkUpdateChecked(res.CheckedAt)
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) handleApplyUpdate(w http.ResponseWriter, r *http.Request) {
	data := s.store.Snapshot()
	checkRes, err := updater.CheckUpdate(r.Context(), data.UpdateConfig)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	_ = s.store.MarkUpdateChecked(checkRes.CheckedAt)
	if checkRes.DownloadURL == "" {
		writeErr(w, http.StatusBadRequest, "version.json tidak mencantumkan URL unduhan executable.")
		return
	}
	manifest := model.UpdateManifest{
		Version:     checkRes.LatestVersion,
		ReleasedAt:  checkRes.ReleasedAt,
		DownloadURL: checkRes.DownloadURL,
		SHA256:      checkRes.SHA256,
		SetupURL:    checkRes.SetupURL,
		SetupSHA256: checkRes.SetupSHA256,
		Changelog:   checkRes.Changelog,
	}
	msg, err := updater.ApplyUpdate(r.Context(), manifest, s.store.OutputDir(), s.onShutdown)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"status":  "updated",
		"version": manifest.Version,
		"message": msg,
	})
}

func (s *Server) handleSync(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Scope                 string `json:"scope"`
		IncludeMasterKegiatan bool   `json:"include_master_kegiatan"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "Format permintaan sinkronisasi tidak valid: "+err.Error())
		return
	}
	count, err := s.store.SyncMasterAndProfileToReports(req.Scope, req.IncludeMasterKegiatan)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	payload := s.buildStatePayload()
	payload["synced_count"] = count
	writeJSON(w, http.StatusOK, payload)
}

func (s *Server) handleStandardsPreview(w http.ResponseWriter, r *http.Request) {
	data := s.store.Snapshot()
	id := r.URL.Query().Get("report_id")
	if id == "" {
		id = data.ActiveReportID
	}
	rep, ok := s.store.GetReport(id)
	if !ok {
		writeErr(w, http.StatusNotFound, "Laporan tidak ditemukan")
		return
	}
	changes := standards.BuildPreviewDiff(rep)
	writeJSON(w, http.StatusOK, map[string]any{
		"report_id": rep.ID,
		"changes":   changes,
	})
}

func (s *Server) handleStandardsNormalize(w http.ResponseWriter, r *http.Request) {
	count, err := s.store.NormalizeAllToStandards()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	payload := s.buildStatePayload()
	payload["normalized_count"] = count
	writeJSON(w, http.StatusOK, payload)
}

func (s *Server) handleDownloadExcel(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	rep, ok := s.store.GetReport(id)
	if !ok {
		writeErr(w, http.StatusNotFound, "Laporan tidak ditemukan")
		return
	}
	printCfg := s.store.Snapshot().PrintConfig
	raw, err := excel.GenerateBytes(rep, printCfg)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "Gagal membuat Excel: "+err.Error())
		return
	}
	filename := excel.DefaultFilename(rep)
	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(raw)
}

func (s *Server) handleSaveExcel(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	rep, ok := s.store.GetReport(id)
	if !ok {
		writeErr(w, http.StatusNotFound, "Laporan tidak ditemukan")
		return
	}
	printCfg := s.store.Snapshot().PrintConfig
	raw, err := excel.GenerateBytes(rep, printCfg)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "Gagal membuat Excel: "+err.Error())
		return
	}
	dir := s.store.OutputDir()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		writeErr(w, http.StatusInternalServerError, "Gagal membuat folder output: "+err.Error())
		return
	}
	filename := excel.DefaultFilename(rep)
	fullPath := filepath.Join(dir, filename)
	if err := os.WriteFile(fullPath, raw, 0o644); err != nil {
		writeErr(w, http.StatusInternalServerError, "Gagal menyimpan file Excel: "+err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{
		"filename": filename,
		"path":     fullPath,
	})
}

func (s *Server) handleCreateProfile(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Profile            model.PegawaiProfile `json:"profile"`
		PejabatPenilai     model.PejabatInfo    `json:"pejabat_penilai"`
		AtasanPenilai      model.PejabatInfo    `json:"atasan_penilai"`
		CloneFromProfileID string               `json:"clone_from_profile_id"`
		Tahun              int                  `json:"tahun"`
		Bulan              int                  `json:"bulan"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, "Format data profil baru tidak valid: "+err.Error())
		return
	}
	ws, err := s.store.CreateProfile(req.Profile, req.PejabatPenilai, req.AtasanPenilai, req.CloneFromProfileID, req.Tahun, req.Bulan)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	payload := s.buildStatePayload()
	payload["created_profile_id"] = ws.ID
	writeJSON(w, http.StatusCreated, payload)
}

func (s *Server) handleSwitchProfile(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ID string `json:"id"`
	}
	if err := decodeJSON(r, &req); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := s.store.SwitchProfile(req.ID); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.buildStatePayload())
}

func (s *Server) handleDuplicateProfile(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req struct {
		Nama       string `json:"nama"`
		NIP        string `json:"nip"`
		PangkatGol string `json:"pangkat_gol"`
		Jabatan    string `json:"jabatan"`
	}
	_ = decodeJSON(r, &req)
	ws, err := s.store.DuplicateProfile(id, req.Nama, req.NIP, req.PangkatGol, req.Jabatan)
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	payload := s.buildStatePayload()
	payload["created_profile_id"] = ws.ID
	writeJSON(w, http.StatusCreated, payload)
}

func (s *Server) handleDeleteProfile(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.store.DeleteProfile(id); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, s.buildStatePayload())
}

func (s *Server) handleListBackups(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.ListBackups()
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"backups":    list,
		"backup_dir": s.store.BackupDir(),
		"vault_dir":  s.store.VaultDir(),
	})
}

func (s *Server) handleCreateBackup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Kind   string `json:"kind"`
		Period string `json:"period"`
		Note   string `json:"note"`
	}
	_ = decodeJSON(r, &req)
	if strings.TrimSpace(req.Kind) == "" {
		req.Kind = "monthly"
	}
	meta, err := s.store.CreateBackup(req.Kind, req.Period, req.Note)
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	list, _ := s.store.ListBackups()
	writeJSON(w, http.StatusCreated, map[string]any{
		"created":    meta,
		"backups":    list,
		"backup_dir": s.store.BackupDir(),
		"vault_dir":  s.store.VaultDir(),
	})
}

func (s *Server) handleRestoreBackupByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.store.RestoreBackupByID(id); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	list, _ := s.store.ListBackups()
	payload := s.buildStatePayload()
	payload["backups"] = list
	writeJSON(w, http.StatusOK, payload)
}

func (s *Server) handleDownloadBackupByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	raw, filename, err := s.store.ReadBackupBytes(id)
	if err != nil {
		writeErr(w, http.StatusNotFound, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(raw)
}

func (s *Server) handleDeleteBackup(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if err := s.store.DeleteBackup(id); err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	list, _ := s.store.ListBackups()
	writeJSON(w, http.StatusOK, map[string]any{
		"backups": list,
	})
}

func (s *Server) handleBackup(w http.ResponseWriter, r *http.Request) {
	raw, filename, err := s.store.BuildBackupEnvelopeBytes("Unduhan backup manual seluruh profil & laporan")
	if err != nil {
		writeErr(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(raw)
}

func (s *Server) handleRestore(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(r.Body, 50<<20))
	if err != nil {
		writeErr(w, http.StatusBadRequest, "Gagal membaca file backup: "+err.Error())
		return
	}
	if err := s.store.RestoreFromBytes(raw); err != nil {
		writeErr(w, http.StatusBadRequest, "Format backup JSON tidak valid: "+err.Error())
		return
	}
	list, _ := s.store.ListBackups()
	payload := s.buildStatePayload()
	payload["backups"] = list
	writeJSON(w, http.StatusOK, payload)
}

func (s *Server) handleShutdown(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "shutting_down"})
	if s.onShutdown != nil {
		go func() {
			// Beri waktu respons HTTP terkirim
			s.onShutdown()
		}()
	}
}

// Sanity helper exported for tests if needed.
func IsXLSXContentType(ct string) bool {
	return strings.Contains(ct, "spreadsheetml.sheet")
}
