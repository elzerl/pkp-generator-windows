package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"pkp-generator/internal/model"
)

func TestMigrateV2ToV3MultiProfileAndUnlockedHeight(t *testing.T) {
	dir := t.TempDir()
	// Simulasi file pkp_data.json v2 lama tanpa Profiles & dengan FitMode=fit_one_page
	legacy := DefaultAppData()
	legacy.Version = 2
	legacy.Profiles = nil
	legacy.ActiveProfileID = ""
	legacy.PrintConfig.FitMode = "fit_one_page"
	legacy.Profile.Nama = "Pegawai Lama"
	legacy.Reports[0].Pegawai.Nama = "Pegawai Lama"

	raw, err := json.MarshalIndent(legacy, "", "  ")
	if err != nil {
		t.Fatalf("marshal legacy: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "pkp_data.json"), raw, 0o600); err != nil {
		t.Fatalf("write legacy: %v", err)
	}

	st, err := Open(dir)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	snap := st.Snapshot()
	if snap.Version != 3 {
		t.Fatalf("expected migrated version 3, got %d", snap.Version)
	}
	if len(snap.Profiles) != 1 || snap.ActiveProfileID != "pegawai-1" {
		t.Fatalf("expected 1 migrated profile 'pegawai-1', got len=%d active=%q", len(snap.Profiles), snap.ActiveProfileID)
	}
	if snap.Profiles[0].Profile.Nama != "Pegawai Lama" {
		t.Fatalf("expected migrated profile name 'Pegawai Lama', got %q", snap.Profiles[0].Profile.Nama)
	}
	if snap.PrintConfig.FitMode != "fit_width" {
		t.Fatalf("expected migrated FitMode='fit_width' (unlocked height), got %q", snap.PrintConfig.FitMode)
	}
}

func TestMultiProfileIsolationAndSwitching(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(dir)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}

	// Buat profil kedua (user berbeda)
	p2, err := st.CreateProfile(
		model.PegawaiProfile{
			Nama:       "Rina Kartika, S.H.",
			NIP:        "199502022020122001",
			PangkatGol: "Penata Muda, III/a",
			Jabatan:    "Analis Perkara Peradilan",
			UnitKerja:  "Pengadilan Negeri Pagar Alam Kelas II",
			Kota:       "Pagar Alam",
		},
		model.PejabatInfo{Nama: "Herdiansah, S.H.", NIP: "198405252012121010"},
		model.PejabatInfo{Nama: "Sukadi, S.H., M.H.", NIP: "198005252007041001"},
		"blank",
		2026,
		12,
	)
	if err != nil {
		t.Fatalf("CreateProfile failed: %v", err)
	}
	if st.Snapshot().ActiveProfileID != p2.ID {
		t.Fatalf("expected new profile %q active", p2.ID)
	}

	// Ubah realisasi profil kedua
	rep2, ok := st.GetReport("2026-12")
	if !ok {
		t.Fatalf("expected report 2026-12 in profile 2")
	}
	rep2.Indikator[0].Kegiatan[0].Realisasi = 9
	if _, err := st.SaveReport(rep2, false); err != nil {
		t.Fatalf("SaveReport p2 failed: %v", err)
	}

	// Kembali ke profil 1 (Albait) dan pastikan datanya tidak berubah
	if err := st.SwitchProfile("pegawai-1"); err != nil {
		t.Fatalf("SwitchProfile failed: %v", err)
	}
	rep1, ok := st.GetReport("2026-12")
	if !ok {
		t.Fatalf("expected report 2026-12 in profile 1")
	}
	if rep1.Pegawai.Nama != "Albait Asfahani Ismail" || rep1.Indikator[0].Kegiatan[0].Realisasi != 0 {
		t.Fatalf("profile 1 corrupted: nama=%q real=%v", rep1.Pegawai.Nama, rep1.Indikator[0].Kegiatan[0].Realisasi)
	}

	// Duplikasi & hapus
	dup, err := st.DuplicateProfile(p2.ID, "Budi Santoso", "199001012015011001", "Pengatur, II/c", "Dokumentalis Hukum")
	if err != nil {
		t.Fatalf("DuplicateProfile failed: %v", err)
	}
	if len(st.ProfileSummaries()) != 3 {
		t.Fatalf("expected 3 profiles, got %d", len(st.ProfileSummaries()))
	}
	if err := st.DeleteProfile(dup.ID); err != nil {
		t.Fatalf("DeleteProfile failed: %v", err)
	}
	if len(st.ProfileSummaries()) != 2 {
		t.Fatalf("expected 2 profiles after delete, got %d", len(st.ProfileSummaries()))
	}
}

