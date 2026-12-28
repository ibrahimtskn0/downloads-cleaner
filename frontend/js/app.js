// app.js: Wails arayüzünün tüm sayfa mantığı. Go tarafı (app.go) sadece
// veri/aksiyon sağlıyor; DOM'u çizmek ve güncellemek burada yapılıyor.
// Bu dosya, gönderilen tasarımın birebir karşılığı olan index.html/
// style.css/icons.js'e göre yazıldı (bkz. PRESET_COLOR_VAR, CATEGORY_ICON,
// iconHTML — icons.js).

// Wails'in window.go/window.runtime bağlamaları, bu script çalışmaya
// başladığı anda henüz hazır olmayabilir (webview tarafında asenkron
// enjekte ediliyor) — bu yüzden en üstte doğrudan "const App =
// window.go.main.App" okumak bazen sessizce patlayıp tüm dosyanın
// çalışmasını engelliyordu. Bunun yerine hazır olana kadar kısa
// aralıklarla bekleyip öyle devam ediyoruz.
let App;

function waitForWails(timeoutMs) {
  timeoutMs = timeoutMs || 8000;
  return new Promise((resolve, reject) => {
    const start = Date.now();
    (function check() {
      if (window.go && window.go.main && window.go.main.App && window.runtime) {
        resolve();
      } else if (Date.now() - start > timeoutMs) {
        reject(new Error("Wails çalışma zamanı zamanında yüklenmedi."));
      } else {
        setTimeout(check, 25);
      }
    })();
  });
}

// Yerleşik 7 kategorinin arayüzde gösterilen Türkçe adı (ui_format.go'daki
// categoryDisplayNames ile aynı). Kullanıcının Ayarlar/Kategoriler'den
// kalıcı olarak verdiği özel ad varsa (settings.categoryDisplayNames), o
// önceliklidir — app.go'daki categoryDisplayNameFor ile aynı mantık.
const CATEGORY_DISPLAY_NAME = {
  Images: "Görseller",
  Videos: "Videolar",
  Audio: "Müzik",
  Documents: "Belgeler",
  Archives: "Arşivler",
  Installers: "Kurulum Dosyaları",
  Others: "Diğer",
};

// app.go'daki builtinCategoryColorIndex ile aynı sıra.
const BUILTIN_COLOR_INDEX = {
  Images: 0,
  Videos: 1,
  Audio: 2,
  Documents: 3,
  Archives: 4,
  Installers: 5,
  Others: 6,
};

function categoryDisplayName(folder) {
  const custom = state.settings && state.settings.categoryDisplayNames;
  if (custom && custom[folder]) return custom[folder];
  return CATEGORY_DISPLAY_NAME[folder] || folder;
}

function categoryColorIndexOf(folder) {
  const custom = state.settings && state.settings.categoryColorIndex;
  if (custom && folder in custom) return custom[folder];
  if (folder in BUILTIN_COLOR_INDEX) return BUILTIN_COLOR_INDEX[folder];
  return 6;
}

function categoryColorVarOf(folder) {
  return categoryColorVar(categoryColorIndexOf(folder));
}

function formatSize(bytes) {
  const kb = 1024, mb = kb * 1024, gb = mb * 1024;
  let v, suffix;
  if (bytes >= gb) { v = bytes / gb; suffix = "GB"; }
  else if (bytes >= mb) { v = bytes / mb; suffix = "MB"; }
  else if (bytes >= kb) { v = bytes / kb; suffix = "KB"; }
  else { return (bytes || 0) + " B"; }
  return v.toFixed(1).replace(".", ",") + " " + suffix;
}

function fileCountText(n) {
  return (n || 0) + " dosya";
}

function relDest(root, destPath) {
  if (!root || !destPath) return "";
  let rel = destPath;
  if (rel.startsWith(root)) rel = rel.slice(root.length);
  return rel.replace(/^[\\/]+/, "");
}

function qs(sel, root) { return (root || document).querySelector(sel); }
function qsa(sel, root) { return Array.from((root || document).querySelectorAll(sel)); }

function esc(s) {
  return String(s == null ? "" : s).replace(/[&<>"']/g, (c) => ({
    "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;",
  }[c]));
}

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
  logPath: "",
  scan: null, // ScanState
  previewSearch: "",
  expanded: {}, // kategori -> açık/kapalı
  editSubview: "scan",
  categories: [],
  selectedCategory: null,
  categoryDetail: null,
  lastResult: null,
  logOpen: false,
  rules: [],
  ruleEditing: null, // düzenlenen kuralın kopyası; null = editör kapalı
  dupScan: null, // FindDuplicates sonucu
  dupSelected: {}, // relPath -> taşınacak mı
};

// ---------------------------------------------------------------------
// Tema
// ---------------------------------------------------------------------

function applyTheme() {
  const theme = (state.settings && state.settings.theme) || "system";
  if (theme === "light" || theme === "dark") {
    document.documentElement.setAttribute("data-theme", theme);
  } else {
    document.documentElement.removeAttribute("data-theme");
  }
}

// ---------------------------------------------------------------------
// Sayfa geçişleri
// ---------------------------------------------------------------------

const EDIT_SUBVIEWS = ["scan", "preview", "result"];

function showPage(page) {
  qsa(".nav-row").forEach((r) => r.classList.toggle("active", r.dataset.page === page));
  qsa("main > .page").forEach((p) => p.classList.add("hidden"));
  state.currentPage = page;
  if (page === "edit") {
    qs("#page-edit-" + state.editSubview).classList.remove("hidden");
    // Başka bir sayfada kural değiştiyse ya da kopyalar taşındıysa, Düzenle
    // sayfasına dönünce tarama sonucunu tazele.
    if (state.scanStale && state.editSubview === "scan" && state.folderPath) {
      state.scanStale = false;
      doScan();
    }
  } else {
    qs("#page-" + page).classList.remove("hidden");
  }
  if (page === "categories") renderCategoriesPage();
  if (page === "history") renderHistoryPage();
  if (page === "rules") renderRulesPage();
  if (page === "duplicates") renderDuplicatesPage();
  if (page === "settings") renderSettingsPage();
}

function showEditSubview(sub) {
  state.editSubview = sub;
  if (state.currentPage !== "edit") return;
  EDIT_SUBVIEWS.forEach((s) => qs("#page-edit-" + s).classList.toggle("hidden", s !== sub));
}

