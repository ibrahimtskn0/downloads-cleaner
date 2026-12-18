// app.js: Wails arayüzünün tüm sayfa mantığı. Go tarafı (app.go) sadece
// veri/aksiyon sağlıyor; DOM'u çizmek ve güncellemek burada yapılıyor.

const App = window.go.main.App;

const CATEGORY_DISPLAY_NAME = {
  Images: "Görseller",
  Videos: "Videolar",
  Audio: "Müzik",
  Documents: "Belgeler",
  Archives: "Arşivler",
  Installers: "Kurulum Dosyaları",
  Others: "Diğer",
};

function categoryDisplayName(folder) {
  return CATEGORY_DISPLAY_NAME[folder] || folder;
}

function formatSize(bytes) {
  const kb = 1024, mb = kb * 1024, gb = mb * 1024;
  let v, suffix;
  if (bytes >= gb) { v = bytes / gb; suffix = "GB"; }
  else if (bytes >= mb) { v = bytes / mb; suffix = "MB"; }
  else if (bytes >= kb) { v = bytes / kb; suffix = "KB"; }
  else { return bytes + " B"; }
  return v.toFixed(1).replace(".", ",") + " " + suffix;
}

function fileCountText(n) {
  return n + " dosya";
}

function qs(sel, root) { return (root || document).querySelector(sel); }
function qsa(sel, root) { return Array.from((root || document).querySelectorAll(sel)); }

function showToast(msg) {
  const t = qs("#toast");
  t.textContent = msg;
  t.classList.add("show");
  clearTimeout(showToast._t);
  showToast._t = setTimeout(() => t.classList.remove("show"), 2800);
}

// ---------------------------------------------------------------------
// Uygulama durumu
// ---------------------------------------------------------------------

const state = {
  settings: null,
  folderPath: "",
  scan: null, // ScanState
  previewSearch: "",
  expanded: {}, // kategori -> açık/kapalı
  categories: [],
  selectedCategory: null,
  categoryDetail: null,
  lastResult: null,
};

// ---------------------------------------------------------------------
// Sayfa geçişleri
// ---------------------------------------------------------------------

const EDIT_SUBVIEWS = ["scan", "preview", "result"];

function showPage(page) {
  qsa(".nav-row").forEach((r) => r.classList.toggle("active", r.dataset.page === page));
  qsa("main > .page").forEach((p) => p.classList.add("hidden"));
  if (page === "edit") {
    showEditSubview(state.editSubview || "scan");
  } else {
    qs("#page-" + page).classList.remove("hidden");
  }
  if (page === "categories") renderCategoriesPage();
  if (page === "history") renderHistoryPage();
  if (page === "settings") renderSettingsPage();
}

function showEditSubview(sub) {
  state.editSubview = sub;
  EDIT_SUBVIEWS.forEach((s) => qs("#page-edit-" + s).classList.toggle("hidden", s !== sub));
}

// ---------------------------------------------------------------------
// Düzenle: Tara
// ---------------------------------------------------------------------

function renderFolderBar() {
  qs("#folderPathText").textContent = state.folderPath || "Henüz bir klasör seçilmedi.";
}

function renderScanOptions() {
  const s = state.settings;
  qs("#optSubdirs").checked = !!s.includeSubdirs;
  qs("#optPreserve").checked = !!s.preserveStructure;
  qs("#optSkipHidden").checked = !!s.skipHidden;
  qs("#optSkipHalf").checked = !!s.skipHalfDownloads;
}

async function saveScanOptionsFromUI() {
  state.settings.includeSubdirs = qs("#optSubdirs").checked;
  state.settings.preserveStructure = qs("#optPreserve").checked;
  state.settings.skipHidden = qs("#optSkipHidden").checked;
  state.settings.skipHalfDownloads = qs("#optSkipHalf").checked;
  state.settings = await App.SaveSettings(state.settings);
}