func TestMonthlyAutoBackupAndCrossFolderVaultRecovery(t *testing.T) {
	dirA := t.TempDir()
	dirB := t.TempDir()
	vault := t.TempDir()

	stA, err := OpenWithVault(dirA, vault, "1.5.0")
	if err != nil {
		t.Fatalf("OpenWithVault A failed: %v", err)
	}
	if _, err := stA.CreateProfile(
		model.PegawaiProfile{Nama: "Dewi Lestari", NIP: "199303032019032002", Jabatan: "Arsiparis"},
		model.PejabatInfo{}, model.PejabatInfo{}, "blank", 2027, 1,
	); err != nil {
		t.Fatalf("CreateProfile failed: %v", err)
	}

	backups, err := stA.ListBackups()
	if err != nil {
		t.Fatalf("ListBackups failed: %v", err)
	}
	foundJan := false
	for _, b := range backups {
		if b.Filename == "monthly_2027-01.json" && b.Kind == "monthly" {
			foundJan = true
		}
	}
	if !foundJan {
		t.Fatalf("expected monthly_2027-01.json in backups, got %+v", backups)
	}

	// Simulasi pindah folder / install ulang setelah update: dirB kosong tetapi vault sama
	stB, err := OpenWithVault(dirB, vault, "1.5.1")
	if err != nil {
		t.Fatalf("OpenWithVault B failed: %v", err)
	}
	if !stB.RestoredFromVault() {
		t.Fatalf("expected stB.RestoredFromVault() == true")
	}
	if len(stB.ProfileSummaries()) != 2 {
		t.Fatalf("expected 2 profiles restored from vault, got %d", len(stB.ProfileSummaries()))
	}
	if stB.Snapshot().Profile.Nama != "Dewi Lestari" {
		t.Fatalf("expected active profile 'Dewi Lestari' restored, got %q", stB.Snapshot().Profile.Nama)
	}
}

func TestBackupEnvelopeAndLegacyRestore(t *testing.T) {
	dir := t.TempDir()
	st, err := Open(dir)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}

	meta, err := st.CreateBackup("manual", "2026-12", "Sebelum ubah data")
	if err != nil {
		t.Fatalf("CreateBackup failed: %v", err)
	}

	// Ubah nama pegawai
	prof := st.Snapshot().Profile
	prof.Nama = "Diubah Sementara"
	if err := st.UpdateProfile(prof, st.Snapshot().PejabatPenilai, st.Snapshot().AtasanPenilai, st.Snapshot().SKHeader, true); err != nil {
		t.Fatalf("UpdateProfile failed: %v", err)
	}

	// Restore kembali dari backup ID (membuat backup pre-restore otomatis)
	if err := st.RestoreBackupByID(meta.ID); err != nil {
		t.Fatalf("RestoreBackupByID failed: %v", err)
	}
	if got := st.Snapshot().Profile.Nama; got != "Albait Asfahani Ismail" {
		t.Fatalf("expected restored name 'Albait Asfahani Ismail', got %q", got)
	}

	// Pastikan backup pre-restore terbentuk & restore raw AppData legacy juga bekerja
	backups, _ := st.ListBackups()
	foundPreRestore := false
	for _, b := range backups {
		if b.Kind == "pre-restore" {
			foundPreRestore = true
		}
	}
	if !foundPreRestore {
		t.Fatalf("expected automatic pre-restore backup in %+v", backups)
	}

	legacyData := DefaultAppData()
	legacyData.Version = 2
	legacyData.Profiles = nil
	legacyData.Profile.Nama = "Restore Legacy"
	rawLegacy, _ := json.Marshal(legacyData)
	if err := st.RestoreFromBytes(rawLegacy); err != nil {
		t.Fatalf("RestoreFromBytes legacy failed: %v", err)
	}
	if got := st.Snapshot().Profile.Nama; got != "Restore Legacy" {
		t.Fatalf("expected 'Restore Legacy', got %q", got)
	}
}