function goToEditSubview(sub) {
  state.editSubview = sub;
  showPage("edit");
}

// ---------------------------------------------------------------------
// Düzenle: Tara
// ---------------------------------------------------------------------

function renderFolderBar() {
  const box = qs("#folderInfo");
  const scan = state.scan;
  const stats = scan && !scan.error
    ? `${fileCountText(scan.totalCount)} · ${formatSize(scan.totalSize)}`
    : "Henüz taranmadı.";
  box.innerHTML = `
    <span class="label">İzlenen klasör</span>
    <span class="path mono" title="${esc(state.folderPath)}">${esc(state.folderPath) || "Henüz bir klasör seçilmedi."}</span>
    <span class="stats">${stats}</span>
  `;
}

function renderScanOptions() {
  const s = state.settings;
  qs("#optSubdirs").checked = !!s.includeSubdirs;
  qs("#optSkipHidden").checked = !!s.skipHidden;
  qs("#optSkipHalf").checked = !!s.skipHalfDownloads;
  qs("#optPreserveStructure").checked = !!s.preserveStructure;
}

async function saveScanOptionsFromUI() {
  state.settings.includeSubdirs = qs("#optSubdirs").checked;
  state.settings.skipHidden = qs("#optSkipHidden").checked;
  state.settings.skipHalfDownloads = qs("#optSkipHalf").checked;
  state.settings.preserveStructure = qs("#optPreserveStructure").checked;
  state.settings = await App.SaveSettings(state.settings);
  renderScanOptions();
  renderSettingsCheckboxes();
  await doScan();
}

function renderCategoryGrid() {
  const grid = qs("#categoryGrid");
  const scan = state.scan;
  const groups = (scan && scan.groups) || [];
  if (!groups.length) {
    grid.innerHTML = `<div class="empty-note">${scan && scan.error ? "Hata: " + esc(scan.error) : "Henüz taranmadı. “Yeniden tara”ya tıkla."}</div>`;
    return;
  }
  grid.innerHTML = groups.map((g) => {
    const colorVar = categoryColorVarOf(g.Category);
    const icon = CATEGORY_ICON[g.Category] || "others";
    return `
      <div class="category-card">
        <div class="top-row">
          <span class="icon-square" style="background:color-mix(in srgb, var(${colorVar}) 18%, transparent);color:var(${colorVar})">${iconHTML(icon)}</span>
          <span class="count">${g.Count}</span>
        </div>
        <span class="name">${esc(categoryDisplayName(g.Category))}</span>
        <span class="detail">${formatSize(g.Size)}</span>
      </div>
    `;
  }).join("");
}

function renderReadyBar() {
  const scan = state.scan;
  const total = scan && !scan.error ? scan.totalCount : 0;
  qs("#readyTitle").textContent = `${fileCountText(total)} taşımaya hazır`;
  qs("#btnGoPreview").disabled = !total;
}

function renderScanPage() {
  renderFolderBar();
  renderCategoryGrid();
  renderReadyBar();
}