function renderScanSummary() {
  const scan = state.scan;
  const box = qs("#scanSummary");
  const goRow = qs("#goPreviewRow");
  if (!scan || scan.error || scan.totalCount === 0) {
    box.classList.add("hidden");
    goRow.hidden = true;
    qs("#scanStatusText").textContent = scan && scan.error ? "Hata: " + scan.error : (scan ? "Taşınacak dosya bulunamadı." : "");
    return;
  }
  box.classList.remove("hidden");
  goRow.hidden = false;
  qs("#scanStatusText").textContent = "";
  qs("#sumCount").textContent = fileCountText(scan.totalCount);
  qs("#sumSize").textContent = formatSize(scan.totalSize);
  qs("#sumSkipped").textContent = fileCountText(scan.skippedCount);
}

async function doScan() {
  qs("#btnScan").disabled = true;
  qs("#scanStatusText").textContent = "Taranıyor…";
  try {
    state.scan = await App.Scan();
    renderScanSummary();
  } finally {
    qs("#btnScan").disabled = false;
  }
}

// ---------------------------------------------------------------------
// Düzenle: Önizleme
// ---------------------------------------------------------------------

function filteredGroups() {
  const q = state.previewSearch.trim().toLowerCase();
  const groups = (state.scan && state.scan.groups) || [];
  if (!q) return groups;
  return groups
    .map((g) => ({ ...g, Items: (g.Items || []).filter((it) => it.RelPath.toLowerCase().includes(q)) }))
    .filter((g) => g.Items.length > 0);
}

function renderPreview() {
  const host = qs("#previewGroups");
  host.innerHTML = "";
  const groups = filteredGroups();

  for (const g of groups) {
    const allIncluded = g.Items.every((it) => it.Include);
    const someIncluded = g.Items.some((it) => it.Include);
    const open = !!state.expanded[g.Category];

    const wrap = document.createElement("div");
    wrap.className = "cat-group";

    const colorVar = CATEGORY_COLOR_VAR[g.Category] || CATEGORY_COLOR_VAR.Others;
    const header = document.createElement("div");
    header.className = "cat-group-header";
    header.innerHTML = `
      <span class="chev ${open ? "open" : ""}">${iconHTML("chevron")}</span>
      <input type="checkbox" class="group-check" ${allIncluded ? "checked" : ""} ${!allIncluded && someIncluded ? "data-indeterminate='1'" : ""}/>
      <span class="icon-square" style="width:26px;height:26px;flex:0 0 26px;background:color-mix(in srgb, var(${colorVar}) 18%, transparent);color:var(${colorVar})">${iconHTML(CATEGORY_ICON[g.Category] || "others")}</span>
      <span class="cat-group-title">${categoryDisplayName(g.Category)}</span>
      <span class="cat-group-meta">${fileCountText(g.Count)} · ${formatSize(g.Size)}</span>
    `;
    const groupCheck = header.querySelector(".group-check");
    if (groupCheck.dataset.indeterminate) groupCheck.indeterminate = true;
    groupCheck.addEventListener("click", (e) => e.stopPropagation());
    groupCheck.addEventListener("change", async () => {
      state.scan = await App.SetCategoryIncluded(g.Category, groupCheck.checked);
      renderPreview();
      renderPreviewSkip();
    });
    header.addEventListener("click", () => {
      state.expanded[g.Category] = !state.expanded[g.Category];
      renderPreview();
    });
    wrap.appendChild(header);

    if (open) {
      const itemsHost = document.createElement("div");
      itemsHost.className = "cat-group-items";
      for (const item of g.Items) {
        const row = document.createElement("div");
        row.className = "cat-item-row";
        row.innerHTML = `
          <input type="checkbox" ${item.Include ? "checked" : ""}/>
          <span class="relpath" title="${item.RelPath}">${item.RelPath}</span>
          <span class="size">${formatSize(item.Size)}</span>
        `;
        const cb = row.querySelector("input");
        cb.addEventListener("change", async () => {
          state.scan = await App.SetItemIncluded(item.RelPath, cb.checked);
          renderPreview();
        });
        itemsHost.appendChild(row);
      }
      wrap.appendChild(itemsHost);
    }

    host.appendChild(wrap);
  }
}

function renderPreviewSkip() {
  const card = qs("#previewSkipCard");
  const scan = state.scan;
  if (!scan || scan.skippedCount === 0) {
    card.classList.add("hidden");
    return;
  }
  card.classList.remove("hidden");
  card.innerHTML = `${iconHTML("eyeOff")} <span>${fileCountText(scan.skippedCount)} atlanacak (gizli/yarım indirme) · ${formatSize(scan.skippedSize)}</span>`;
}

