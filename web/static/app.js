(() => {
  const MONTHS = [
    "", "Januari", "Februari", "Maret", "April", "Mei", "Juni",
    "Juli", "Agustus", "September", "Oktober", "November", "Desember"
  ];
  const MONTHS_SHORT = ["JAN", "FEB", "MAR", "APR", "MEI", "JUN", "JUL", "AGU", "SEP", "OKT", "NOV", "DES"];

  let state = null;
  let draftReport = null;
  let draftMaster = [];
  let lastPreviewRaw = "";

  const $ = (id) => document.getElementById(id);

  function esc(str) {
    return String(str ?? "")
      .replace(/&/g, "&amp;")
      .replace(/</g, "&lt;")
      .replace(/>/g, "&gt;")
      .replace(/"/g, "&quot;");
  }

  function clone(obj) {
    return JSON.parse(JSON.stringify(obj));
  }

  function toast(msg, type = "") {
    const c = $("toast-container");
    const el = document.createElement("div");
    el.className = "toast " + type;
    el.textContent = msg;
    c.appendChild(el);
    setTimeout(() => el.remove(), 4200);
  }

  async function api(url, opts = {}) {
    const res = await fetch(url, {
      headers: { "Content-Type": "application/json" },
      ...opts,
    });
    const isJSON = (res.headers.get("content-type") || "").includes("application/json");
    if (!res.ok) {
      let msg = `HTTP ${res.status}`;
      if (isJSON) {
        const errObj = await res.json();
        msg = errObj.error || msg;
      }
      throw new Error(msg);
    }
    return isJSON ? res.json() : res;
  }

  function predikatInfo(score) {
    if (score <= 50) return { label: "(Buruk)", cls: "score-buruk" };
    if (score <= 60) return { label: "(Sedang)", cls: "score-sedang" };
    if (score <= 75) return { label: "(Cukup)", cls: "score-cukup" };
    if (score <= 90.99) return { label: "(Baik)", cls: "score-baik" };
    return { label: "(Sangat Baik)", cls: "score-sangat-baik" };
  }

  function calcLive(rep) {
    let totalSub = 0;
    let totalKeg = 0;
    const indResults = (rep.indikator || []).map((ind) => {
      let sum = 0;
      const kegs = (ind.kegiatan || []).map((k) => {
        totalKeg++;
        const target = Number(k.target) || 0;
        const real = Number(k.realisasi) || 0;
        const score = target > 0 ? (real / target) * 100 : 0;
        sum += score;
        return { score, zero: target <= 0 };
      });
      const subtotal = kegs.length > 0 ? sum / kegs.length : 0;
      totalSub += subtotal;
      return { subtotal, kegs };
    });
    const finalScore = indResults.length > 0 ? totalSub / indResults.length : 0;
    const pred = predikatInfo(finalScore);
    return { indResults, finalScore, pred, totalKeg };
  }

  function defaultTanggalTTD(kota, tahun, bulan) {
    const d = new Date(Date.UTC(tahun, bulan, 0));
    while (d.getUTCDay() === 0 || d.getUTCDay() === 6) {
      d.setUTCDate(d.getUTCDate() - 1);
    }
    return `${(kota || "Pagar Alam").trim()}, ${d.getUTCDate()} ${MONTHS[bulan]} ${tahun}`;
  }

  function defaultTanggalPK(kota, tahun) {
    const d = new Date(Date.UTC(tahun, 0, 2)); // 2 Januari (hari kerja pertama setelah Tahun Baru)
    while (d.getUTCDay() === 0 || d.getUTCDay() === 6) {
      d.setUTCDate(d.getUTCDate() + 1);
    }
    return `${(kota || "Pagar Alam").trim()}, ${d.getUTCDate()} Januari ${tahun}`;
  }

  function populateMonthSelect(sel) {
    sel.innerHTML = "";
    for (let m = 1; m <= 12; m++) {
      const opt = document.createElement("option");
      opt.value = m;
      opt.textContent = MONTHS[m];
      sel.appendChild(opt);
    }
  }

  function getActiveReport() {
    if (!state || !state.data.reports.length) return null;
    return state.data.reports.find((r) => r.id === state.data.active_report_id) || state.data.reports[0];
  }

  function applyState(newState) {
    state = newState;
    const active = getActiveReport();
    draftReport = active ? clone(active) : null;
    draftMaster = clone(state.data.master_indikator || []);
    renderAll();
  }

  function switchTab(tab) {
    document.querySelectorAll(".nav-item").forEach((b) => b.classList.toggle("active", b.dataset.tab === tab));
    document.querySelectorAll(".tab-panel").forEach((p) => p.classList.toggle("active", p.id === "tab-" + tab));

    const titles = {
      laporan: ["Laporan Bulanan", "Otomatisasi 3 sheet resmi (PCKA.SDMA, REKAP, PK) dengan rumus Excel aktif"],
      ai: ["Prompt Master AI", "Salin Prompt Master ke AI mana pun, tempel JSON hasilnya, preview diff, dan terapkan"],
      master: ["Kegiatan & Indikator", "Kelola template kegiatan tugas jabatan untuk bulan-bulan berikutnya"],
      profil: ["Profil & PK Tahunan", "Identitas pegawai, pejabat penilai, header SK, checklist PK, dan baris REKAP"],
      riwayat: ["Riwayat & Pengaturan", "Daftar laporan bulanan, aturan Prompt Master, API opsional, dan backup data"],
    };
    $("page-title").textContent = titles[tab][0];
    $("page-subtitle").textContent = titles[tab][1];

    if (tab === "ai") refreshPromptMaster();
    if (tab === "profil") refreshStandardsPreview();
    if (tab === "riwayat") loadBackupsList();
  }

  function renderAll() {
    renderProfilesUI();
    renderTopSelector();
    renderReportTab();
    renderMasterTab();
    renderProfilAndPKTab();
    renderHistoryAndSettingsTab();
    $("meta-data-path").textContent = state.data_path || "pkp_data.json";
    $("meta-output-dir").textContent = state.output_dir || "Output_Laporan";
    if ($("meta-vault-dir")) $("meta-vault-dir").textContent = state.vault_dir || "—";
    if ($("meta-backup-dir")) $("meta-backup-dir").textContent = state.backup_dir || "—";
  }

  function renderTopSelector() {
    const sel = $("report-selector");
    sel.innerHTML = "";
    state.data.reports.forEach((r) => {
      const opt = document.createElement("option");
      opt.value = r.id;
      opt.textContent = `${MONTHS[r.bulan]} ${r.tahun}`;
      if (r.id === state.data.active_report_id) opt.selected = true;
      sel.appendChild(opt);
    });
    const active = getActiveReport();
    $("sidebar-active-period").textContent = active ? `${MONTHS[active.bulan]} ${active.tahun}` : "—";
    const ver = state.app_version || "1.5.0";
    $("sidebar-version-badge").textContent = `v${ver}`;
    $("upd-current-ver").textContent = `v${ver}`;
    const pc = state.data.print_config || { paper_size: "folio", orientation: "landscape", fit_mode: "fit_width", writing_standard: "kbbi_bkn", excel_theme: "modern_navy" };
    const paperLbl = pc.paper_size === "a4" ? "A4" : "Folio (F4)";
    const orientLbl = pc.orientation === "portrait" ? "Portrait" : "Landscape";
    const fitLbl = pc.fit_mode === "fit_one_page" ? "Paksa 1 Hal." : (pc.fit_mode === "auto" ? "Skala 100%" : "Tinggi Bebas");
    const stdLbl = pc.writing_standard === "raw" ? "Input Asli" : "KBBI/EYD V & BKN";
    const themeLbl = pc.excel_theme === "classic_bw" ? "Klasik Hemat Tinta" : "Modern Navy";
    $("sidebar-paper-pill").textContent = paperLbl;
    const sumEl = $("cfg-print-summary");
    if (sumEl) sumEl.textContent = `Format aktif: ${paperLbl} • ${orientLbl} • ${fitLbl} • ${stdLbl} • ${themeLbl}`;
    const activeNama = (state.data.profile && state.data.profile.nama) || (active && active.pegawai && active.pegawai.nama) || "Pegawai";
    if ($("topbar-profile-chip")) $("topbar-profile-chip").textContent = `👤 ${activeNama}`;
  }

  let qaBannerDismissedFor = "";
  function renderCompletionAndNotifBanner() {
    if (!draftReport) return;
    let total = 0;
    let filled = 0;
    (draftReport.indikator || []).forEach((ind) => {
      (ind.kegiatan || []).forEach((k) => {
        total++;
        if ((Number(k.realisasi) || 0) > 0) filled++;
      });
    });
    const missing = total - filled;
    const pct = total > 0 ? Math.round((filled / total) * 100) : 0;
    const lbl = $("completion-label");
    if (lbl) lbl.textContent = `Kelengkapan Realisasi: ${filled}/${total} kegiatan terisi (${pct}%)`;
    const fill = $("completion-fill");
    if (fill) fill.style.width = `${pct}%`;

    const banner = $("realisasi-notif-banner");
    if (!banner) return;
    if (missing > 0 && qaBannerDismissedFor !== draftReport.id) {
      $("qa-notif-title").textContent = `Pertanyaan Pengisian Realisasi — ${MONTHS[draftReport.bulan]} ${draftReport.tahun}`;
      $("qa-notif-sub").textContent = `Ada ${missing} dari ${total} kegiatan yang masih 0. Jawab satu per satu lewat panduan tanya-jawab interaktif agar lebih cepat!`;
      banner.classList.remove("hidden");
    } else {
      banner.classList.add("hidden");
    }
  }

  function scoreBarColor(score) {
    if (score <= 50) return "#dc2626";
    if (score <= 60) return "#ea580c";
    if (score <= 75) return "#ca8a04";
    if (score <= 90.99) return "#2563eb";
    return "#059669";
  }

  function renderKPIs() {
    if (!draftReport) return;
    const calc = calcLive(draftReport);
    let html = `
      <div class="kpi-card highlight">
        <div class="kpi-label">Nilai Capaian Akhir (${MONTHS[draftReport.bulan]} ${draftReport.tahun})</div>
        <div class="kpi-val">${calc.finalScore.toFixed(2)}</div>
        <div class="kpi-sub">Predikat: <strong>${esc(calc.pred.label)}</strong></div>
      </div>
    `;
    draftReport.indikator.forEach((ind, idx) => {
      const sub = calc.indResults[idx]?.subtotal ?? 0;
      html += `
        <div class="kpi-card">
          <div class="kpi-label">${esc(ind.kode)} • ${(ind.kegiatan || []).length} Kegiatan</div>
          <div class="kpi-val">${sub.toFixed(2)}</div>
          <div class="kpi-sub">${esc(ind.nama.slice(0, 56))}${ind.nama.length > 56 ? "…" : ""}</div>
        </div>
      `;
    });
    $("kpi-grid").innerHTML = html;
    renderCompletionAndNotifBanner();
  }

  function syncRowLive(ii, ik) {
    const live = calcLive(draftReport);
    const kr = live.indResults[ii].kegs[ik];
    const pInfo = predikatInfo(kr.score);
    const pill = $(`row-score-${ii}-${ik}`);
    if (pill) {
      pill.textContent = kr.score.toFixed(2);
      pill.className = "score-pill " + pInfo.cls;
    }
    const bar = $(`row-prog-${ii}-${ik}`);
    if (bar) {
      bar.style.width = `${Math.min(Math.max(kr.score, 0), 100)}%`;
      bar.style.background = scoreBarColor(kr.score);
    }
    const subEl = $(`ind-sub-${ii}`);
    if (subEl) subEl.textContent = `Subtotal: ${live.indResults[ii].subtotal.toFixed(2)}`;
    renderKPIs();
  }

  function renderReportTab() {
    if (!draftReport) return;
    $("rep-bulan").value = draftReport.bulan;
    $("rep-tahun").value = draftReport.tahun;
    $("rep-tanggal-ttd").value = draftReport.tanggal_ttd || "";
    const pc = state.data.print_config || { paper_size: "folio", orientation: "landscape", fit_mode: "fit_width", writing_standard: "kbbi_bkn", excel_theme: "modern_navy" };
    $("print-paper").value = pc.paper_size || "folio";
    $("print-orient").value = pc.orientation || "landscape";
    $("print-fit").value = pc.fit_mode || "fit_width";
    if ($("print-standard")) $("print-standard").value = pc.writing_standard || "kbbi_bkn";
    if ($("print-theme")) $("print-theme").value = pc.excel_theme || "modern_navy";
    renderKPIs();

    const calc = calcLive(draftReport);
    const container = $("report-indicators-container");
    container.innerHTML = "";

    draftReport.indikator.forEach((ind, ii) => {
      const card = document.createElement("div");
      card.className = "card indicator-card";
      const sub = calc.indResults[ii]?.subtotal ?? 0;

      let rowsHtml = "";
      (ind.kegiatan || []).forEach((k, ik) => {
        const kr = calc.indResults[ii]?.kegs[ik] || { score: 0, zero: false };
        const pInfo = predikatInfo(kr.score);
        const barW = Math.min(Math.max(kr.score, 0), 100);
        rowsHtml += `
          <tr>
            <td><span class="code-badge">${esc(k.kode)}</span></td>
            <td>
              <input class="text-input-sm" type="text" value="${esc(k.uraian)}" data-role="uraian" data-ii="${ii}" data-ik="${ik}" />
            </td>
            <td style="text-align:center">
              <input class="num-input" style="width:74px" type="number" step="any" min="0" value="${k.target}" data-role="target" data-ii="${ii}" data-ik="${ik}" />
            </td>
            <td style="text-align:center">
              <input class="text-input-sm" style="width:82px;text-align:center" type="text" value="${esc(k.satuan)}" data-role="satuan" data-ii="${ii}" data-ik="${ik}" />
            </td>
            <td style="text-align:center">
              <div class="stepper-inline">
                <button class="step-btn" type="button" data-step="-1" data-ii="${ii}" data-ik="${ik}">−</button>
                <input class="num-input" style="width:68px" type="number" step="any" min="0" id="inp-real-${ii}-${ik}" value="${k.realisasi}" data-role="realisasi" data-ii="${ii}" data-ik="${ik}" />
                <button class="step-btn" type="button" data-step="1" data-ii="${ii}" data-ik="${ik}">+</button>
              </div>
              <div>
                <button class="mini-target-btn" type="button" data-eqtarget="${ii}:${ik}">=Target (${k.target})</button>
              </div>
            </td>
            <td style="text-align:center">
              <input class="num-input" style="width:58px" type="number" step="any" min="0" value="${k.ak_realisasi || 0}" data-role="ak_realisasi" data-ii="${ii}" data-ik="${ik}" />
            </td>
            <td style="text-align:center">
              <span class="score-pill ${pInfo.cls}" id="row-score-${ii}-${ik}">${kr.score.toFixed(2)}</span>
              <div class="row-prog-track"><div class="row-prog-fill" id="row-prog-${ii}-${ik}" style="width:${barW}%;background:${scoreBarColor(kr.score)}"></div></div>
              ${kr.zero ? `<div style="font-size:10px;color:#b45309">IFERROR→0</div>` : ""}
            </td>
          </tr>
        `;
      });

      card.innerHTML = `
        <div class="ind-header-bar">
          <div class="ind-title">[${esc(ind.kode)}] ${esc(ind.nama)}</div>
          <div class="ind-subtotal" id="ind-sub-${ii}">Subtotal: ${sub.toFixed(2)}</div>
        </div>
        <div class="table-wrap">
          <table class="data-table">
            <thead>
              <tr>
                <th style="width:64px">Kode</th>
                <th>Kegiatan Tugas Jabatan</th>
                <th style="width:84px;text-align:center">Target</th>
                <th style="width:90px;text-align:center">Satuan</th>
                <th style="width:154px;text-align:center">Realisasi</th>
                <th style="width:76px;text-align:center">AK <span class="info-badge-tip" title="Angka Kredit: khusus PNS Jabatan Fungsional Tertentu (JFT). Untuk Jabatan Pelaksana (mis. Dokumentalis Hukum) dan Struktural, isi 0.">ⓘ</span></th>
                <th style="width:110px;text-align:center">Capaian (%)</th>
              </tr>
            </thead>
            <tbody>${rowsHtml}</tbody>
          </table>
        </div>
      `;
      container.appendChild(card);
    });

    container.querySelectorAll("input[data-role]").forEach((inp) => {
      inp.addEventListener("input", () => {
        const ii = Number(inp.dataset.ii);
        const ik = Number(inp.dataset.ik);
        const role = inp.dataset.role;
        const keg = draftReport.indikator[ii].kegiatan[ik];
        if (role === "uraian" || role === "satuan") {
          keg[role] = inp.value;
        } else {
          keg[role] = parseFloat(inp.value) || 0;
        }
        syncRowLive(ii, ik);
      });
    });

    container.querySelectorAll("button[data-step]").forEach((btn) => {
      btn.addEventListener("click", () => {
        const ii = Number(btn.dataset.ii);
        const ik = Number(btn.dataset.ik);
        const delta = Number(btn.dataset.step);
        const keg = draftReport.indikator[ii].kegiatan[ik];
        keg.realisasi = Math.max(0, (Number(keg.realisasi) || 0) + delta);
        const inp = $(`inp-real-${ii}-${ik}`);
        if (inp) inp.value = keg.realisasi;
        syncRowLive(ii, ik);
      });
    });

    container.querySelectorAll("button[data-eqtarget]").forEach((btn) => {
      btn.addEventListener("click", () => {
        const [ii, ik] = btn.dataset.eqtarget.split(":").map(Number);
        const keg = draftReport.indikator[ii].kegiatan[ik];
        keg.realisasi = Number(keg.target) || 0;
        const inp = $(`inp-real-${ii}-${ik}`);
        if (inp) inp.value = keg.realisasi;
        syncRowLive(ii, ik);
      });
    });
  }

  async function saveCurrentReport(alsoUpdateMaster = false) {
    if (!draftReport) return;
    const updateMaster = alsoUpdateMaster === true;
    draftReport.bulan = Number($("rep-bulan").value);
    draftReport.tahun = Number($("rep-tahun").value);
    draftReport.tanggal_ttd = $("rep-tanggal-ttd").value.trim();
    try {
      const res = await api(`/api/reports/${encodeURIComponent(draftReport.id)}`, {
        method: "PUT",
        body: JSON.stringify({ report: draftReport, also_update_master: updateMaster }),
      });
      applyState(res);
      toast(updateMaster ? "Data PK & Template Master berhasil disimpan!" : "Perubahan laporan berhasil disimpan!", "success");
    } catch (e) {
      toast("Gagal menyimpan: " + e.message, "error");
    }
  }

  function renderMasterTab() {
    const container = $("master-indicators-container");
    container.innerHTML = "";
    draftMaster.forEach((ind, ii) => {
      const box = document.createElement("div");
      box.className = "master-ind-box";
      let kegRows = "";
      (ind.kegiatan || []).forEach((k, ik) => {
        kegRows += `
          <tr>
            <td><input class="text-input-sm" style="width:60px;font-weight:700" data-mrole="kode" data-ii="${ii}" data-ik="${ik}" value="${esc(k.kode)}" /></td>
            <td><input class="text-input-sm" data-mrole="uraian" data-ii="${ii}" data-ik="${ik}" value="${esc(k.uraian)}" /></td>
            <td><input class="num-input" style="width:76px" type="number" step="any" data-mrole="target" data-ii="${ii}" data-ik="${ik}" value="${k.target}" /></td>
            <td><input class="text-input-sm" style="width:86px" data-mrole="satuan" data-ii="${ii}" data-ik="${ik}" value="${esc(k.satuan)}" /></td>
            <td><input class="num-input" style="width:68px" type="number" step="any" data-mrole="ak_target" data-ii="${ii}" data-ik="${ik}" value="${k.ak_target || 0}" /></td>
            <td><button class="btn btn-danger-outline btn-sm" data-mact="del-keg" data-ii="${ii}" data-ik="${ik}">Hapus</button></td>
          </tr>
        `;
      });

      box.innerHTML = `
        <div class="card-header" style="margin-bottom:8px">
          <div style="flex:1;display:flex;gap:8px;align-items:center;flex-wrap:wrap">
            <input class="text-input-sm" style="width:84px;font-weight:700" data-irole="kode" data-ii="${ii}" value="${esc(ind.kode)}" />
            <input class="text-input-sm" style="flex:1;min-width:280px;font-weight:600" data-irole="nama" data-ii="${ii}" value="${esc(ind.nama)}" />
          </div>
          <div class="btn-row">
            <button class="btn btn-outline btn-sm" data-mact="add-keg" data-ii="${ii}">+ Tambah Kegiatan</button>
            <button class="btn btn-danger-outline btn-sm" data-mact="del-ind" data-ii="${ii}">Hapus Indikator</button>
          </div>
        </div>
        <div class="table-wrap">
          <table class="data-table">
            <thead>
              <tr>
                <th style="width:70px">Kode</th>
                <th>Uraian Kegiatan Tugas Jabatan</th>
                <th style="width:84px">Target</th>
                <th style="width:94px">Satuan</th>
                <th style="width:84px">AK <span class="info-badge-tip" title="Angka Kredit: khusus PNS Jabatan Fungsional Tertentu (JFT). Untuk Jabatan Pelaksana (mis. Dokumentalis Hukum) dan Struktural, isi 0.">ⓘ</span></th>
                <th style="width:78px">Aksi</th>
              </tr>
            </thead>
            <tbody>${kegRows}</tbody>
          </table>
        </div>
      `;
      container.appendChild(box);
    });

    container.querySelectorAll("input[data-irole]").forEach((inp) => {
      inp.addEventListener("input", () => {
        draftMaster[Number(inp.dataset.ii)][inp.dataset.irole] = inp.value;
      });
    });
    container.querySelectorAll("input[data-mrole]").forEach((inp) => {
      inp.addEventListener("input", () => {
        const k = draftMaster[Number(inp.dataset.ii)].kegiatan[Number(inp.dataset.ik)];
        const r = inp.dataset.mrole;
        k[r] = r === "target" || r === "ak_target" ? parseFloat(inp.value) || 0 : inp.value;
      });
    });
    container.querySelectorAll("button[data-mact]").forEach((btn) => {
      btn.addEventListener("click", () => {
        const ii = Number(btn.dataset.ii);
        const act = btn.dataset.mact;
        if (act === "add-keg") {
          let maxK = 0;
          draftMaster.forEach((ind) => (ind.kegiatan || []).forEach((k) => {
            const m = String(k.kode || "").match(/^K(\d+)$/i);
            if (m) maxK = Math.max(maxK, Number(m[1]));
          }));
          draftMaster[ii].kegiatan.push({
            kode: `K${maxK + 1}`,
            uraian: "Uraian kegiatan tugas jabatan baru",
            target: 10,
            satuan: "dokumen",
            mutu_target: 100,
            ak_target: 0,
            ak_realisasi: 0,
            realisasi: 0,
          });
          renderMasterTab();
        } else if (act === "del-keg") {
          draftMaster[ii].kegiatan.splice(Number(btn.dataset.ik), 1);
          renderMasterTab();
        } else if (act === "del-ind") {
          if (draftMaster.length <= 1) return toast("Minimal harus tersisa 1 indikator", "error");
          draftMaster.splice(ii, 1);
          renderMasterTab();
        }
      });
    });
  }

  function renderProfilAndPKTab() {
    const d = state.data;
    const p = draftReport ? draftReport.pegawai : d.profile;
    const pj = draftReport ? draftReport.pejabat_penilai : d.pejabat_penilai;
    const at = draftReport ? draftReport.atasan_penilai : d.atasan_penilai;
    const sk = draftReport ? draftReport.sk_header : d.sk_header;

    $("prof-nama").value = p.nama || "";
    $("prof-nip").value = p.nip || "";
    $("prof-pangkat").value = p.pangkat_gol || "";
    $("prof-jabatan").value = p.jabatan || "";
    $("prof-unit").value = p.unit_kerja || "";
    $("prof-unit-singkat").value = p.unit_kerja_singkat || "";
    $("prof-kota").value = p.kota || "";
    $("prof-tanggal-pk").value = draftReport ? (draftReport.tanggal_pk || "") : "";

    $("pj-nama").value = pj.nama || "";
    $("pj-nip").value = pj.nip || "";
    $("at-nama").value = at.nama || "";
    $("at-nip").value = at.nip || "";

    $("sk-b1").value = sk.baris1 || "";
    $("sk-b2").value = sk.baris2 || "";
    $("sk-nomor").value = sk.nomor || "";
    $("sk-tgl").value = sk.tanggal || "";

    // PK Editor
    const pkCont = $("pk-editor-container");
    pkCont.innerHTML = "";
    if (draftReport) {
      draftReport.indikator.forEach((ind, ii) => {
        const box = document.createElement("div");
        box.className = "master-ind-box";
        const checks = (ind.pk_bulan_checklist || Array(12).fill(false)).map((val, m) => `
          <label class="month-check-item">
            <span>${MONTHS_SHORT[m]}</span>
            <input type="checkbox" data-pkchk="${ii}:${m}" ${val ? "checked" : ""} />
          </label>
        `).join("");

        box.innerHTML = `
          <div style="font-weight:700;margin-bottom:8px">[${esc(ind.kode)}] ${esc(ind.nama)}</div>
          <label class="field">
            <span>Sasaran Kegiatan</span>
            <input type="text" data-pkfield="sasaran_kegiatan" data-ii="${ii}" value="${esc(ind.sasaran_kegiatan || "")}" />
          </label>
          <div class="form-grid-4 mt-2">
            <label class="field"><span>Target Mutu (%)</span><input type="number" data-pkfield="pk_target_mutu" data-ii="${ii}" value="${ind.pk_target_mutu || 100}" /></label>
            <label class="field"><span>Target Kuantitas Tahunan</span><input type="number" data-pkfield="pk_target_kuantitas" data-ii="${ii}" value="${ind.pk_target_kuantitas || 0}" /></label>
            <label class="field"><span>Satuan</span><input type="text" data-pkfield="pk_satuan" data-ii="${ii}" value="${esc(ind.pk_satuan || "")}" /></label>
            <label class="field"><span>Pagu Anggaran (Rp)</span><input type="text" data-pkfield="pk_pagu_anggaran" data-ii="${ii}" value="${esc(ind.pk_pagu_anggaran || "")}" /></label>
          </div>
          <div class="month-checks">${checks}</div>
        `;
        pkCont.appendChild(box);
      });

      pkCont.querySelectorAll("input[data-pkfield]").forEach((inp) => {
        inp.addEventListener("input", () => {
          const ind = draftReport.indikator[Number(inp.dataset.ii)];
          const f = inp.dataset.pkfield;
          ind[f] = f.includes("target") ? parseFloat(inp.value) || 0 : inp.value;
        });
      });
      pkCont.querySelectorAll("input[data-pkchk]").forEach((chk) => {
        chk.addEventListener("change", () => {
          const [ii, m] = chk.dataset.pkchk.split(":").map(Number);
          if (!draftReport.indikator[ii].pk_bulan_checklist) {
            draftReport.indikator[ii].pk_bulan_checklist = Array(12).fill(false);
          }
          draftReport.indikator[ii].pk_bulan_checklist[m] = chk.checked;
        });
      });
    }

    // Rekap Extra
    const rxCont = $("rekap-extra-container");
    const extras = (draftReport && draftReport.rekap_extra) || [];
    if (!extras.length) {
      rxCont.innerHTML = `<p class="card-desc">Belum ada baris pegawai tambahan. Klik "+ Tambah Baris" bila diperlukan.</p>`;
    } else {
      let rows = "";
      extras.forEach((ex, i) => {
        rows += `
          <tr>
            <td><input class="text-input-sm" data-rx="nama" data-i="${i}" value="${esc(ex.nama)}" placeholder="Nama" /></td>
            <td><input class="text-input-sm" data-rx="nip" data-i="${i}" value="${esc(ex.nip)}" placeholder="NIP" /></td>
            <td><input class="num-input" style="width:60px" type="number" step="any" data-rx="ak" data-i="${i}" value="${ex.ak || 0}" /></td>
            <td><input class="text-input-sm" data-rx="jabatan" data-i="${i}" value="${esc(ex.jabatan)}" placeholder="Jabatan" /></td>
            <td><input class="num-input" style="width:74px" type="number" step="any" data-rx="capaian" data-i="${i}" value="${ex.capaian || 0}" /></td>
            <td><input class="text-input-sm" data-rx="keterangan" data-i="${i}" value="${esc(ex.keterangan)}" placeholder="Otomatis" /></td>
            <td><button class="btn btn-danger-outline btn-sm" data-rxdel="${i}">Hapus</button></td>
          </tr>
        `;
      });
      rxCont.innerHTML = `
        <div class="table-wrap">
          <table class="data-table">
            <thead><tr><th>Nama</th><th>NIP</th><th>AK</th><th>Jabatan</th><th>Capaian</th><th>Keterangan</th><th></th></tr></thead>
            <tbody>${rows}</tbody>
          </table>
        </div>
      `;
      rxCont.querySelectorAll("input[data-rx]").forEach((inp) => {
        inp.addEventListener("input", () => {
          const i = Number(inp.dataset.i);
          const f = inp.dataset.rx;
          draftReport.rekap_extra[i][f] = f === "ak" || f === "capaian" ? parseFloat(inp.value) || 0 : inp.value;
        });
      });
      rxCont.querySelectorAll("button[data-rxdel]").forEach((b) => {
        b.addEventListener("click", () => {
          draftReport.rekap_extra.splice(Number(b.dataset.rxdel), 1);
          renderProfilAndPKTab();
        });
      });
    }
  }

  function renderHistoryAndSettingsTab() {
    const tbody = $("history-tbody");
    tbody.innerHTML = "";
    state.data.reports.forEach((r) => {
      const s = state.summaries[r.id] || { nilai_akhir: 0, predikat: "-", jumlah_indikator: 0, jumlah_kegiatan: 0 };
      const pInfo = predikatInfo(s.nilai_akhir);
      const tr = document.createElement("tr");
      tr.innerHTML = `
        <td><strong>${MONTHS[r.bulan]} ${r.tahun}</strong> ${r.id === state.data.active_report_id ? '<span class="code-badge">Aktif</span>' : ""}</td>
        <td>${esc(r.pegawai.nama)}</td>
        <td>${s.jumlah_indikator} ind / ${s.jumlah_kegiatan} keg</td>
        <td><strong>${s.nilai_akhir.toFixed(2)}</strong></td>
        <td><span class="score-pill ${pInfo.cls}">${esc(s.predikat)}</span></td>
        <td>${esc(r.tanggal_ttd)}</td>
        <td>
          <div class="btn-row">
            <button class="btn btn-outline btn-sm" data-hact="open" data-id="${r.id}">Buka</button>
            <button class="btn btn-primary btn-sm" data-hact="excel" data-id="${r.id}">Excel</button>
            <button class="btn btn-danger-outline btn-sm" data-hact="del" data-id="${r.id}">Hapus</button>
          </div>
        </td>
      `;
      tbody.appendChild(tr);
    });

    tbody.querySelectorAll("button[data-hact]").forEach((btn) => {
      btn.addEventListener("click", async () => {
        const id = btn.dataset.id;
        const act = btn.dataset.hact;
        if (act === "open") {
          const res = await api("/api/reports/active", { method: "POST", body: JSON.stringify({ id }) });
          applyState(res);
          switchTab("laporan");
        } else if (act === "excel") {
          window.location.href = `/api/reports/${encodeURIComponent(id)}/excel`;
        } else if (act === "del") {
          if (!confirm(`Hapus laporan periode ${id}?`)) return;
          try {
            const res = await api(`/api/reports/${encodeURIComponent(id)}`, { method: "DELETE" });
            applyState(res);
            toast(`Laporan ${id} dihapus`, "success");
          } catch (e) {
            toast(e.message, "error");
          }
        }
      });
    });

    const cfg = state.data.prompt_config || {};
    $("cfg-system-rules").value = cfg.custom_system_rules || "";
    $("cfg-provider").value = cfg.api_provider || "";
    $("cfg-model").value = cfg.api_model || "";
    $("cfg-apikey").value = cfg.api_key || "";
    $("cfg-endpoint").value = cfg.api_endpoint || "";

    const ucfg = state.data.update_config || {};
    $("upd-owner").value = ucfg.repo_owner || "elzerl";
    $("upd-repo").value = ucfg.repo_name || "pkp-generator-windows";
    $("upd-branch").value = ucfg.branch || "main";
    $("upd-autocheck").checked = ucfg.auto_check_on_startup !== false;
    $("upd-last-checked").textContent = formatTimestamp(ucfg.last_checked_at);
    $("upd-last-synced").textContent = formatTimestamp(ucfg.last_synced_at);
  }

  function formatTimestamp(iso) {
    if (!iso) return "—";
    const d = new Date(iso);
    if (Number.isNaN(d.getTime())) return iso;
    return d.toLocaleString("id-ID", { day: "2-digit", month: "short", year: "numeric", hour: "2-digit", minute: "2-digit" });
  }

  async function savePrintConfig() {
    const body = {
      paper_size: $("print-paper").value,
      orientation: $("print-orient").value,
      fit_mode: $("print-fit").value,
      writing_standard: $("print-standard") ? $("print-standard").value : "kbbi_bkn",
      excel_theme: $("print-theme") ? $("print-theme").value : "modern_navy",
    };
    try {
      const res = await api("/api/print-config", { method: "PUT", body: JSON.stringify(body) });
      applyState(res);
      const lbl = body.paper_size === "a4" ? "A4" : "Folio / F4";
      const sLbl = body.writing_standard === "raw" ? "Input Asli" : "KBBI (EYD V) & BKN";
      const tLbl = body.excel_theme === "classic_bw" ? "Klasik Hemat Tinta" : "Modern Navy";
      toast(`Disimpan: ${lbl} • ${sLbl} • ${tLbl}`, "success");
    } catch (e) {
      toast("Gagal menyimpan pengaturan cetak: " + e.message, "error");
    }
  }

  async function refreshStandardsPreview() {
    const box = $("std-preview-container");
    if (!box || !draftReport) return;
    try {
      const res = await api(`/api/standards/preview?report_id=${encodeURIComponent(draftReport.id)}`);
      const changes = res.changes || [];
      if (!changes.length) {
        box.innerHTML = `<div class="alert-box info">✅ Seluruh data laporan aktif sudah sesuai kaidah <strong>KBBI (EYD V), Perka BKN 43/2007, &amp; ANRI 5/2021</strong>.</div>`;
        return;
      }
      box.innerHTML = `<div class="hint" style="margin-bottom:6px">Ditemukan <strong>${changes.length}</strong> penyesuaian otomatis saat ekspor Excel (mode KBBI/BKN):</div>` +
        changes.map((c) => `
          <div class="std-diff-row">
            <strong>${esc(c.field)}</strong>
            <span style="color:#991b1b;text-decoration:line-through">${esc(c.before)}</span>
            <span style="text-align:center">→</span>
            <span style="color:#166534;font-weight:600">${esc(c.after)} <span class="hint">(${esc(c.rule)})</span></span>
          </div>
        `).join("");
    } catch (e) {
      box.innerHTML = `<div class="alert-box warning">Gagal memeriksa ejaan: ${esc(e.message)}</div>`;
    }
  }

  async function applyStandardsNormalize() {
    if (!confirm("Rapikan seluruh Profil, Pejabat Penilai, Master, dan semua laporan tersimpan ke standar KBBI (EYD V), BKN & ANRI?")) return;
    try {
      const res = await api("/api/standards/normalize", { method: "POST" });
      applyState(res);
      toast(`Berhasil merapikan ${res.normalized_count || 0} laporan ke standar KBBI & BKN!`, "success");
      refreshStandardsPreview();
    } catch (e) {
      toast("Gagal merapikan data: " + e.message, "error");
    }
  }

  function fillAllToTarget() {
    if (!draftReport) return;
    (draftReport.indikator || []).forEach((ind) => {
      (ind.kegiatan || []).forEach((k) => {
        k.realisasi = Number(k.target) || 0;
      });
    });
    renderReportTab();
    toast("Semua kegiatan diisi sesuai Target. Jangan lupa klik Simpan Perubahan!", "success");
  }

  // ===== Interactive Step-by-Step Realization Question Wizard =====
  let wizItems = [];
  let wizStep = 0; // 0..wizItems.length-1 = pertanyaan kegiatan, wizItems.length = ringkasan

  function getPrevMonthMap(rep) {
    const out = {};
    if (!state || !state.data || !state.data.reports) return out;
    const prev = state.data.reports.find((r) => r.id !== rep.id && (r.tahun < rep.tahun || (r.tahun === rep.tahun && r.bulan < rep.bulan)));
    if (!prev) return out;
    (prev.indikator || []).forEach((ind) => {
      (ind.kegiatan || []).forEach((k) => {
        out[String(k.kode || "").toUpperCase()] = { val: k.realisasi, period: `${MONTHS[prev.bulan]} ${prev.tahun}` };
      });
    });
    return out;
  }

  function buildWizardItems() {
    wizItems = [];
    if (!draftReport) return;
    const prevMap = getPrevMonthMap(draftReport);
    (draftReport.indikator || []).forEach((ind, ii) => {
      (ind.kegiatan || []).forEach((k, ik) => {
        const prev = prevMap[String(k.kode || "").toUpperCase()] || null;
        wizItems.push({ ii, ik, indKode: ind.kode, indNama: ind.nama, prev });
      });
    });
  }

  function openWizard(startAtZero = false) {
    if (!draftReport) return;
    buildWizardItems();
    if (!wizItems.length) {
      toast("Belum ada kegiatan pada laporan ini.", "error");
      return;
    }
    wizStep = 0;
    if (startAtZero) {
      const idx = wizItems.findIndex((it) => (Number(draftReport.indikator[it.ii].kegiatan[it.ik].realisasi) || 0) === 0);
      if (idx >= 0) wizStep = idx;
    }
    $("modal-wizard").classList.remove("hidden");
    renderWizardStep();
  }

  function closeWizard() {
    $("modal-wizard").classList.add("hidden");
    renderReportTab();
  }

  function renderWizardStep() {
    const totalQ = wizItems.length;
    const isSummary = wizStep >= totalQ;
    const pct = Math.round(((wizStep + 1) / (totalQ + 1)) * 100);
    $("wiz-progress-fill").style.width = `${pct}%`;

    // Pills navigation
    const nav = $("wiz-steps-nav");
    let pills = wizItems.map((it, idx) => {
      const k = draftReport.indikator[it.ii].kegiatan[it.ik];
      const answered = (Number(k.realisasi) || 0) > 0;
      const cls = `wiz-pill ${idx === wizStep ? "active" : ""} ${answered ? "answered" : ""}`;
      return `<button type="button" class="${cls}" data-wizjump="${idx}">${answered ? "✓ " : ""}${esc(k.kode)}</button>`;
    }).join("");
    pills += `<button type="button" class="wiz-pill ${isSummary ? "active" : ""}" data-wizjump="${totalQ}">Ringkasan</button>`;
    nav.innerHTML = pills;
    nav.querySelectorAll("button[data-wizjump]").forEach((b) => {
      b.addEventListener("click", () => { wizStep = Number(b.dataset.wizjump); renderWizardStep(); });
    });

    const body = $("wiz-body");
    const btnPrev = $("wiz-btn-prev");
    const btnNext = $("wiz-btn-next");
    btnPrev.disabled = wizStep === 0;

    if (isSummary) {
      $("wiz-title").textContent = `✅ Ringkasan Realisasi — ${MONTHS[draftReport.bulan]} ${draftReport.tahun}`;
      $("wiz-subtitle").textContent = "Klik baris mana pun untuk memperbaiki jawaban, atau langsung simpan & unduh Excel.";
      const live = calcLive(draftReport);
      let rows = wizItems.map((it, idx) => {
        const k = draftReport.indikator[it.ii].kegiatan[it.ik];
        const kr = live.indResults[it.ii].kegs[it.ik];
        const pi = predikatInfo(kr.score);
        const isZero = (Number(k.realisasi) || 0) === 0;
        return `
          <div class="wiz-summary-row ${isZero ? "zero" : ""}" data-wizjump="${idx}">
            <div style="min-width:0;flex:1">
              <span class="code-badge">${esc(k.kode)}</span>
              <span style="margin-left:6px;font-weight:600">${esc(k.uraian.slice(0, 68))}${k.uraian.length > 68 ? "…" : ""}</span>
              ${isZero ? `<span class="hint" style="color:#b45309"> (Masih 0 — klik untuk ubah)</span>` : ""}
            </div>
            <div style="display:flex;align-items:center;gap:8px;white-space:nowrap">
              <strong>${k.realisasi} / ${k.target} ${esc(k.satuan)}</strong>
              <span class="score-pill ${pi.cls}">${kr.score.toFixed(1)}%</span>
            </div>
          </div>
        `;
      }).join("");

      body.innerHTML = `
        <div class="kpi-card highlight" style="margin-bottom:14px;text-align:center">
          <div class="kpi-label">Estimasi Hasil Capaian Akhir (${MONTHS[draftReport.bulan]} ${draftReport.tahun})</div>
          <div class="kpi-val" style="font-size:32px">${live.finalScore.toFixed(2)}</div>
          <div class="kpi-sub">Predikat: <strong>${esc(live.pred.label)}</strong></div>
        </div>
        <div style="max-height:280px;overflow-y:auto">${rows}</div>
      `;
      body.querySelectorAll("[data-wizjump]").forEach((el) => {
        el.addEventListener("click", () => { wizStep = Number(el.dataset.wizjump); renderWizardStep(); });
      });

      btnNext.textContent = "⬇ Simpan & Download Excel";
      btnNext.className = "btn btn-success";
      btnNext.onclick = async () => {
        await saveCurrentReport();
        closeWizard();
        window.location.href = `/api/reports/${encodeURIComponent(draftReport.id)}/excel`;
      };
      // Tambahkan tombol simpan saja di footer
      let saveOnly = $("wiz-btn-save-only");
      if (!saveOnly) {
        saveOnly = document.createElement("button");
        saveOnly.id = "wiz-btn-save-only";
        saveOnly.type = "button";
        saveOnly.className = "btn btn-primary";
        saveOnly.textContent = "✅ Simpan Saja";
        btnNext.parentNode.insertBefore(saveOnly, btnNext);
      }
      saveOnly.classList.remove("hidden");
      saveOnly.onclick = async () => {
        await saveCurrentReport();
        closeWizard();
      };
      return;
    }

    const oldSaveOnly = $("wiz-btn-save-only");
    if (oldSaveOnly) oldSaveOnly.classList.add("hidden");

    const it = wizItems[wizStep];
    const k = draftReport.indikator[it.ii].kegiatan[it.ik];
    const target = Number(k.target) || 0;
    const real = Number(k.realisasi) || 0;
    const sliderMax = Math.max(Math.ceil(target * 2), Math.ceil(real * 1.25), 20);
    const plus25 = Math.ceil(target * 1.25);

    $("wiz-title").textContent = `💬 Pertanyaan ${wizStep + 1} dari ${totalQ} — ${MONTHS[draftReport.bulan]} ${draftReport.tahun}`;
    $("wiz-subtitle").textContent = "Tekan Enter untuk langsung lanjut ke pertanyaan berikutnya";

    body.innerHTML = `
      <p class="wiz-question-head">Berapa realisasi untuk kegiatan ini pada bulan ${MONTHS[draftReport.bulan]} ${draftReport.tahun}?</p>
      <div class="wiz-activity-box">
        <div style="font-size:11.5px;font-weight:700;color:#9a3412;margin-bottom:4px">[${esc(it.indKode)}] ${esc(it.indNama)}</div>
        <div style="font-size:14px;font-weight:600;color:#0f172a"><span class="code-badge">${esc(k.kode)}</span> ${esc(k.uraian)}</div>
        <div class="wiz-tags">
          <span class="wiz-tag target">🎯 Target: ${target} ${esc(k.satuan)}</span>
          ${it.prev ? `<span class="wiz-tag prev">📅 ${esc(it.prev.period)}: ${it.prev.val} ${esc(k.satuan)}</span>` : ""}
        </div>
      </div>

      <div class="wiz-input-stage">
        <button type="button" class="wiz-stepper-btn" id="wiz-minus">−</button>
        <input type="number" step="any" min="0" class="wiz-num-input" id="wiz-real-input" value="${real}" />
        <button type="button" class="wiz-stepper-btn" id="wiz-plus">+</button>
        <span class="wiz-unit-label">${esc(k.satuan)}</span>
      </div>

      <input type="range" class="wiz-slider" id="wiz-slider" min="0" max="${sliderMax}" step="1" value="${Math.min(real, sliderMax)}" />

      <div class="quick-chips" style="justify-content:center">
        <button type="button" class="chip" data-qval="0">0 (Nihil)</button>
        <button type="button" class="chip" data-qval="${target}">Sesuai Target (${target})</button>
        ${it.prev ? `<button type="button" class="chip" data-qval="${it.prev.val}">Bulan Lalu (${it.prev.val})</button>` : ""}
        ${target > 0 ? `<button type="button" class="chip" data-qval="${plus25}">+25% Target (${plus25})</button>` : ""}
      </div>

      <div class="wiz-impact-bar" id="wiz-impact-bar"></div>

      <details class="wiz-edit-details">
        <summary>✏️ Edit target, satuan, atau uraian kegiatan ini</summary>
        <div class="form-grid-3 mt-2">
          <label class="field"><span>Target</span><input id="wiz-edit-target" type="number" step="any" min="0" value="${k.target}" /></label>
          <label class="field"><span>Satuan</span><input id="wiz-edit-satuan" type="text" value="${esc(k.satuan)}" /></label>
          <label class="field">
            <span>AK Realisasi</span>
            <input id="wiz-edit-ak" type="number" step="any" min="0" value="${k.ak_realisasi || 0}" />
            <small class="hint" style="margin:2px 0 0">Isi 0 untuk Jabatan Pelaksana/Struktural (khusus JFT).</small>
          </label>
        </div>
        <label class="field mt-2"><span>Uraian Kegiatan</span><input id="wiz-edit-uraian" type="text" value="${esc(k.uraian)}" /></label>
      </details>
    `;

    const refreshImpact = () => {
      const live = calcLive(draftReport);
      const kr = live.indResults[it.ii].kegs[it.ik];
      const pi = predikatInfo(kr.score);
      const sub = live.indResults[it.ii].subtotal;
      $("wiz-impact-bar").innerHTML = `
        <div>Capaian ${esc(k.kode)}: <span class="score-pill ${pi.cls}">${kr.score.toFixed(2)}%</span></div>
        <div>Subtotal ${esc(it.indKode)}: <strong>${sub.toFixed(2)}</strong></div>
        <div>Estimasi Akhir: <strong>${live.finalScore.toFixed(2)} ${esc(live.pred.label)}</strong></div>
      `;
    };
    refreshImpact();

    const inp = $("wiz-real-input");
    const slider = $("wiz-slider");
    const setVal = (v) => {
      const num = Math.max(0, parseFloat(v) || 0);
      k.realisasi = num;
      inp.value = num;
      if (num > Number(slider.max)) slider.max = Math.ceil(num * 1.25);
      slider.value = num;
      refreshImpact();
    };

    $("wiz-minus").addEventListener("click", () => setVal((Number(k.realisasi) || 0) - 1));
    $("wiz-plus").addEventListener("click", () => setVal((Number(k.realisasi) || 0) + 1));
    inp.addEventListener("input", () => {
      k.realisasi = Math.max(0, parseFloat(inp.value) || 0);
      if (k.realisasi > Number(slider.max)) slider.max = Math.ceil(k.realisasi * 1.25);
      slider.value = k.realisasi;
      refreshImpact();
    });
    slider.addEventListener("input", () => setVal(slider.value));
    body.querySelectorAll("button[data-qval]").forEach((ch) => {
      ch.addEventListener("click", () => setVal(ch.dataset.qval));
    });
    $("wiz-edit-target").addEventListener("input", (e) => { k.target = parseFloat(e.target.value) || 0; refreshImpact(); });
    $("wiz-edit-satuan").addEventListener("input", (e) => { k.satuan = e.target.value; });
    $("wiz-edit-ak").addEventListener("input", (e) => { k.ak_realisasi = parseFloat(e.target.value) || 0; });
    $("wiz-edit-uraian").addEventListener("input", (e) => { k.uraian = e.target.value; });

    inp.addEventListener("keydown", (e) => {
      if (e.key === "Enter") {
        e.preventDefault();
        wizStep++;
        renderWizardStep();
      }
    });

    btnNext.textContent = wizStep === totalQ - 1 ? "Lihat Ringkasan →" : "Lanjut →";
    btnNext.className = "btn btn-primary";
    btnNext.onclick = () => {
      wizStep++;
      renderWizardStep();
    };

    setTimeout(() => { inp.focus(); inp.select(); }, 30);
  }

  async function syncReports(scope, includeMasterKegiatan) {
    try {
      const res = await api("/api/sync", {
        method: "POST",
        body: JSON.stringify({ scope, include_master_kegiatan: includeMasterKegiatan }),
      });
      applyState(res);
      toast(`Sinkronisasi selesai (${res.synced_count || 0} laporan diperbarui).`, "success");
    } catch (e) {
      toast("Gagal menyinkronkan: " + e.message, "error");
    }
  }

  const DEFAULT_SETUP_URL = "https://github.com/elzerl/pkp-generator-windows/raw/main/release/PKP-Generator-Setup.exe";
  let latestUpdateResult = null;
  let updateModalShownThisSession = false;

  function setTopbarUpdatePill(mode, text) {
    const pill = $("btn-topbar-update");
    if (!pill) return;
    pill.className = "topbar-update-pill " + mode;
    pill.textContent = text;
  }

  function openUpdateModal(res) {
    if (!res) return;
    $("upd-modal-title").textContent = `🔔 Pembaruan Tersedia: v${res.latest_version}`;
    $("upd-modal-date").textContent = `Dirilis: ${res.released_at || "-"} • Sumber: GitHub`;
    $("upd-modal-old").textContent = `v${res.current_version}`;
    $("upd-modal-new").textContent = `v${res.latest_version}`;
    const listEl = $("upd-modal-changelog");
    const items = (res.changelog && res.changelog.length) ? res.changelog : ["Pembaruan dan perbaikan stabilitas aplikasi."];
    listEl.innerHTML = items.map((c) => `<li>${esc(c)}</li>`).join("");
    const setupLink = $("upd-modal-setup-link");
    if (setupLink) setupLink.href = res.setup_url || DEFAULT_SETUP_URL;
    $("modal-update-notif").classList.remove("hidden");
  }

  async function checkForUpdates(silent = false) {
    if (!silent) $("upd-status-text").textContent = "Memeriksa...";
    setTopbarUpdatePill("checking", "⏳ Cek Update...");
    try {
      const res = await api("/api/update/check");
      latestUpdateResult = res;
      $("upd-last-checked").textContent = formatTimestamp(res.checked_at);
      if (state && state.data && state.data.update_config) {
        state.data.update_config.last_checked_at = res.checked_at;
      }

      const setupUrl = res.setup_url || DEFAULT_SETUP_URL;
      if ($("update-banner-setup-link")) $("update-banner-setup-link").href = setupUrl;
      if ($("upd-modal-setup-link")) $("upd-modal-setup-link").href = setupUrl;

      const notesHtml = (res.changelog || []).map((c) => `• ${esc(c)}`).join("<br>");
      if (res.update_available) {
        setTopbarUpdatePill("available", `🔔 Update v${res.latest_version}!`);
        $("upd-status-text").textContent = `Tersedia v${res.latest_version}!`;
        $("upd-status-text").style.color = "#b45309";
        $("update-dot").classList.remove("hidden");
        $("update-banner").classList.remove("hidden");
        $("update-banner-ver").textContent = `v${res.latest_version}`;
        $("update-banner-notes").innerHTML = (res.changelog || []).slice(0, 2).map(esc).join(" • ") || "Versi baru siap diunduh dan disinkronkan.";
        if (res.download_url) $("update-banner-link").href = res.download_url;
        $("btn-apply-update-settings").classList.remove("hidden");
        $("upd-changelog-box").classList.remove("hidden");
        $("upd-changelog-box").innerHTML = `<strong>Pembaruan v${esc(res.latest_version)} (${esc(res.released_at || "-")})</strong><br>${notesHtml}`;
        toast(`🔔 Update tersedia: v${res.latest_version}! Klik "Sinkronkan & Update".`, "success");
        if (!updateModalShownThisSession || !silent) {
          updateModalShownThisSession = true;
          openUpdateModal(res);
        }
      } else {
        setTopbarUpdatePill("latest", `✓ v${res.current_version} Terbaru`);
        $("upd-status-text").textContent = `Sudah terbaru (v${res.current_version})`;
        $("upd-status-text").style.color = "#059669";
        $("update-dot").classList.add("hidden");
        $("update-banner").classList.add("hidden");
        $("btn-apply-update-settings").classList.add("hidden");
        $("upd-changelog-box").classList.add("hidden");
        if (!silent) toast(`Aplikasi sudah menggunakan versi terbaru (v${res.current_version}).`, "success");
      }
    } catch (e) {
      setTopbarUpdatePill("offline", "⚠️ Update Offline");
      $("upd-status-text").textContent = "Offline / gagal cek";
      $("upd-status-text").style.color = "#9a3412";
      if (!silent) toast("Gagal mengecek pembaruan: " + e.message, "error");
    }
  }

  async function applyAppUpdate() {
    const verLabel = latestUpdateResult ? `v${latestUpdateResult.latest_version}` : "terbaru";
    if (!confirm(`Unduh, verifikasi SHA-256, dan pasang PKP Generator ${verLabel}?\n\nData lokal Anda (pkp_data.json) tetap aman dan tidak akan terhapus.`)) return;
    const btns = [$("btn-banner-apply-update"), $("btn-apply-update-settings"), $("btn-modal-apply-update")].filter(Boolean);
    btns.forEach((b) => { b.disabled = true; b.textContent = "⏳ Mengunduh..."; });
    try {
      const res = await api("/api/update/apply", { method: "POST" });
      toast(res.message || "Pembaruan selesai!", "success");
      $("update-banner").classList.add("hidden");
      $("modal-update-notif").classList.add("hidden");
      $("upd-status-text").textContent = `Diperbarui ke v${res.version}`;
      setTopbarUpdatePill("latest", `✓ Diperbarui v${res.version}`);
    } catch (e) {
      toast("Gagal memperbarui: " + e.message, "error");
    } finally {
      btns.forEach((b) => {
        b.disabled = false;
        b.textContent = b.id === "btn-modal-apply-update" ? "⬇ Sinkronkan & Update Otomatis" : "⬇ Sinkronkan & Update";
      });
    }
  }

  async function refreshPromptMaster() {
    if (!draftReport) return;
    try {
      const res = await api("/api/prompt-master", {
        method: "POST",
        body: JSON.stringify({ report_id: draftReport.id, user_note: $("ai-user-note").value }),
      });
      $("ai-prompt-output").value = res.prompt;
    } catch (e) {
      toast("Gagal menyusun Prompt Master: " + e.message, "error");
    }
  }

  function renderAIPreview(prev) {
    $("ai-preview-card").classList.remove("hidden");
    const bPred = predikatInfo(prev.before_summary.nilai_akhir);
    const aPred = predikatInfo(prev.after_summary.nilai_akhir);
    $("ai-preview-score-compare").innerHTML = `
      <span class="score-pill ${bPred.cls}">${prev.before_summary.nilai_akhir.toFixed(2)} ${esc(prev.before_summary.predikat)}</span>
      <span>→</span>
      <span class="score-pill ${aPred.cls}">${prev.after_summary.nilai_akhir.toFixed(2)} ${esc(prev.after_summary.predikat)}</span>
    `;

    const warnEl = $("ai-preview-warnings");
    if (prev.warnings && prev.warnings.length) {
      warnEl.classList.remove("hidden");
      warnEl.innerHTML = `<strong>Perhatian:</strong><br>` + prev.warnings.map(esc).join("<br>");
    } else {
      warnEl.classList.add("hidden");
    }

    const noteEl = $("ai-preview-note");
    if (prev.payload && prev.payload.catatan_ai) {
      noteEl.classList.remove("hidden");
      noteEl.innerHTML = `<strong>Catatan AI:</strong> ${esc(prev.payload.catatan_ai)}`;
    } else {
      noteEl.classList.add("hidden");
    }

    const changesEl = $("ai-preview-changes");
    changesEl.innerHTML = (prev.changes || []).map((c) => `<div class="diff-item">• ${esc(c)}</div>`).join("") ||
      `<div class="alert-box warning">Tidak ada perubahan terdeteksi.</div>`;

    $("ai-save-to-master").checked = !!prev.simpan_ke_master;
    $("ai-preview-card").scrollIntoView({ behavior: "smooth", block: "nearest" });
  }

  function openNewMonthModal() {
    const active = getActiveReport();
    let nextBulan = active ? active.bulan + 1 : 1;
    let nextTahun = active ? active.tahun : new Date().getFullYear();
    if (nextBulan > 12) { nextBulan = 1; nextTahun++; }
    $("new-bulan").value = nextBulan;
    $("new-tahun").value = nextTahun;
    const srcSel = $("new-source");
    srcSel.innerHTML = `<option value="">Template Master (Kegiatan &amp; Target Standar)</option>`;
    state.data.reports.forEach((r) => {
      srcSel.innerHTML += `<option value="${r.id}">Duplikasi dari ${MONTHS[r.bulan]} ${r.tahun}</option>`;
    });
    $("new-copy-real").checked = false;
    $("modal-new-month").classList.remove("hidden");
  }

  function renderProfilesUI() {
    const profiles = (state && state.profile_summaries) || [];
    const sel = $("profile-selector");
    if (sel) {
      sel.innerHTML = "";
      profiles.forEach((p) => {
        const opt = document.createElement("option");
        opt.value = p.id;
        opt.textContent = p.nama + (p.jabatan ? ` — ${p.jabatan}` : "");
        if (p.active) opt.selected = true;
        sel.appendChild(opt);
      });
    }

    const tbody = $("profiles-tbody");
    if (!tbody) return;
    tbody.innerHTML = "";
    profiles.forEach((p) => {
      const tr = document.createElement("tr");
      tr.innerHTML = `
        <td><strong>${esc(p.nama)}</strong> ${p.active ? '<span class="code-badge">Aktif</span>' : ""}</td>
        <td><code>${esc(p.nip || "—")}</code></td>
        <td>${esc(p.jabatan || "—")}</td>
        <td style="text-align:center">${p.report_count} bln</td>
        <td>
          <div class="btn-row">
            ${p.active ? "" : `<button class="btn btn-primary btn-sm" data-pact="switch" data-id="${esc(p.id)}">Pilih</button>`}
            <button class="btn btn-outline btn-sm" data-pact="dup" data-id="${esc(p.id)}" data-nama="${esc(p.nama)}">Duplikasi</button>
            ${profiles.length > 1 ? `<button class="btn btn-danger-outline btn-sm" data-pact="del" data-id="${esc(p.id)}" data-nama="${esc(p.nama)}">Hapus</button>` : ""}
          </div>
        </td>
      `;
      tbody.appendChild(tr);
    });

    tbody.querySelectorAll("button[data-pact]").forEach((btn) => {
      btn.addEventListener("click", async () => {
        const id = btn.dataset.id;
        const nama = btn.dataset.nama || id;
        const act = btn.dataset.pact;
        try {
          if (act === "switch") {
            const res = await api("/api/profiles/active", { method: "POST", body: JSON.stringify({ id }) });
            qaBannerDismissedFor = "";
            applyState(res);
            toast(`Berpindah ke profil pegawai: ${res.data.profile.nama}`, "success");
          } else if (act === "dup") {
            const newNama = prompt(`Nama pegawai baru untuk salinan dari "${nama}":`, `${nama} (Baru)`);
            if (!newNama) return;
            const newNIP = prompt("NIP pegawai baru (opsional, 18 digit tanpa spasi):", "") || "";
            const res = await api(`/api/profiles/${encodeURIComponent(id)}/duplicate`, {
              method: "POST",
              body: JSON.stringify({ nama: newNama, nip: newNIP }),
            });
            qaBannerDismissedFor = "";
            applyState(res);
            toast(`Profil baru "${newNama}" berhasil dibuat & diaktifkan!`, "success");
          } else if (act === "del") {
            if (!confirm(`Hapus profil pegawai "${nama}" beserta seluruh laporan bulanannya? (Sebaiknya backup terlebih dahulu.)`)) return;
            const res = await api(`/api/profiles/${encodeURIComponent(id)}`, { method: "DELETE" });
            applyState(res);
            toast(`Profil "${nama}" dihapus.`, "success");
          }
        } catch (e) {
          toast("Gagal memproses profil: " + e.message, "error");
        }
      });
    });
  }

  function openNewProfileModal() {
    const active = getActiveReport();
    $("np-nama").value = "";
    $("np-nip").value = "";
    $("np-pangkat").value = "";
    $("np-jabatan").value = "";
    $("np-unit").value = (state && state.data && state.data.profile && state.data.profile.unit_kerja) || "Pengadilan Negeri Pagar Alam Kelas II";
    $("np-kota").value = (state && state.data && state.data.profile && state.data.profile.kota) || "Pagar Alam";
    $("np-pj-nama").value = "";
    $("np-pj-nip").value = "";
    $("np-bulan").value = active ? active.bulan : (new Date().getMonth() + 1);
    $("np-tahun").value = active ? active.tahun : new Date().getFullYear();

    const srcSel = $("np-clone-source");
    srcSel.innerHTML = `<option value="blank">Mulai Kosong (Siap Edit Kegiatan &amp; Indikator Baru)</option>`;
    ((state && state.profile_summaries) || []).forEach((p) => {
      srcSel.innerHTML += `<option value="${esc(p.id)}">Salin Template Kegiatan dari: ${esc(p.nama)}</option>`;
    });
    $("modal-new-profile").classList.remove("hidden");
  }

  function formatBytes(bytes) {
    const n = Number(bytes) || 0;
    if (n < 1024) return `${n} B`;
    if (n < 1024 * 1024) return `${(n / 1024).toFixed(1)} KB`;
    return `${(n / (1024 * 1024)).toFixed(2)} MB`;
  }

  function backupKindInfo(kind) {
    switch (kind) {
      case "monthly": return { label: "Bulanan", cls: "bk-kind-monthly" };
      case "pre-update": return { label: "Pra-Update", cls: "bk-kind-pre-update" };
      case "pre-restore": return { label: "Pra-Restore", cls: "bk-kind-pre-restore" };
      default: return { label: "Manual", cls: "bk-kind-manual" };
    }
  }

  async function loadBackupsList() {
    const tbody = $("backups-tbody");
    if (!tbody) return;
    try {
      const res = await api("/api/backups");
      if ($("meta-vault-dir") && res.vault_dir) $("meta-vault-dir").textContent = res.vault_dir;
      if ($("meta-backup-dir") && res.backup_dir) $("meta-backup-dir").textContent = res.backup_dir;
      renderBackupsTable(res.backups || []);
    } catch (e) {
      tbody.innerHTML = `<tr><td colspan="6" style="color:#b91c1c">Gagal memuat daftar backup: ${esc(e.message)}</td></tr>`;
    }
  }

  function renderBackupsTable(backups) {
    const tbody = $("backups-tbody");
    if (!tbody) return;
    if (!backups.length) {
      tbody.innerHTML = `<tr><td colspan="6" style="text-align:center;color:#64748b">Belum ada snapshot backup. Simpan laporan atau klik "Simpan Backup Bulan Aktif".</td></tr>`;
      return;
    }
    tbody.innerHTML = backups.map((b) => {
      const ki = backupKindInfo(b.kind);
      return `
        <tr>
          <td><span class="bk-kind-pill ${ki.cls}">${esc(ki.label)}</span></td>
          <td>
            <strong>${esc(b.period || "Semua")}</strong>
            <div class="hint" style="margin:2px 0 0">${esc(b.note || b.filename)}</div>
          </td>
          <td><code>v${esc(b.app_version || "?")}</code></td>
          <td>${b.profile_count || 1} prof / ${b.report_count || 0} lap<div class="hint" style="margin:2px 0 0">${formatBytes(b.size_bytes)}</div></td>
          <td>${esc(formatTimestamp(b.created_at))}</td>
          <td>
            <div class="btn-row">
              <button class="btn btn-primary btn-sm" data-bkact="restore" data-id="${esc(b.id)}">↺ Pulihkan</button>
              <a class="btn btn-outline btn-sm" href="/api/backups/${encodeURIComponent(b.id)}/download">⬇ Unduh</a>
              <button class="btn btn-danger-outline btn-sm" data-bkact="del" data-id="${esc(b.id)}">Hapus</button>
            </div>
          </td>
        </tr>
      `;
    }).join("");

    tbody.querySelectorAll("button[data-bkact]").forEach((btn) => {
      btn.addEventListener("click", async () => {
        const id = btn.dataset.id;
        const act = btn.dataset.bkact;
        try {
          if (act === "restore") {
            if (!confirm(`Pulihkan seluruh data dari snapshot "${id}"?\n\nKondisi saat ini akan dicadangkan otomatis terlebih dahulu (pre-restore).`)) return;
            const res = await api(`/api/backups/${encodeURIComponent(id)}/restore`, { method: "POST" });
            applyState(res);
            renderBackupsTable(res.backups || []);
            toast(`Berhasil memulihkan data dari ${id}!`, "success");
          } else if (act === "del") {
            if (!confirm(`Hapus snapshot backup "${id}"?`)) return;
            const res = await api(`/api/backups/${encodeURIComponent(id)}`, { method: "DELETE" });
            renderBackupsTable(res.backups || []);
            toast(`Backup ${id} dihapus.`, "success");
          }
        } catch (e) {
          toast("Gagal memproses backup: " + e.message, "error");
        }
      });
    });
  }

  function wireEvents() {
    populateMonthSelect($("rep-bulan"));
    populateMonthSelect($("new-bulan"));
    if ($("np-bulan")) populateMonthSelect($("np-bulan"));

    document.querySelectorAll(".nav-item").forEach((btn) => {
      btn.addEventListener("click", () => switchTab(btn.dataset.tab));
    });

    $("btn-goto-ai").addEventListener("click", () => switchTab("ai"));

    // Multi-Profil Pegawai
    if ($("profile-selector")) {
      $("profile-selector").addEventListener("change", async (e) => {
        const id = e.target.value;
        if (!id) return;
        try {
          const res = await api("/api/profiles/active", { method: "POST", body: JSON.stringify({ id }) });
          qaBannerDismissedFor = "";
          applyState(res);
          toast(`Berpindah ke profil pegawai: ${res.data.profile.nama}`, "success");
        } catch (err) {
          toast("Gagal berpindah profil: " + err.message, "error");
        }
      });
    }
    if ($("btn-sidebar-new-profile")) {
      $("btn-sidebar-new-profile").addEventListener("click", openNewProfileModal);
    }
    if ($("btn-open-new-profile")) {
      $("btn-open-new-profile").addEventListener("click", openNewProfileModal);
    }
    if ($("btn-confirm-new-profile")) {
      $("btn-confirm-new-profile").addEventListener("click", async () => {
        const nama = $("np-nama").value.trim();
        if (!nama) {
          toast("Nama pegawai wajib diisi.", "error");
          $("np-nama").focus();
          return;
        }
        const cloneVal = $("np-clone-source").value;
        const payload = {
          profile: {
            nama,
            nip: $("np-nip").value.trim(),
            pangkat_gol: $("np-pangkat").value.trim(),
            jabatan: $("np-jabatan").value.trim(),
            unit_kerja: $("np-unit").value.trim(),
            kota: $("np-kota").value.trim(),
          },
          pejabat_penilai: {
            nama: $("np-pj-nama").value.trim(),
            nip: $("np-pj-nip").value.trim(),
          },
          clone_from_profile_id: cloneVal === "blank" ? "" : cloneVal,
          tahun: Number($("np-tahun").value) || new Date().getFullYear(),
          bulan: Number($("np-bulan").value) || (new Date().getMonth() + 1),
        };
        try {
          const res = await api("/api/profiles", { method: "POST", body: JSON.stringify(payload) });
          $("modal-new-profile").classList.add("hidden");
          qaBannerDismissedFor = "";
          applyState(res);
          switchTab(cloneVal === "blank" ? "master" : "laporan");
          toast(`Profil pegawai "${res.data.profile.nama}" berhasil dibuat & diaktifkan!`, "success");
        } catch (err) {
          toast("Gagal membuat profil baru: " + err.message, "error");
        }
      });
    }
    if ($("btn-create-monthly-backup")) {
      $("btn-create-monthly-backup").addEventListener("click", async () => {
        try {
          const period = (draftReport && draftReport.id) || "";
          const res = await api("/api/backups", {
            method: "POST",
            body: JSON.stringify({ kind: "monthly", period }),
          });
          renderBackupsTable(res.backups || []);
          toast(`Snapshot backup bulanan ${period || ""} tersimpan aman di Vault!`, "success");
        } catch (err) {
          toast("Gagal membuat backup bulanan: " + err.message, "error");
        }
      });
    }

    $("report-selector").addEventListener("change", async (e) => {
      try {
        const res = await api("/api/reports/active", { method: "POST", body: JSON.stringify({ id: e.target.value }) });
        applyState(res);
      } catch (err) {
        toast(err.message, "error");
      }
    });

    $("btn-auto-date").addEventListener("click", () => {
      const b = Number($("rep-bulan").value);
      const t = Number($("rep-tahun").value);
      const kota = (draftReport && draftReport.pegawai.kota) || "Pagar Alam";
      $("rep-tanggal-ttd").value = defaultTanggalTTD(kota, t, b);
    });

    if ($("btn-auto-pk-date")) {
      $("btn-auto-pk-date").addEventListener("click", () => {
        const t = (draftReport && draftReport.tahun) || Number($("rep-tahun").value) || new Date().getFullYear();
        const kota = $("prof-kota").value.trim() || (draftReport && draftReport.pegawai.kota) || "Pagar Alam";
        $("prof-tanggal-pk").value = defaultTanggalPK(kota, t);
        toast("Diisi tanggal awal tahun PK (" + $("prof-tanggal-pk").value + "). Klik Simpan Profil untuk menyimpan.", "success");
      });
    }

    $("btn-save-report").addEventListener("click", saveCurrentReport);
    $("btn-save-report-bottom").addEventListener("click", saveCurrentReport);

    const doDownload = () => {
      if (!draftReport) return;
      window.location.href = `/api/reports/${encodeURIComponent(draftReport.id)}/excel`;
      toast("File Excel sedang dibuat dan diunduh...", "success");
    };
    $("btn-download-excel").addEventListener("click", doDownload);
    $("btn-download-excel-bottom").addEventListener("click", doDownload);

    $("btn-save-output").addEventListener("click", async () => {
      if (!draftReport) return;
      try {
        const res = await api(`/api/reports/${encodeURIComponent(draftReport.id)}/save-excel`, { method: "POST" });
        toast(`Tersimpan di: ${res.path}`, "success");
      } catch (e) {
        toast(e.message, "error");
      }
    });

    // AI Tab
    $("ai-user-note").addEventListener("input", () => {
      clearTimeout(window.__pmTimer);
      window.__pmTimer = setTimeout(refreshPromptMaster, 250);
    });
    $("btn-build-prompt").addEventListener("click", refreshPromptMaster);

    document.querySelectorAll(".chip[data-example]").forEach((ch) => {
      ch.addEventListener("click", () => {
        const t = ch.dataset.example;
        if (t === "realisasi") {
          $("ai-user-note").value = "Laporan Januari 2027. Penggeledahan 3 surat, penyitaan 14 surat, perpanjangan penahanan 10 surat, pidana biasa 12 dokumen, pidana anak 1 dokumen, lalu lintas 125 dokumen.";
        } else if (t === "ubah") {
          $("ai-user-note").value = "Ubah target kegiatan lalu lintas (K6) menjadi 100 dokumen dan simpan ke template master agar berlaku bulan depan.";
        } else if (t === "tambah") {
          $("ai-user-note").value = "Tambahkan kegiatan baru di IND-2: 'Mengarsipkan salinan putusan perkara pidana ke direktori lokal', target 10 dokumen, realisasi 8 dokumen. Simpan ke master.";
        } else {
          $("ai-user-note").value = "";
        }
        refreshPromptMaster();
      });
    });

    $("btn-copy-prompt").addEventListener("click", async () => {
      const text = $("ai-prompt-output").value;
      try {
        await navigator.clipboard.writeText(text);
        toast("Prompt Master disalin! Tempelkan ke ChatGPT / Gemini / Claude.", "success");
      } catch {
        $("ai-prompt-output").select();
        document.execCommand("copy");
        toast("Prompt Master disalin!", "success");
      }
    });

    $("btn-clear-ai-resp").addEventListener("click", () => {
      $("ai-raw-response").value = "";
      $("ai-preview-card").classList.add("hidden");
    });

    $("btn-preview-ai").addEventListener("click", async () => {
      const raw = $("ai-raw-response").value.trim();
      if (!raw) return toast("Tempel balasan JSON dari AI terlebih dahulu", "error");
      try {
        const prev = await api("/api/ai/preview", {
          method: "POST",
          body: JSON.stringify({ report_id: draftReport.id, raw_ai_output: raw }),
        });
        lastPreviewRaw = raw;
        renderAIPreview(prev);
        toast("Pratinjau diff berhasil dibuat!", "success");
      } catch (e) {
        toast("Gagal memproses JSON AI: " + e.message, "error");
      }
    });

    $("btn-apply-ai").addEventListener("click", async () => {
      const raw = $("ai-raw-response").value.trim() || lastPreviewRaw;
      if (!raw) return toast("Tidak ada JSON AI untuk diterapkan", "error");
      try {
        const res = await api("/api/ai/apply", {
          method: "POST",
          body: JSON.stringify({
            report_id: draftReport.id,
            raw_ai_output: raw,
            also_update_master: $("ai-save-to-master").checked,
          }),
        });
        applyState(res);
        $("ai-preview-card").classList.add("hidden");
        toast(`Berhasil diterapkan ke periode ${res.applied_id}!`, "success");
        switchTab("laporan");
      } catch (e) {
        toast("Gagal menerapkan: " + e.message, "error");
      }
    });

    $("btn-send-direct-ai").addEventListener("click", async () => {
      const note = $("ai-user-note").value.trim();
      if (!note) return toast("Tulis catatan realisasi / perintah terlebih dahulu", "error");
      const btn = $("btn-send-direct-ai");
      const oldTxt = btn.textContent;
      btn.textContent = "⏳ Menghubungi AI...";
      btn.disabled = true;
      try {
        const res = await api("/api/ai/direct", {
          method: "POST",
          body: JSON.stringify({ report_id: draftReport.id, user_note: note }),
        });
        $("ai-raw-response").value = res.raw_response || "";
        if (res.preview) {
          lastPreviewRaw = res.raw_response;
          renderAIPreview(res.preview);
          toast("Respons AI diterima & siap di-review!", "success");
        } else {
          toast("Respons diterima, tetapi perlu diperiksa: " + (res.parse_error || ""), "error");
        }
      } catch (e) {
        toast(e.message, "error");
      } finally {
        btn.textContent = oldTxt;
        btn.disabled = false;
      }
    });

    // Master Tab
    $("btn-add-indikator").addEventListener("click", () => {
      const nextN = draftMaster.length + 1;
      const sasaran = (draftMaster[0] && draftMaster[0].sasaran_kegiatan) || "";
      draftMaster.push({
        kode: `IND-${nextN}`,
        nama: "Indikator Kinerja Baru",
        sasaran_kegiatan: sasaran,
        pk_target_mutu: 100,
        pk_target_kuantitas: 0,
        pk_satuan: "Dokumen",
        pk_bulan_checklist: Array(12).fill(true),
        pk_pagu_anggaran: "",
        kegiatan: [],
      });
      renderMasterTab();
    });

    $("btn-save-master").addEventListener("click", async () => {
      try {
        const res = await api("/api/master", {
          method: "PUT",
          body: JSON.stringify({
            master_indikator: draftMaster,
            apply_to_active: $("chk-apply-master-active").checked,
          }),
        });
        applyState(res);
        toast("Master kegiatan & indikator berhasil disimpan!", "success");
      } catch (e) {
        toast(e.message, "error");
      }
    });

    // Profil & PK Tab
    $("btn-save-profile").addEventListener("click", async () => {
      const profile = {
        nama: $("prof-nama").value.trim(),
        nip: $("prof-nip").value.trim(),
        pangkat_gol: $("prof-pangkat").value.trim(),
        jabatan: $("prof-jabatan").value.trim(),
        unit_kerja: $("prof-unit").value.trim(),
        unit_kerja_singkat: $("prof-unit-singkat").value.trim(),
        kota: $("prof-kota").value.trim(),
      };
      const pejabat_penilai = { nama: $("pj-nama").value.trim(), nip: $("pj-nip").value.trim() };
      const atasan_penilai = { nama: $("at-nama").value.trim(), nip: $("at-nip").value.trim() };
      const sk_header = {
        baris1: $("sk-b1").value.trim(),
        baris2: $("sk-b2").value.trim(),
        nomor: $("sk-nomor").value.trim(),
        tanggal: $("sk-tgl").value.trim(),
      };
      try {
        if (draftReport && $("chk-sync-profile-active").checked) {
          draftReport.tanggal_pk = $("prof-tanggal-pk").value.trim();
          await api(`/api/reports/${encodeURIComponent(draftReport.id)}`, {
            method: "PUT",
            body: JSON.stringify({ report: draftReport, also_update_master: false }),
          });
        }
        const res = await api("/api/profile", {
          method: "PUT",
          body: JSON.stringify({
            profile, pejabat_penilai, atasan_penilai, sk_header,
            sync_active: $("chk-sync-profile-active").checked,
          }),
        });
        applyState(res);
        toast("Profil & tanda tangan berhasil disimpan!", "success");
      } catch (e) {
        toast(e.message, "error");
      }
    });

    if ($("btn-calc-pk-targets")) {
      $("btn-calc-pk-targets").addEventListener("click", () => {
        if (!draftReport) return;
        let updated = 0;
        (draftReport.indikator || []).forEach((ind) => {
          const activeMonths = (ind.pk_bulan_checklist || []).filter(Boolean).length;
          const monthlySum = (ind.kegiatan || []).reduce((acc, k) => acc + (Number(k.target) || 0), 0);
          ind.pk_target_kuantitas = Math.round(monthlySum * activeMonths);
          updated++;
        });
        renderProfilAndPKTab();
        toast(`Target tahunan ${updated} indikator dihitung otomatis (total target bulanan × bulan tercentang). Klik Simpan Data PK.`, "success");
      });
    }
    $("btn-save-pk").addEventListener("click", () => {
      const saveMaster = $("chk-save-pk-master") ? $("chk-save-pk-master").checked : false;
      saveCurrentReport(saveMaster);
    });
    $("btn-add-rekap-extra").addEventListener("click", () => {
      if (!draftReport) return;
      if (!draftReport.rekap_extra) draftReport.rekap_extra = [];
      draftReport.rekap_extra.push({ nama: "", nip: "", ak: 0, jabatan: "", capaian: 0, keterangan: "" });
      renderProfilAndPKTab();
    });
    $("btn-save-rekap-extra").addEventListener("click", saveCurrentReport);

    // Settings
    $("btn-save-prompt-cfg").addEventListener("click", async () => {
      try {
        const res = await api("/api/prompt-config", {
          method: "PUT",
          body: JSON.stringify({
            custom_system_rules: $("cfg-system-rules").value,
            api_provider: $("cfg-provider").value,
            api_model: $("cfg-model").value.trim(),
            api_key: $("cfg-apikey").value.trim(),
            api_endpoint: $("cfg-endpoint").value.trim(),
          }),
        });
        applyState(res);
        toast("Pengaturan Prompt Master & API disimpan!", "success");
      } catch (e) {
        toast(e.message, "error");
      }
    });

    $("btn-export-backup").addEventListener("click", () => {
      window.location.href = "/api/backup";
    });
    $("input-restore-file").addEventListener("change", async (e) => {
      const file = e.target.files[0];
      if (!file) return;
      try {
        const text = await file.text();
        const res = await api("/api/restore", { method: "POST", body: text });
        applyState(res);
        if (Array.isArray(res.backups)) renderBackupsTable(res.backups);
        toast("Backup berhasil dipulihkan!", "success");
      } catch (err) {
        toast("Gagal restore: " + err.message, "error");
      } finally {
        e.target.value = "";
      }
    });

    // Modal Bulan Baru
    $("btn-new-month").addEventListener("click", openNewMonthModal);
    $("btn-new-month-2").addEventListener("click", openNewMonthModal);
    document.querySelectorAll("[data-close]").forEach((el) => {
      el.addEventListener("click", () => {
        if (el.dataset.close === "modal-wizard") {
          closeWizard();
        } else {
          $(el.dataset.close).classList.add("hidden");
        }
      });
    });
    $("btn-confirm-new-month").addEventListener("click", async () => {
      try {
        const res = await api("/api/reports", {
          method: "POST",
          body: JSON.stringify({
            bulan: Number($("new-bulan").value),
            tahun: Number($("new-tahun").value),
            clone_from_id: $("new-source").value,
            copy_realisasi: $("new-copy-real").checked,
          }),
        });
        qaBannerDismissedFor = "";
        applyState(res);
        $("modal-new-month").classList.add("hidden");
        toast(`Laporan baru ${res.created_id} berhasil dibuat!`, "success");
        switchTab("laporan");
        if (!$("new-copy-real").checked) {
          setTimeout(() => openWizard(true), 250);
        }
      } catch (e) {
        toast(e.message, "error");
      }
    });

    // Interactive Q&A Notification Banner & Wizard
    $("btn-qa-banner-start").addEventListener("click", () => openWizard(true));
    $("btn-qa-banner-fill-target").addEventListener("click", fillAllToTarget);
    $("btn-qa-banner-dismiss").addEventListener("click", () => {
      if (draftReport) qaBannerDismissedFor = draftReport.id;
      $("realisasi-notif-banner").classList.add("hidden");
    });
    $("btn-open-wizard").addEventListener("click", () => openWizard(false));
    $("wiz-btn-prev").addEventListener("click", () => {
      if (wizStep > 0) {
        wizStep--;
        renderWizardStep();
      }
    });
    document.addEventListener("keydown", (e) => {
      const wiz = $("modal-wizard");
      if (!wiz || wiz.classList.contains("hidden")) return;
      if (e.key === "Escape") {
        e.preventDefault();
        closeWizard();
      } else if (e.key === "ArrowLeft" && document.activeElement.tagName !== "INPUT") {
        if (wizStep > 0) { wizStep--; renderWizardStep(); }
      } else if (e.key === "ArrowRight" && document.activeElement.tagName !== "INPUT") {
        if (wizStep < wizItems.length) { wizStep++; renderWizardStep(); }
      }
    });

    // KBBI / BKN Standards Preview & Normalize
    if ($("btn-refresh-std-preview")) {
      $("btn-refresh-std-preview").addEventListener("click", refreshStandardsPreview);
    }
    if ($("btn-apply-std-normalize")) {
      $("btn-apply-std-normalize").addEventListener("click", applyStandardsNormalize);
    }

    // Persistent Print Setup, Writing Standard & Excel Theme (auto-save)
    ["print-paper", "print-orient", "print-fit", "print-standard", "print-theme"].forEach((id) => {
      if ($(id)) $(id).addEventListener("change", savePrintConfig);
    });

    // Quick & Full Sync
    $("btn-sync-quick").addEventListener("click", () => syncReports("active", false));
    $("btn-sync-all-profile").addEventListener("click", () => syncReports("all", false));
    $("btn-sync-all-master").addEventListener("click", () => {
      if (!confirm("Sinkronkan Profil, Penilai, Kop SK, serta Template Master Kegiatan ke SEMUA laporan? (Angka realisasi dengan kode sama tetap dipertahankan.)")) return;
      syncReports("all", true);
    });

    // Update Notification & GitHub Sync
    $("btn-sidebar-check-update").addEventListener("click", () => checkForUpdates(false));
    $("btn-check-update").addEventListener("click", () => checkForUpdates(false));
    if ($("btn-topbar-update")) {
      $("btn-topbar-update").addEventListener("click", () => {
        if (latestUpdateResult && latestUpdateResult.update_available) {
          openUpdateModal(latestUpdateResult);
        } else {
          checkForUpdates(false);
        }
      });
    }
    $("btn-banner-apply-update").addEventListener("click", applyAppUpdate);
    $("btn-apply-update-settings").addEventListener("click", applyAppUpdate);
    if ($("btn-modal-apply-update")) $("btn-modal-apply-update").addEventListener("click", applyAppUpdate);
    $("btn-banner-dismiss").addEventListener("click", () => $("update-banner").classList.add("hidden"));
    $("btn-save-update-cfg").addEventListener("click", async () => {
      try {
        const res = await api("/api/update-config", {
          method: "PUT",
          body: JSON.stringify({
            repo_owner: $("upd-owner").value.trim(),
            repo_name: $("upd-repo").value.trim(),
            branch: $("upd-branch").value.trim(),
            auto_check_on_startup: $("upd-autocheck").checked,
          }),
        });
        applyState(res);
        toast("Konfigurasi pembaruan GitHub disimpan!", "success");
      } catch (e) {
        toast("Gagal menyimpan konfigurasi update: " + e.message, "error");
      }
    });

    // Shutdown
    $("btn-shutdown").addEventListener("click", async () => {
      if (!confirm("Tutup aplikasi PKP Generator?")) return;
      try {
        await api("/api/shutdown", { method: "POST" });
      } catch {}
      document.body.innerHTML = `<div style="display:flex;align-items:center;justify-content:center;height:100vh;font-family:sans-serif;background:#0f172a;color:#fff;text-align:center;"><div><h2>Aplikasi PKP Generator Ditutup</h2><p style="color:#94a3b8">Anda dapat menutup jendela ini.</p></div></div>`;
    });
  }

  async function init() {
    wireEvents();
    try {
      const res = await api("/api/state");
      applyState(res);
      if (res.restored_from_vault) {
        toast("Data laporan & semua profil berhasil dipulihkan otomatis dari Vault Backup Persisten!", "success");
      }
      const ucfg = res.data && res.data.update_config;
      if (!ucfg || ucfg.auto_check_on_startup !== false) {
        setTimeout(() => checkForUpdates(true), 500);
        setInterval(() => checkForUpdates(true), 30 * 60 * 1000);
      } else {
        setTopbarUpdatePill("latest", `v${res.app_version || "1.5.0"}`);
      }
    } catch (e) {
      toast("Gagal memuat data awal: " + e.message, "error");
    }
  }

  init();
})();