async function doScan() {
  qs("#btnRescan").disabled = true;
  try {
    state.scan = await App.Scan();
    renderScanPage();
  } finally {
    qs("#btnRescan").disabled = false;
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
  const host = qs("#previewList");
  host.innerHTML = "";
  const groups = filteredGroups();
  const root = state.scan ? state.scan.root : "";

  if (!groups.length) {
    host.innerHTML = '<div class="empty-note">Gösterilecek dosya yok.</div>';
    return;
  }

  for (const g of groups) {
    const allIncluded = g.Items.every((it) => it.Include);
    const someIncluded = g.Items.some((it) => it.Include);
    const open = !!state.expanded[g.Category];
    const colorVar = categoryColorVarOf(g.Category);

    const wrap = document.createElement("div");
    wrap.className = "cat-group";

    const header = document.createElement("div");
    header.className = "cat-group-header";
    header.innerHTML = `
      <span class="chev ${open ? "open" : ""}">${iconHTML("chevron")}</span>
      <input type="checkbox" class="group-check" ${allIncluded ? "checked" : ""}/>
      <span class="icon-square" style="width:26px;height:26px;flex:0 0 26px;background:color-mix(in srgb, var(${colorVar}) 18%, transparent);color:var(${colorVar})">${iconHTML(CATEGORY_ICON[g.Category] || "others")}</span>
      <span class="name">${esc(categoryDisplayName(g.Category))}</span>
      <span class="meta">${fileCountText(g.Count)} · ${formatSize(g.Size)}</span>
      <span class="target mono">${esc(g.Category)}/</span>
    `;
    const groupCheck = header.querySelector(".group-check");
    if (!allIncluded && someIncluded) groupCheck.indeterminate = true;
    groupCheck.addEventListener("click", (e) => e.stopPropagation());
    groupCheck.addEventListener("change", async () => {
      state.scan = await App.SetCategoryIncluded(g.Category, groupCheck.checked);
      renderPreview();
      renderPreviewSelectedTitle();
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
        row.className = "cat-item-row" + (item.Include ? "" : " excluded");
        row.innerHTML = `
          <input type="checkbox" ${item.Include ? "checked" : ""}/>
          <span class="name" title="${esc(item.RelPath)}">${esc(item.RelPath)}</span>
          <span class="size">${formatSize(item.Size)}</span>
          <span class="target mono">${esc(relDest(root, item.DestPath))}</span>
        `;
        const cb = row.querySelector("input");
        cb.addEventListener("change", async () => {
          state.scan = await App.SetItemIncluded(item.RelPath, cb.checked);
          renderPreview();
          renderPreviewSelectedTitle();
        });
        itemsHost.appendChild(row);
      }
      wrap.appendChild(itemsHost);
    }

    host.appendChild(wrap);
  }
}

function renderPreviewSelectedTitle() {
  const scan = state.scan;
  const groups = (scan && scan.groups) || [];
  let count = 0, size = 0;
  for (const g of groups) {
    for (const it of g.Items || []) {
      if (it.Include) { count++; size += it.Size; }
    }
  }
  let text = `${fileCountText(count)} · ${formatSize(size)} seçili`;
  if (scan && scan.skippedCount > 0) {
    text += ` · ${fileCountText(scan.skippedCount)} atlanacak (gizli/yarım indirme)`;
  }
  qs("#previewSelectedTitle").textContent = text;
  qs("#btnMove").disabled = count === 0;
}

// ---------------------------------------------------------------------
// Düzenle: Sonuç
// ---------------------------------------------------------------------

function renderResultProgress(done, total, relPath) {
  const pct = total > 0 ? Math.round((done / total) * 100) : 0;
  qs("#resultProgressFill").style.width = pct + "%";
  qs("#resultCountLine").textContent = `${done} / ${total} taşınıyor…`;
  qs("#resultSizeLine").textContent = "";
  qs("#resultCurrentFile").textContent = relPath || "";
}

function renderResultDone(result) {
  qs("#resultSubtitle").textContent = `${result.Root || ""}`;
  qs("#resultCountLine").textContent = `${result.Moved} dosya taşındı`;
  qs("#resultSizeLine").textContent = formatSize(result.MovedSize);
  qs("#resultProgressFill").style.width = "100%";
  qs("#resultCurrentFile").textContent = "";

  const stats = [
    { label: "Taşınan", num: result.Moved },
    { label: "Hata", num: result.Errors || 0 },
    { label: "Atlanan", num: result.Skipped || 0 },
    { label: "Yeniden adlandırılan", num: (result.Renamed || []).length },
  ];
  qs("#resultStatGrid").innerHTML = stats.map((s) => `
    <div class="stat-card"><span class="num">${s.num}</span><span class="label">${s.label}</span></div>
  `).join("");

  const renamedCard = qs("#resultRenamedCard");
  const renamed = result.Renamed || [];
  renamedCard.classList.toggle("hidden", renamed.length === 0);
  qs("#resultRenamedList").innerHTML = renamed.map((r) => `
    <div class="renamed-row">
      <span title="${esc(r.RelOriginal)}">${esc(r.RelOriginal)}</span>
      <span class="arrow">${iconHTML("arrowRight")}</span>
      <span class="new-name" title="${esc(r.RelFinal)}">${esc(r.RelFinal)}</span>
    </div>
  `).join("");

  const seconds = (result.Duration || 0) / 1e9;
  qs("#resultFooterNote").textContent = `${seconds.toFixed(1).replace(".", ",")} sn · ${state.logPath || ""}`;
}

async function renderLogPane() {
  const lines = (await App.GetLog()) || [];
  qs("#logPane").textContent = lines.length ? lines.join("\n") : "Henüz kayıt yok.";
}

function setLogOpen(open) {
  state.logOpen = open;
  qs("#logPane").classList.toggle("hidden", !open);
  qs("#logChev").style.transform = open ? "rotate(90deg)" : "";
  if (open) renderLogPane();
}

async function doMove() {
  goToEditSubview("result");
  qs("#resultRenamedCard").classList.add("hidden");
  qs("#resultStatGrid").innerHTML = "";
  qs("#resultFooterNote").textContent = "";
  renderResultProgress(0, 1, "");
  setLogOpen(false);
  try {
    const result = await App.Move();
    state.lastResult = result;
    renderResultDone(result);
    showToast(`${result.Moved} dosya taşındı.`);
  } catch (e) {
    showToast("Taşıma hatası: " + e);
    goToEditSubview("preview");
  }
}

// ---------------------------------------------------------------------
// Kategoriler
// ---------------------------------------------------------------------

async function renderCategoriesPage() {
  state.categories = (await App.GetCategories()) || [];
  renderCategoriesList();
  if (state.selectedCategory && state.categories.some((c) => c.folder === state.selectedCategory)) {
    await selectCategory(state.selectedCategory);
  } else if (state.categories.length > 0) {
    await selectCategory(state.categories[0].folder);
  } else {
    state.categoryDetail = null;
    renderCategoryDetail();
  }
}

function renderCategoriesList() {
  const list = qs("#categoriesList");
  const rows = state.categories.map((item) => {
    const colorVar = categoryColorVar(item.colorIndex);
    const icon = CATEGORY_ICON[item.folder] || "others";
    const active = state.selectedCategory === item.folder;
    return `
      <button class="category-list-item ${active ? "active" : ""}" data-folder="${esc(item.folder)}">
        <span class="icon-square" style="background:color-mix(in srgb, var(${colorVar}) 18%, transparent);color:var(${colorVar})">${iconHTML(icon)}</span>
        <span class="name">${esc(item.displayName)}</span>
        <span class="count">${item.count}</span>
      </button>
    `;
  }).join("");
  list.innerHTML = rows + `<button class="add-category-btn" id="btnNewCategory">${iconHTML("plus")}<span>Yeni kategori</span></button>`;

  qsa(".category-list-item", list).forEach((row) => {
    row.addEventListener("click", () => selectCategory(row.dataset.folder));
  });
  qs("#btnNewCategory", list).addEventListener("click", async () => {
    const name = await App.CreateCategory();
    state.selectedCategory = name;
    state.categoryDetail = await App.GetCategoryDetail(name);
    renderCategoryDetail();
  });
}

async function selectCategory(folder) {
  state.selectedCategory = folder;
  qsa(".category-list-item", qs("#categoriesList")).forEach((row) => {
    row.classList.toggle("active", row.dataset.folder === folder);
  });
  state.categoryDetail = await App.GetCategoryDetail(folder);
  renderCategoryDetail();
}

function renderCategoryDetail() {
  const d = state.categoryDetail;
  const host = qs("#categoryDetail");
  if (!d) {
    host.innerHTML = '<div class="muted">Soldan bir kategori seçin ya da yeni kategori ekleyin.</div>';
    return;
  }

  const extGroupHTML = d.isOthers
    ? `<span class="muted">"Diğer" kategorisi, hiçbir kategoriye uymayan tüm dosyaları toplar; uzantı eklenemez.</span>`
    : `
      <span class="label">Uzantılar</span>
      <div class="ext-chips" id="catExtChips">
        ${(d.extensions || []).map((ext) => `<span class="chip chip-ext">${esc(ext)}<button data-ext="${esc(ext)}">×</button></span>`).join("") || '<span class="muted" style="font-size:13px">Henüz uzantı eklenmedi.</span>'}
      </div>
      <div class="ext-add-row">
        <input type="text" id="newExtInput" class="mono" placeholder=".örnek" />
        <button class="btn-secondary" id="btnAddExt">Ekle</button>
      </div>
    `;

  host.innerHTML = `
    <div class="field-grid">
      <div class="field">
        <label>Görünen ad</label>
        <input type="text" id="catDisplayName" value="${esc(d.displayName)}" />
      </div>
      <div class="field">
        <label>Hedef klasör adı</label>
        <input type="text" id="catFolderName" class="mono" value="${esc(d.folder)}" ${d.isOthers ? "disabled" : ""} />
      </div>
    </div>
    <div class="color-group">
      <span class="label">Renk</span>
      <div class="color-swatches" id="catColorSwatches">
        ${PRESET_COLOR_VAR.map((v, idx) => `
          <button class="color-swatch ${idx === d.colorIndex ? "selected" : ""}" data-idx="${idx}"
            style="background:var(${v});${idx === d.colorIndex ? "--swatch-ring:var(" + v + ")" : ""}"></button>
        `).join("")}
      </div>
    </div>
    <div class="ext-group">
      ${extGroupHTML}
    </div>
    <div class="category-actions">
      <button class="btn-primary" id="btnSaveCat">Kaydet</button>
      <span class="grow"></span>
      ${!d.isOthers && !d.isBuiltin ? '<button class="btn-danger-text" id="btnDeleteCat">Sil</button>' : ""}
      ${d.isBuiltin ? '<button class="btn-secondary" id="btnResetCat">Varsayılana dön</button>' : ""}
    </div>
  `;

  qs("#btnSaveCat", host).addEventListener("click", async () => {
    const newFolder = qs("#catFolderName", host).value.trim();
    const newName = qs("#catDisplayName", host).value.trim();
    state.categoryDetail = await App.SaveCategoryFields(d.folder, newFolder || d.folder, newName);
    state.selectedCategory = state.categoryDetail.folder;
    state.categories = await App.GetCategories();
    renderCategoriesList();
    renderCategoryDetail();
    showToast("Kategori kaydedildi.");
  });

  qsa(".color-swatch", host).forEach((btn) => {
    btn.addEventListener("click", async () => {
      state.categoryDetail = await App.SetCategoryColor(d.folder, parseInt(btn.dataset.idx, 10));
      state.categories = await App.GetCategories();
      renderCategoriesList();
      renderCategoryDetail();
    });
  });

  const addExtBtn = qs("#btnAddExt", host);
  if (addExtBtn) {
    addExtBtn.addEventListener("click", async () => {
      const input = qs("#newExtInput", host);
      const ext = input.value.trim();
      if (!ext) return;
      try {
        state.categoryDetail = await App.AddExtension(d.folder, ext);
        state.categories = await App.GetCategories();
        renderCategoriesList();
        renderCategoryDetail();
      } catch (e) {
        showToast(String(e));
      }
    });
  }
  qsa("button[data-ext]", host).forEach((btn) => {
    btn.addEventListener("click", async () => {
      await App.RemoveExtension(btn.dataset.ext);
      state.categoryDetail = await App.GetCategoryDetail(d.folder);
      state.categories = await App.GetCategories();
      renderCategoriesList();
      renderCategoryDetail();
    });
  });

  const deleteBtn = qs("#btnDeleteCat", host);
  if (deleteBtn) {
    deleteBtn.addEventListener("click", async () => {
      state.categories = await App.DeleteCategory(d.folder);
      state.selectedCategory = null;
      renderCategoriesList();
      if (state.categories.length > 0) await selectCategory(state.categories[0].folder);
      else { state.categoryDetail = null; renderCategoryDetail(); }
    });
  }
  const resetBtn = qs("#btnResetCat", host);
  if (resetBtn) {
    resetBtn.addEventListener("click", async () => {
      state.categoryDetail = await App.ResetCategoryToDefault(d.folder);
      state.categories = await App.GetCategories();
      renderCategoriesList();
      renderCategoryDetail();
    });
  }
}

// ---------------------------------------------------------------------
// Kurallar (ad / boyut / yaş) — Go tarafı: rules.go, App.GetRules/SaveRules
// ---------------------------------------------------------------------

// ruleSummary: bir kuralın koşullarını tek satır Türkçe cümleye çevirir.
function ruleSummary(r) {
  const parts = [];
  if (r.namePattern) parts.push(`adı “${r.namePattern}” ile eşleşen`);
  if (r.exts && r.exts.length) parts.push(`uzantısı ${r.exts.join(", ")} olan`);
  if (r.minSizeMB > 0) parts.push(`en az ${String(r.minSizeMB).replace(".", ",")} MB olan`);
  if (r.olderThanDays > 0) parts.push(`${r.olderThanDays} günden eski`);
  return (parts.join(", ") || "koşulsuz") + ` dosyalar → ${r.folder}/`;
}

async function renderRulesPage() {
  state.rules = (await App.GetRules()) || [];
  renderRulesList();
  renderRuleEditor();
}

function renderRulesList() {
  const host = qs("#rulesCard");
  const rules = state.rules;
  if (!rules.length) {
    host.innerHTML = '<div class="history-empty">Henüz kural yok. “Yeni kural” ile ekleyebilirsin.</div>';
    return;
  }
  host.innerHTML = rules.map((r, idx) => `
    <div class="history-row rule-row ${r.enabled ? "" : "disabled"}">
      <span class="toggle ${r.enabled ? "on" : ""}" data-toggle="${idx}" title="Aç / kapat"><span class="knob"></span></span>
      <span class="icon-square" style="background:var(--primary-tint);color:var(--primary)">${iconHTML("filter")}</span>
      <div class="meta">
        <span class="title">${idx + 1}. ${esc(r.name || r.folder)}</span>
        <span class="detail">${esc(ruleSummary(r))}</span>
      </div>
      <button class="icon-btn" data-up="${idx}" title="Yukarı taşı" ${idx === 0 ? "disabled" : ""}>${iconHTML("arrowUp")}</button>
      <button class="icon-btn" data-down="${idx}" title="Aşağı taşı" ${idx === rules.length - 1 ? "disabled" : ""}>${iconHTML("arrowDown")}</button>
      <button class="btn-secondary" data-edit="${idx}">Düzenle</button>
      <button class="btn-danger-text" data-del="${idx}">Sil</button>
    </div>
  `).join("");

  qsa("[data-toggle]", host).forEach((el) => el.addEventListener("click", () => {
    const i = parseInt(el.dataset.toggle, 10);
    const next = state.rules.map((r) => ({ ...r }));
    next[i].enabled = !next[i].enabled;
    saveRules(next);
  }));
  qsa("[data-up]", host).forEach((el) => el.addEventListener("click", () => moveRule(parseInt(el.dataset.up, 10), -1)));
  qsa("[data-down]", host).forEach((el) => el.addEventListener("click", () => moveRule(parseInt(el.dataset.down, 10), 1)));
  qsa("[data-edit]", host).forEach((el) => el.addEventListener("click", () => {
    const i = parseInt(el.dataset.edit, 10);
    state.ruleEditing = { ...state.rules[i], exts: [...(state.rules[i].exts || [])], _index: i };
    renderRuleEditor();
  }));
  qsa("[data-del]", host).forEach((el) => el.addEventListener("click", () => {
    const i = parseInt(el.dataset.del, 10);
    saveRules(state.rules.filter((_, j) => j !== i), "Kural silindi.");
  }));
}

function moveRule(i, delta) {
  const j = i + delta;
  if (j < 0 || j >= state.rules.length) return;
  const next = state.rules.map((r) => ({ ...r }));
  [next[i], next[j]] = [next[j], next[i]];
  saveRules(next);
}

// saveRules: tüm listeyi Go'ya gönderir; Go hatalı kuralı reddederse
// mesajı gösterir ve liste değişmez.
async function saveRules(next, okMessage) {
  try {
    state.rules = (await App.SaveRules(next)) || [];
    if (okMessage) showToast(okMessage);
    renderRulesList();
    if (state.scan) state.scanStale = true;
    return true;
  } catch (e) {
    showToast("Kural kaydedilemedi: " + e);
    return false;
  }
}

function renderRuleEditor() {
  const host = qs("#ruleEditor");
  const r = state.ruleEditing;
  if (!r) {
    host.classList.add("hidden");
    host.innerHTML = "";
    return;
  }
  host.classList.remove("hidden");
  const isNew = r._index == null;
  host.innerHTML = `
    <h2>${isNew ? "Yeni kural" : "Kuralı düzenle"}</h2>
    <div class="field-grid">
      <div class="field">
        <label>Kural adı</label>
        <input type="text" id="ruleName" value="${esc(r.name || "")}" placeholder="Faturalar" />
      </div>
      <div class="field">
        <label>Hedef klasör</label>
        <input type="text" id="ruleFolder" class="mono" value="${esc(r.folder || "")}" placeholder="Faturalar" />
      </div>
      <div class="field">
        <label>Dosya adı (boş = bakma)</label>
        <input type="text" id="rulePattern" class="mono" value="${esc(r.namePattern || "")}" placeholder="fatura  ya da  setup*.exe" />
      </div>
      <div class="field">
        <label>Uzantılar, virgülle (boş = hepsi)</label>
        <input type="text" id="ruleExts" class="mono" value="${esc((r.exts || []).join(", "))}" placeholder=".exe, .msi" />
      </div>
      <div class="field">
        <label>En az boyut, MB (0 = bakma)</label>
        <input type="text" inputmode="decimal" id="ruleMinSize" value="${r.minSizeMB || 0}" />
      </div>
      <div class="field">
        <label>Şundan eski, gün (0 = bakma)</label>
        <input type="text" inputmode="numeric" id="ruleOlder" value="${r.olderThanDays || 0}" />
      </div>
    </div>
    <span class="hint">Adda joker kullanabilirsin: * birden çok karakter, ? tek karakter. Joker yoksa “adında geçiyor mu” diye bakılır. Yaş, dosyanın son değişme tarihine göre hesaplanır.</span>
    <div class="category-actions">
      <button class="btn-primary" id="btnSaveRule">Kaydet</button>
      <button class="btn-secondary" id="btnCancelRule">Vazgeç</button>
    </div>
  `;
  qs("#btnCancelRule", host).addEventListener("click", () => {
    state.ruleEditing = null;
    renderRuleEditor();
  });
  qs("#btnSaveRule", host).addEventListener("click", async () => {
    const num = (id) => parseFloat(String(qs(id, host).value).replace(",", ".")) || 0;
    const edited = {
      id: r.id || "",
      enabled: isNew ? true : !!r.enabled,
      name: qs("#ruleName", host).value.trim(),
      folder: qs("#ruleFolder", host).value.trim(),
      namePattern: qs("#rulePattern", host).value.trim(),
      exts: qs("#ruleExts", host).value.split(/[,\s]+/).map((x) => x.trim()).filter(Boolean),
      minSizeMB: num("#ruleMinSize"),
      olderThanDays: Math.round(num("#ruleOlder")),
    };
    const next = state.rules.map((x) => ({ ...x }));
    if (isNew) next.push(edited);
    else next[r._index] = edited;
    if (await saveRules(next, "Kural kaydedildi.")) {
      state.ruleEditing = null;
      renderRuleEditor();
    }
  });
}

// ---------------------------------------------------------------------
// Kopyalar — Go tarafı: duplicates.go, App.FindDuplicates/MoveDuplicates
// ---------------------------------------------------------------------

function renderDuplicatesPage() {
  renderDupStats();
  renderDupList();
  renderDupBottom();
}

async function doFindDuplicates() {
  const btn = qs("#btnFindDuplicates");
  btn.disabled = true;
  qs("#dupSelectedTitle").textContent = "Aranıyor…";
  try {
    state.dupScan = await App.FindDuplicates();
    state.dupSelected = {};
    for (const g of (state.dupScan.groups || [])) {
      for (const f of g.files) if (!f.keep) state.dupSelected[f.relPath] = true;
    }
    state.expanded = state.expanded || {};
    renderDuplicatesPage();
  } finally {
    btn.disabled = false;
  }
}

function renderDupStats() {
  const d = state.dupScan;
  const host = qs("#dupStatGrid");
  if (!d || d.error) { host.innerHTML = ""; return; }
  const groups = d.groups || [];
  host.innerHTML = `
    <div class="stat-card"><span class="num">${groups.length}</span><span class="label">kopya grubu</span></div>
    <div class="stat-card"><span class="num">${d.extraCount}</span><span class="label">fazla kopya</span></div>
    <div class="stat-card"><span class="num">${formatSize(d.totalWasted)}</span><span class="label">boşa giden alan</span></div>
  `;
}

function renderDupList() {
  const host = qs("#dupList");
  const d = state.dupScan;
  if (!d) {
    host.innerHTML = `<div class="empty-note">“Kopyaları ara” ile ${esc(state.folderPath || "seçili klasör")} içinde aynı dosyaları bul.</div>`;
    return;
  }
  if (d.error) {
    host.innerHTML = `<div class="empty-note">Hata: ${esc(d.error)}</div>`;
    return;
  }
  const groups = d.groups || [];
  if (!groups.length) {
    host.innerHTML = '<div class="empty-note">Kopya dosya bulunamadı. Klasör tertemiz.</div>';
    return;
  }
  host.innerHTML = groups.map((g, gi) => {
    const keep = g.files.find((f) => f.keep) || g.files[0];
    const key = "dup:" + g.hash;
    const open = state.expanded[key] !== false; // varsayılan açık
    const rows = open ? g.files.map((f) => `
      <div class="cat-item-row">
        ${f.keep
          ? '<span class="dup-keep-badge">Asıl</span>'
          : `<input type="checkbox" data-rel="${esc(f.relPath)}" ${state.dupSelected[f.relPath] ? "checked" : ""}/>`}
        <span class="name" title="${esc(f.relPath)}">${esc(f.relPath)}</span>
        <span class="size">${esc(new Date(f.modTime).toLocaleDateString("tr-TR"))}</span>
        <span class="target mono">${f.keep ? "yerinde kalır" : "Duplicates/"}</span>
      </div>`).join("") : "";
    return `
      <div class="cat-group">
        <div class="cat-group-header" data-gkey="${esc(key)}">
          <span class="chev ${open ? "open" : ""}">${iconHTML("chevron")}</span>
          <span class="icon-square" style="width:26px;height:26px;flex:0 0 26px;background:var(--warning-tint);color:var(--warning)">${iconHTML("copy")}</span>
          <span class="name" title="${esc(keep.relPath)}">${esc(keep.relPath)}</span>
          <span class="meta">${g.files.length} dosya · her biri ${formatSize(g.size)}</span>
          <span class="target mono">${formatSize(g.wasted)} boşa</span>
        </div>
        ${open ? `<div class="cat-group-items">${rows}</div>` : ""}
      </div>`;
  }).join("");

  qsa("[data-gkey]", host).forEach((h) => h.addEventListener("click", () => {
    const k = h.dataset.gkey;
    state.expanded[k] = state.expanded[k] === false;
    renderDupList();
  }));
  qsa("input[data-rel]", host).forEach((cb) => cb.addEventListener("change", () => {
    state.dupSelected[cb.dataset.rel] = cb.checked;
    renderDupBottom();
  }));
}

function selectedDupPaths() {
  return Object.keys(state.dupSelected).filter((k) => state.dupSelected[k]);
}

function renderDupBottom() {
  const d = state.dupScan;
  const n = selectedDupPaths().length;
  const btn = qs("#btnMoveDuplicates");
  if (!d || d.error) {
    qs("#dupSelectedTitle").textContent = "Henüz aranmadı";
    btn.disabled = true;
    return;
  }
  let size = 0;
  for (const g of (d.groups || [])) for (const f of g.files) if (state.dupSelected[f.relPath]) size += g.size;
  qs("#dupSelectedTitle").textContent = n ? `${n} kopya seçili · ${formatSize(size)} yer açılır` : "Seçili kopya yok";
  btn.disabled = !n;
}

async function doMoveDuplicates() {
  const paths = selectedDupPaths();
  if (!paths.length) return;
  qs("#btnMoveDuplicates").disabled = true;
  try {
    const res = await App.MoveDuplicates(paths);
    showToast(`${res.Moved} kopya Duplicates klasörüne taşındı.` + (res.Errors ? ` ${res.Errors} hata.` : "") + " Geçmiş'ten geri alabilirsin.");
    state.scanStale = true;
    await doFindDuplicates();
  } catch (e) {
    showToast("Kopyalar taşınamadı: " + e);
    renderDupBottom();
  }
}

// ---------------------------------------------------------------------
// Geçmiş
// ---------------------------------------------------------------------

async function renderHistoryPage() {
  const batches = (await App.GetHistory()) || [];
  const host = qs("#historyCard");
  if (batches.length === 0) {
    host.innerHTML = '<div class="history-empty">Henüz hiçbir taşıma yapılmadı.</div>';
    return;
  }
  const rows = batches.map((batch, idx) => ({ batch, idx })).reverse();
  host.innerHTML = rows.map(({ batch, idx }) => {
    const when = new Date(batch.time).toLocaleString("tr-TR");
    const sourceLabel = batch.source === "auto" ? "Otomatik" : "Manuel";
    const n = (batch.entries || []).length;
    const colorVar = "--primary";
    return `
      <div class="history-row">
        <span class="icon-square" style="background:var(--primary-tint);color:var(${colorVar})">${iconHTML("folderTick")}</span>
        <div class="meta">
          <span class="title">${fileCountText(n)} · ${sourceLabel}</span>
          <span class="detail" title="${esc(batch.root)}">${esc(batch.root)}</span>
        </div>
        <span class="time">${esc(when)}</span>
        ${batch.undone
          ? '<span class="history-undone-badge">Geri alındı</span>'
          : `<button class="btn-secondary" data-idx="${idx}">Geri al</button>`}
      </div>
    `;
  }).join("");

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

function renderSettingsCheckboxes() {
  const s = state.settings;
  qs("#optNotifyOnMove").checked = !!s.notifyOnMove;
  qs("#optWatchTopOnly").checked = !!s.watchTopLevelOnly;
  qs("#optAutoScanOnStartup").checked = !!s.autoScanOnStartup;
  qs("#optIncludeSubdirsSettings").checked = !!s.includeSubdirs;
  qs("#optSkipHiddenSettings").checked = !!s.skipHidden;
  qs("#optWarnIfFolderMissing").checked = !!s.warnIfFolderMissing;
}

function renderThemePills() {
  const pills = [
    { value: "system", label: "Sistem" },
    { value: "light", label: "Açık" },
    { value: "dark", label: "Koyu" },
  ];
  const current = state.settings.theme || "system";
  qs("#themePills").innerHTML = pills.map((p) => `
    <button class="pill-radio ${p.value === current ? "selected" : ""}" data-theme="${p.value}">${esc(p.label)}</button>
  `).join("");
  qsa(".pill-radio", qs("#themePills")).forEach((btn) => {
    btn.addEventListener("click", async () => {
      await saveSetting((s) => { s.theme = btn.dataset.theme; });
      applyTheme();
      renderThemePills();
    });
  });
}

function renderExtraSkipChips() {
  const host = qs("#extraSkipChips");
  const exts = state.settings.extraSkipExts || [];
  host.innerHTML = exts.map((ext) => `
    <span class="chip chip-skip">${esc(ext)}<button data-ext="${esc(ext)}">×</button></span>
  `).join("") + `<input type="text" id="newExtraSkipInput" class="mono" placeholder=".örnek" style="width:90px;height:30px;padding:0 10px;border:1px solid var(--border);border-radius:15px;background:var(--surface);color:var(--text)" />`;

  qsa("button[data-ext]", host).forEach((btn) => {
    btn.addEventListener("click", async () => {
      await saveSetting((s) => {
        s.extraSkipExts = (s.extraSkipExts || []).filter((e) => e !== btn.dataset.ext);
      });
      renderExtraSkipChips();
    });
  });
  const input = qs("#newExtraSkipInput", host);
  input.addEventListener("keydown", async (e) => {
    if (e.key !== "Enter") return;
    const ext = input.value.trim();
    if (!ext) return;
    await saveSetting((s) => {
      s.extraSkipExts = s.extraSkipExts || [];
      if (!s.extraSkipExts.includes(ext)) s.extraSkipExts.push(ext);
    });
    renderExtraSkipChips();
  });
}

function renderSettingsPage() {
  const s = state.settings;
  setToggle(qs("#toggleStartWithWindows"), s.startWithWindows);
  setToggle(qs("#toggleAutoWatch"), s.autoWatch);
  qs("#selWatchDelay").value = String(s.watchDelaySeconds);
  qs("#selHistoryLimit").value = String(s.maxHistoryBatches);
  renderSettingsCheckboxes();
  renderThemePills();
  qs("#settingsFolderPath").textContent = state.folderPath || "Henüz bir klasör seçilmedi.";
  qs("#settingsLogPath").textContent = state.logPath || "";
  renderExtraSkipChips();
}

async function saveSetting(mutator) {
  mutator(state.settings);
  state.settings = await App.SaveSettings(state.settings);
  applyTheme();
}

function wireToggle(id, key, afterSave) {
  const el = qs(id);
  el.addEventListener("click", async () => {
    const on = !el.classList.contains("on");
    setToggle(el, on);
    await saveSetting((s) => { s[key] = on; });
    if (afterSave) afterSave();
  });
}

// ---------------------------------------------------------------------
// Klasör değiştirme (ortak akış)
// ---------------------------------------------------------------------

async function applyNewFolder(path, { persistAsDefault } = {}) {
  if (!path) return;
  state.scan = await App.SetFolder(path);
  state.folderPath = state.scan.folderPath;
  if (persistAsDefault) {
    state.settings.defaultDir = path;
    state.settings = await App.SaveSettings(state.settings);
  }
  renderScanPage();
  if (state.currentPage === "settings") {
    qs("#settingsFolderPath").textContent = state.folderPath;
  }
}

// ---------------------------------------------------------------------
// Klasör bulunamadı diyaloğu
// ---------------------------------------------------------------------

function showFolderMissing(path) {
  qs("#folderMissingPath").textContent = path;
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
    if (state.currentPage === "edit" && state.editSubview === "result") {
      renderResultProgress(p.done, p.total, p.relPath);
    }
  });
  window.runtime.EventsOn("folder-missing", (path) => showFolderMissing(path));
  window.runtime.EventsOn("auto-move", async () => {
    if (state.currentPage === "edit" && state.editSubview === "scan") await doScan();
    else state.scanStale = true;
  });
  window.runtime.EventsOn("rescan-needed", async () => {
    if (state.currentPage === "edit" && state.editSubview === "scan") await doScan();
    else state.scanStale = true;
  });
  window.runtime.EventsOn("notify", (payload) => {
    showToast(payload.title + (payload.body ? " · " + payload.body : ""));
  });
}