// ---------------------------------------------------------------------
// Düzenle: Sonuç
// ---------------------------------------------------------------------

function renderResultMoving(progress) {
  qs("#resultMoving").classList.remove("hidden");
  qs("#resultDone").classList.add("hidden");
  if (progress) {
    const pct = progress.total > 0 ? Math.round((progress.done / progress.total) * 100) : 0;
    qs("#resultProgressFill").style.width = pct + "%";
    qs("#resultProgressText").textContent = `${progress.done} / ${progress.total}`;
    qs("#resultCurrentFile").textContent = progress.relPath || "";
  }
}

function renderResultDone(result) {
  qs("#resultMoving").classList.add("hidden");
  qs("#resultDone").classList.remove("hidden");
  qs("#resultHeadline").textContent = `${result.Moved} dosya taşındı`;
  const parts = [];
  if (result.Errors > 0) parts.push(`${result.Errors} hata`);
  if (result.Skipped > 0) parts.push(`${result.Skipped} atlandı (${formatSize(result.SkippedSize)})`);
  qs("#resultSub").textContent = parts.join(" · ");

  const renamedHost = qs("#resultRenamed");
  renamedHost.innerHTML = "";
  if (result.Renamed && result.Renamed.length > 0) {
    const title = document.createElement("div");
    title.className = "muted";
    title.style.marginTop = "10px";
    title.textContent = "Hedefte aynı isim olduğu için yeniden adlandırılanlar:";
    renamedHost.appendChild(title);
    for (const r of result.Renamed) {
      const row = document.createElement("div");
      row.className = "mono";
      row.style.fontSize = "11.5px";
      row.style.color = "var(--muted)";
      row.textContent = `${r.RelOriginal} → ${r.RelFinal}`;
      renamedHost.appendChild(row);
    }
  }
}

async function doMove() {
  showEditSubview("result");
  renderResultMoving({ done: 0, total: 1, relPath: "" });
  try {
    const result = await App.Move();
    state.lastResult = result;
    renderResultDone(result);
    showToast(`${result.Moved} dosya taşındı.`);
  } catch (e) {
    showToast("Taşıma hatası: " + e);
    showEditSubview("preview");
  }
}

// ---------------------------------------------------------------------
// Kategoriler
// ---------------------------------------------------------------------

async function renderCategoriesPage() {
  state.categories = await App.GetState().then((s) => s.categories);
  const list = qs("#categoriesList");
  list.innerHTML = "";
  for (const folder of state.categories) {
    const row = document.createElement("div");
    row.className = "category-list-item" + (state.selectedCategory === folder ? " active" : "");
    const colorVar = CATEGORY_COLOR_VAR[folder] || CATEGORY_COLOR_VAR.Others;
    row.innerHTML = `<span class="dot" style="background:var(${colorVar})"></span><span>${categoryDisplayName(folder)}</span>`;
    row.addEventListener("click", () => selectCategory(folder));
    list.appendChild(row);
  }
  if (state.selectedCategory) {
    await selectCategory(state.selectedCategory);
  } else if (state.categories.length > 0) {
    await selectCategory(state.categories[0]);
  }
}

async function selectCategory(folder) {
  state.selectedCategory = folder;
  qsa(".category-list-item", qs("#categoriesList")).forEach((row, i) => {
    row.classList.toggle("active", state.categories[i] === folder);
  });
  const detail = await App.GetCategoryDetail(folder);
  state.categoryDetail = detail;
  renderCategoryDetail();
}