// ---------------------------------------------------------------------
// Başlangıç
// ---------------------------------------------------------------------

function renderStaticIcons() {
  qs("#brandIcon").innerHTML = iconHTML("folderTick");
  qs("#navEdit").innerHTML = iconHTML("edit") + "<span>Düzenle</span>";
  qs("#navCategories").innerHTML = iconHTML("tag") + "<span>Kategoriler</span>";
  qs("#navHistory").innerHTML = iconHTML("history") + "<span>Geçmiş</span>";
  qs("#navRules").innerHTML = iconHTML("filter") + "<span>Kurallar</span>";
  qs("#navDuplicates").innerHTML = iconHTML("copy") + "<span>Kopyalar</span>";
  qs("#btnNewRule").innerHTML = iconHTML("plus") + "<span>Yeni kural</span>";
  qs("#btnFindDuplicates").innerHTML = iconHTML("search") + "<span>Kopyaları ara</span>";
  qs("#btnMoveDuplicates").innerHTML = iconHTML("copy") + "<span>Kopyaları taşı</span>";
  qs("#navSettings").innerHTML = iconHTML("settings") + "<span>Ayarlar</span>";

  qs("#btnRescan").innerHTML = iconHTML("refresh") + "<span>Yeniden tara</span>";
  qs("#folderIconBox").innerHTML = iconHTML("folder");
  qs("#btnChangeFolder").innerHTML = "<span>Değiştir</span>";
  qs("#btnGoPreview").innerHTML = "<span>Önizlemeye geç</span>" + iconHTML("arrowRight");

  qs("#searchIcon").innerHTML = iconHTML("search");
  qs("#btnMove").innerHTML = iconHTML("folderTick") + "<span>Taşı</span>";

  qs("#resultIconBox").innerHTML = iconHTML("check");
  qs("#logChev").innerHTML = iconHTML("chevron");
  qs("#btnUndoResult").innerHTML = iconHTML("undo") + "<span>Geri al</span>";
  qs("#btnOpenResultFolder").innerHTML = iconHTML("externalLink") + "<span>Klasörü aç</span>";

  qs("#btnImportCats").innerHTML = iconHTML("externalLink") + "<span>İçe aktar</span>";
  qs("#btnExportCats").innerHTML = iconHTML("externalLink") + "<span>Dışa aktar</span>";

  qs("#btnOpenLogHistory").innerHTML = iconHTML("externalLink") + "<span>Kayıt dosyasını aç</span>";

  qs("#infoIcon").innerHTML = iconHTML("info");
  qs("#folderMissingIcon").innerHTML = iconHTML("alertTriangle");
}

function wireStaticEvents() {
  qsa(".nav-row").forEach((row) => row.addEventListener("click", () => showPage(row.dataset.page)));

  qs("#optSubdirs").addEventListener("change", saveScanOptionsFromUI);
  qs("#optSkipHidden").addEventListener("change", saveScanOptionsFromUI);
  qs("#optSkipHalf").addEventListener("change", saveScanOptionsFromUI);
  qs("#optPreserveStructure").addEventListener("change", saveScanOptionsFromUI);

  qs("#btnRescan").addEventListener("click", doScan);
  qs("#btnChangeFolder").addEventListener("click", async () => {
    const path = await App.PickFolder();
    await applyNewFolder(path, { persistAsDefault: true });
  });
  qs("#btnGoPreview").addEventListener("click", () => {
    goToEditSubview("preview");
    renderPreview();
    renderPreviewSelectedTitle();
  });
  qs("#previewSearch").addEventListener("input", (e) => {
    state.previewSearch = e.target.value;
    renderPreview();
  });
  qs("#btnRulesLink").addEventListener("click", () => showPage("categories"));
  qs("#btnRulesLink2").addEventListener("click", () => showPage("rules"));
  qs("#btnNewRule").addEventListener("click", () => {
    state.ruleEditing = { enabled: true, name: "", folder: "", namePattern: "", exts: [], minSizeMB: 0, olderThanDays: 0 };
    renderRuleEditor();
  });
  qs("#btnFindDuplicates").addEventListener("click", doFindDuplicates);
  qs("#btnMoveDuplicates").addEventListener("click", doMoveDuplicates);
  qs("#btnBackToScan").addEventListener("click", () => {
    goToEditSubview("scan");
    renderScanPage();
  });
  qs("#btnMove").addEventListener("click", doMove);
  qs("#btnUndoResult").addEventListener("click", async () => {
    try {
      const n = await App.UndoLast();
      showToast(`${n} dosya geri alındı.`);
    } catch (e) {
      showToast("Geri alma hatası: " + e);
    }
  });
  qs("#btnOpenResultFolder").addEventListener("click", () => {
    App.OpenFolder((state.lastResult && state.lastResult.Root) || state.folderPath);
  });
  qs("#btnResultDone").addEventListener("click", async () => {
    goToEditSubview("scan");
    await doScan();
  });
  qs("#btnToggleLog").addEventListener("click", () => setLogOpen(!state.logOpen));

  qs("#btnImportCats").addEventListener("click", async () => {
    try {
      state.categories = await App.ImportCategories();
    } catch (e) {
      showToast("İçe aktarma hatası: " + e);
      return;
    }
    renderCategoriesList();
    if (state.categories.length > 0) {
      await selectCategory(state.categories[0].folder);
    } else {
      state.selectedCategory = null;
      state.categoryDetail = null;
      renderCategoryDetail();
    }
    showToast("Kategoriler içe aktarıldı.");
  });
  qs("#btnExportCats").addEventListener("click", () => App.ExportCategories());

  qs("#btnOpenLogHistory").addEventListener("click", () => App.OpenLogFile());

  wireToggle("#toggleStartWithWindows", "startWithWindows");
  wireToggle("#toggleAutoWatch", "autoWatch", () => renderSettingsCheckboxes());

  qs("#optNotifyOnMove").addEventListener("change", (e) => saveSetting((s) => { s.notifyOnMove = e.target.checked; }));
  qs("#optWatchTopOnly").addEventListener("change", (e) => saveSetting((s) => { s.watchTopLevelOnly = e.target.checked; }));
  qs("#optAutoScanOnStartup").addEventListener("change", (e) => saveSetting((s) => { s.autoScanOnStartup = e.target.checked; }));
  qs("#optIncludeSubdirsSettings").addEventListener("change", (e) => saveSetting((s) => { s.includeSubdirs = e.target.checked; }).then(renderScanOptions));
  qs("#optSkipHiddenSettings").addEventListener("change", (e) => saveSetting((s) => { s.skipHidden = e.target.checked; }).then(renderScanOptions));
  qs("#optWarnIfFolderMissing").addEventListener("change", (e) => saveSetting((s) => { s.warnIfFolderMissing = e.target.checked; }));

  qs("#selWatchDelay").addEventListener("change", (e) => saveSetting((s) => { s.watchDelaySeconds = parseInt(e.target.value, 10); }));
  qs("#selHistoryLimit").addEventListener("change", (e) => saveSetting((s) => { s.maxHistoryBatches = parseInt(e.target.value, 10); }));

  qs("#btnSettingsChangeFolder").addEventListener("click", async () => {
    const path = await App.PickFolder();
    await applyNewFolder(path, { persistAsDefault: true });
  });
  qs("#btnOpenLogSettings").addEventListener("click", () => App.OpenLogFile());

  qs("#btnUseDownloadsFallback").addEventListener("click", async () => {
    hideFolderMissing();
    const path = await App.UseDownloads();
    await applyNewFolder(path, { persistAsDefault: true });
  });
  qs("#btnPickFolderFallback").addEventListener("click", async () => {
    hideFolderMissing();
    const path = await App.PickFolder();
    await applyNewFolder(path, { persistAsDefault: true });
  });
}

async function init() {
  await waitForWails();
  App = window.go.main.App;

  renderStaticIcons();
  wireStaticEvents();
  wireRuntimeEvents();

  const s = await App.GetState();
  state.settings = s.settings;
  state.folderPath = s.folderPath;
  state.logPath = s.logPath;

  applyTheme();
  renderScanOptions();
  renderFolderBar();
  renderCategoryGrid();
  renderReadyBar();
  showPage("edit");

  if (state.folderPath && state.settings.autoScanOnStartup) {
    await doScan();
  }
}

window.addEventListener("DOMContentLoaded", () => {
  init().catch((err) => {
    console.error(err);
    showToast("Başlatma hatası: " + (err && err.message ? err.message : String(err)));
  });
});
window.addEventListener("error", (e) => console.error(e.message));
window.addEventListener("unhandledrejection", (e) => console.error(e.reason));