function renderCategoryDetail() {
  const d = state.categoryDetail;
  const host = qs("#categoryDetail");
  if (!d) { host.innerHTML = '<div class="muted">Soldan bir kategori seçin.</div>'; return; }

  host.innerHTML = "";

  const nameRow = document.createElement("div");
  nameRow.className = "row gap-8";
  nameRow.style.marginBottom = "14px";
  nameRow.innerHTML = `
    <input type="text" id="catFolderName" value="${d.Folder}" ${d.IsOthers ? "disabled" : ""} style="flex:1;font-weight:600" />
    ${!d.IsOthers ? '<button class="btn" id="btnRenameCat">Kaydet</button>' : ""}
    ${!d.IsOthers && !d.IsBuiltin ? '<button class="btn btn-danger-text" id="btnDeleteCat">Sil</button>' : ""}
    ${d.IsBuiltin ? '<button class="btn" id="btnResetCat">Varsayılana dön</button>' : ""}
  `;
  host.appendChild(nameRow);

  const extTitle = document.createElement("div");
  extTitle.className = "muted";
  extTitle.style.marginBottom = "8px";
  extTitle.textContent = "Uzantılar";
  host.appendChild(extTitle);

  const chipRow = document.createElement("div");
  chipRow.className = "row gap-8";
  chipRow.style.flexWrap = "wrap";
  for (const ext of d.Extensions || []) {
    const chip = document.createElement("span");
    chip.className = "chip";
    chip.innerHTML = `${ext}${!d.IsOthers ? "<button data-ext='" + ext + "'>×</button>" : ""}`;
    chipRow.appendChild(chip);
  }
  host.appendChild(chipRow);

  if (!d.IsOthers) {
    const addRow = document.createElement("div");
    addRow.className = "ext-input-row";
    addRow.innerHTML = `<input type="text" id="newExtInput" placeholder=".örnek" /><button class="btn" id="btnAddExt">Ekle</button>`;
    host.appendChild(addRow);

    qs("#btnAddExt", host).addEventListener("click", async () => {
      const input = qs("#newExtInput", host);
      const ext = input.value.trim();
      if (!ext) return;
      try {
        state.categoryDetail = await App.AddExtension(d.Folder, ext);
        renderCategoryDetail();
      } catch (e) {
        showToast(String(e));
      }
    });

    qsa("button[data-ext]", chipRow).forEach((btn) => {
      btn.addEventListener("click", async () => {
        await App.RemoveExtension(btn.dataset.ext);
        state.categoryDetail = await App.GetCategoryDetail(d.Folder);
        renderCategoryDetail();
      });
    });
  }

  const renameBtn = qs("#btnRenameCat", host);
  if (renameBtn) {
    renameBtn.addEventListener("click", async () => {
      const newName = qs("#catFolderName", host).value.trim();
      state.categories = await App.RenameCategory(d.Folder, newName);
      state.selectedCategory = newName || d.Folder;
      renderCategoriesPage();
    });
  }
  const deleteBtn = qs("#btnDeleteCat", host);
  if (deleteBtn) {
    deleteBtn.addEventListener("click", async () => {
      state.categories = await App.DeleteCategory(d.Folder);
      state.selectedCategory = null;
      renderCategoriesPage();
    });
  }
  const resetBtn = qs("#btnResetCat", host);
  if (resetBtn) {
    resetBtn.addEventListener("click", async () => {
      state.categoryDetail = await App.ResetCategoryToDefault(d.Folder);
      renderCategoryDetail();
    });
  }
}

// ---------------------------------------------------------------------
// Geçmiş
// ---------------------------------------------------------------------

async function renderHistoryPage() {
  const batches = (await App.GetHistory()) || [];
  const host = qs("#historyList");
  host.innerHTML = "";
  if (batches.length === 0) {
    host.innerHTML = '<div class="muted" style="padding:16px">Henüz hiçbir taşıma yapılmadı.</div>';
    return;
  }
  batches.slice().reverse().forEach((batch) => {
    const idx = batches.indexOf(batch);
    const row = document.createElement("div");
    row.className = "history-row";
    const when = new Date(batch.time).toLocaleString("tr-TR");
    const sourceLabel = batch.source === "auto" ? "Otomatik" : "Manuel";
    row.innerHTML = `
      <div class="meta">
        <div class="time">${when} · ${sourceLabel}</div>
        <div class="detail">${fileCountText((batch.entries || []).length)} · ${batch.root}</div>
      </div>
      ${batch.undone ? '<span class="badge undone">Geri alındı</span>' : '<button class="btn" data-idx="' + idx + '">Geri al</button>'}
    `;
    host.appendChild(row);
  });
  qsa("button[data-idx]", host).forEach((btn) => {
    btn.addEventListener("click", async () => {
      const idx = parseInt(btn.dataset.idx, 10);
      try {
        const n = await App.UndoBatch(idx);
        showToast(`${n} dosya geri alındı.`);
        renderHistoryPage();
      } catch (e) {
        showToast("Geri alma hatası: " + e);
      }
    });
  });
}

// ---------------------------------------------------------------------
// Ayarlar
// ---------------------------------------------------------------------

function setToggle(el, on) {
  el.classList.toggle("on", !!on);
}

function renderSettingsPage() {
  const s = state.settings;
  setToggle(qs("#setStartWithWindows"), s.startWithWindows);
  setToggle(qs("#setAutoScan"), s.autoScanOnStartup);
  setToggle(qs("#setWarnMissing"), s.warnIfFolderMissing);
  setToggle(qs("#setAutoWatch"), s.autoWatch);
  setToggle(qs("#setWatchTopLevel"), s.watchTopLevelOnly);
  qs("#setWatchDelay").value = String(s.watchDelaySeconds);
  setToggle(qs("#setNotify"), s.notifyOnMove);
  setToggle(qs("#setSkipHidden"), s.skipHidden);
  setToggle(qs("#setSkipHalf"), s.skipHalfDownloads);
  qs("#setHistoryLimit").value = String(s.maxHistoryBatches);
  renderExtraSkipChips();
}

function renderExtraSkipChips() {
  const host = qs("#extraSkipChips");
  host.innerHTML = "";
  for (const ext of state.settings.extraSkipExts || []) {
    const chip = document.createElement("span");
    chip.className = "chip";
    chip.innerHTML = `${ext}<button data-ext="${ext}">×</button>`;
    host.appendChild(chip);
  }
  qsa("button[data-ext]", host).forEach((btn) => {
    btn.addEventListener("click", async () => {
      state.settings.extraSkipExts = (state.settings.extraSkipExts || []).filter((e) => e !== btn.dataset.ext);
      state.settings = await App.SaveSettings(state.settings);
      renderExtraSkipChips();
    });
  });
}

async function saveSetting(mutator) {
  mutator(state.settings);
  state.settings = await App.SaveSettings(state.settings);
}

function wireToggle(id, key) {
  const el = qs(id);
  el.addEventListener("click", async () => {
    const on = !el.classList.contains("on");
    setToggle(el, on);
    await saveSetting((s) => { s[key] = on; });
  });
}

// ---------------------------------------------------------------------
// Klasör bulunamadı diyaloğu
// ---------------------------------------------------------------------

function showFolderMissing(path) {
  qs("#folderMissingText").textContent = `"${path}" artık mevcut değil.`;
  qs("#folderMissingOverlay").classList.remove("hidden");
}
function hideFolderMissing() {
  qs("#folderMissingOverlay").classList.add("hidden");
}

// ---------------------------------------------------------------------
// Olaylar (Go -> JS)
// ---------------------------------------------------------------------

function wireRuntimeEvents() {
  window.runtime.EventsOn("move-progress", (p) => {
    if (state.editSubview === "result") renderResultMoving(p);
  });
  window.runtime.EventsOn("folder-missing", (path) => showFolderMissing(path));
  window.runtime.EventsOn("auto-move", async () => {
    if (state.editSubview === "scan") await doScan();
  });
  window.runtime.EventsOn("rescan-needed", async () => {
    if (state.editSubview === "scan") await doScan();
  });
  window.runtime.EventsOn("notify", (payload) => {
    showToast(payload.title + (payload.body ? " · " + payload.body : ""));
  });
}

// ---------------------------------------------------------------------
// Başlangıç
// ---------------------------------------------------------------------

function renderStaticIcons() {
  qs("#brandIcon").innerHTML = iconHTML("folder");
  qs('.nav-row[data-page="edit"] .nav-ico').innerHTML = iconHTML("edit");
  qs('.nav-row[data-page="categories"] .nav-ico').innerHTML = iconHTML("tag");
  qs('.nav-row[data-page="history"] .nav-ico').innerHTML = iconHTML("history");
  qs('.nav-row[data-page="settings"] .nav-ico').innerHTML = iconHTML("settings");
  qs(".search-ico").innerHTML = iconHTML("search");
}

function wireStaticEvents() {
  qsa(".nav-row").forEach((row) => row.addEventListener("click", () => showPage(row.dataset.page)));

  qs("#optSubdirs").addEventListener("change", saveScanOptionsFromUI);
  qs("#optPreserve").addEventListener("change", saveScanOptionsFromUI);
  qs("#optSkipHidden").addEventListener("change", saveScanOptionsFromUI);
  qs("#optSkipHalf").addEventListener("change", saveScanOptionsFromUI);

  qs("#btnUseDownloads").addEventListener("click", async () => {
    const path = await App.UseDownloads();
    if (path) { state.folderPath = path; renderFolderBar(); await doScan(); }
  });
  qs("#btnChooseFolder").addEventListener("click", async () => {
    const path = await App.PickFolder();
    if (path) {
      state.scan = await App.SetFolder(path);
      state.folderPath = state.scan.folderPath;
      renderFolderBar();
      renderScanSummary();
    }
  });
  qs("#btnScan").addEventListener("click", doScan);
  qs("#btnGoPreview").addEventListener("click", () => {
    showEditSubview("preview");
    renderPreview();
    renderPreviewSkip();
  });
  qs("#previewSearch").addEventListener("input", (e) => {
    state.previewSearch = e.target.value;
    renderPreview();
  });
  qs("#btnBackToScan").addEventListener("click", () => showEditSubview("scan"));
  qs("#btnMove").addEventListener("click", doMove);
  qs("#btnUndoResult").addEventListener("click", async () => {
    try {
      const n = await App.UndoLast();
      showToast(`${n} dosya geri alındı.`);
    } catch (e) {
      showToast("Geri alma hatası: " + e);
    }
  });
  qs("#btnBackToEdit").addEventListener("click", async () => {
    showEditSubview("scan");
    await doScan();
  });

  qs("#btnNewCategory").addEventListener("click", async () => {
    const name = await App.CreateCategory();
    state.selectedCategory = name;
    await selectCategory(name);
  });
  qs("#btnImportCats").addEventListener("click", async () => {
    state.categories = await App.ImportCategories();
    renderCategoriesPage();
  });
  qs("#btnExportCats").addEventListener("click", () => App.ExportCategories());

  wireToggle("#setStartWithWindows", "startWithWindows");
  wireToggle("#setAutoScan", "autoScanOnStartup");
  wireToggle("#setWarnMissing", "warnIfFolderMissing");
  wireToggle("#setAutoWatch", "autoWatch");
  wireToggle("#setWatchTopLevel", "watchTopLevelOnly");
  wireToggle("#setNotify", "notifyOnMove");
  wireToggle("#setSkipHidden", "skipHidden");
  wireToggle("#setSkipHalf", "skipHalfDownloads");

  qs("#setWatchDelay").addEventListener("change", (e) => saveSetting((s) => { s.watchDelaySeconds = parseInt(e.target.value, 10); }));
  qs("#setHistoryLimit").addEventListener("change", (e) => saveSetting((s) => { s.maxHistoryBatches = parseInt(e.target.value, 10); }));

  qs("#btnAddExtraSkip").addEventListener("click", async () => {
    const input = qs("#extraSkipInput");
    const ext = input.value.trim();
    if (!ext) return;
    input.value = "";
    await saveSetting((s) => {
      s.extraSkipExts = s.extraSkipExts || [];
      if (!s.extraSkipExts.includes(ext)) s.extraSkipExts.push(ext);
    });
    renderExtraSkipChips();
  });

  qs("#btnOpenLog").addEventListener("click", () => App.OpenLogFile());

  qs("#btnFolderMissingOk").addEventListener("click", hideFolderMissing);
  qs("#btnFolderMissingChoose").addEventListener("click", async () => {
    hideFolderMissing();
    const path = await App.PickFolder();
    if (path) {
      state.scan = await App.SetFolder(path);
      state.folderPath = state.scan.folderPath;
      renderFolderBar();
      renderScanSummary();
    }
  });
}

async function init() {
  renderStaticIcons();
  wireStaticEvents();
  wireRuntimeEvents();

  const s = await App.GetState();
  state.settings = s.settings;
  state.folderPath = s.folderPath;

  renderFolderBar();
  renderScanOptions();
  showPage("edit");

  if (state.folderPath && state.settings.autoScanOnStartup) {
    await doScan();
  }
}

window.addEventListener("DOMContentLoaded", init);
