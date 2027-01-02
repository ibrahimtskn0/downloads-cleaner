// icons.js: sayfalarda tekrar kullanılan basit çizgisel SVG ikonlar.
// Yollar, gönderilen tasarım kaynağındaki I sabitinden ve lucide
// ikonlarından (büyüteç, yenile, göz, sağ ok, geri ok, aç/kapa oku, dış
// bağlantı, artı, uyarı üçgeni, bilgi, şimşek, tik) birebir alındı.
// stroke="currentColor" olduğundan CSS rengi ikonu otomatik boyar.

function svg(path, extra) {
  return `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" ${extra || ""}>${path}</svg>`;
}

const ICONS = {
  folderTick: svg('<path d="M4 20h16a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.93a2 2 0 0 1-1.66-.9l-.82-1.2A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13c0 1.1.9 2 2 2z"/><path d="M9 13l2 2 4-4"/>'),
  folder: svg('<path d="M20 20a2 2 0 0 0 2-2V8a2 2 0 0 0-2-2h-7.9a2 2 0 0 1-1.69-.9l-.81-1.2A2 2 0 0 0 7.93 3H4a2 2 0 0 0-2 2v13a2 2 0 0 0 2 2Z"/>'),
  edit: svg('<path d="M3 3h7v7H3z"/><path d="M14 3h7v7h-7z"/><path d="M3 14h7v7H3z"/><path d="M14 14h7v7h-7z"/>'),
  tag: svg('<path d="M12.6 2.6A2 2 0 0 0 11.2 2H4a2 2 0 0 0-2 2v7.2a2 2 0 0 0 .6 1.4l8.7 8.7a2.4 2.4 0 0 0 3.4 0l6.6-6.6a2.4 2.4 0 0 0 0-3.4z"/><path d="M7.5 7.5h.01"/>'),
  history: svg('<path d="M3 12a9 9 0 1 0 9-9 9.75 9.75 0 0 0-6.74 2.74L3 8"/><path d="M3 3v5h5"/><path d="M12 7v5l4 2"/>'),
  settings: svg('<path d="M4 21v-7"/><path d="M4 10V3"/><path d="M12 21v-9"/><path d="M12 8V3"/><path d="M20 21v-5"/><path d="M20 12V3"/><path d="M2 14h4"/><path d="M10 8h4"/><path d="M18 16h4"/>'),

  image: svg('<path d="M5 3h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2z"/><circle cx="9" cy="9" r="2"/><path d="M21 15l-3.1-3.1a2 2 0 0 0-2.8 0L6 21"/>'),
  video: svg('<path d="M4 6h10a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2z"/><path d="M16 10.5l6-3.5v10l-6-3.5"/>'),
  audio: svg('<path d="M9 18V5l12-2v13"/><circle cx="6" cy="18" r="3"/><circle cx="18" cy="16" r="3"/>'),
  document: svg('<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/><path d="M16 13H8"/><path d="M16 17H8"/><path d="M10 9H8"/>'),
  archive: svg('<path d="M3 3h18v5H3z"/><path d="M5 8v11a2 2 0 0 0 2 2h10a2 2 0 0 0 2-2V8"/><path d="M10 12h4"/>'),
  app: svg('<path d="M21 8l-9-5-9 5v8l9 5 9-5z"/><path d="M3.3 7L12 12l8.7-5"/><path d="M12 22V12"/>'),
  others: svg('<path d="M15 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V7z"/><path d="M14 2v4a2 2 0 0 0 2 2h4"/>'),
  eyeOff: svg('<path d="M2 2l20 20"/><path d="M6.7 6.7C3.9 8.4 2 12 2 12s3.6 7 10 7c1.7 0 3.2-.4 4.5-1.1"/><path d="M10.6 5.1A9.8 9.8 0 0 1 12 5c6.4 0 10 7 10 7a17 17 0 0 1-2.2 3.1"/><path d="M9.9 9.9a3 3 0 0 0 4.2 4.2"/>'),

  check: svg('<path d="M20 6L9 17l-5-5"/>'),
  search: svg('<circle cx="11" cy="11" r="7"/><path d="m21 21-4.3-4.3"/>'),
  chevron: svg('<path d="m9 6 6 6-6 6"/>'),
  refresh: svg('<path d="M3 12a9 9 0 0 1 9-9 9.75 9.75 0 0 1 6.74 2.74L21 8"/><path d="M21 3v5h-5"/><path d="M21 12a9 9 0 0 1-9 9 9.75 9.75 0 0 1-6.74-2.74L3 16"/><path d="M3 21v-5h5"/>'),
  eye: svg('<path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7-10-7-10-7Z"/><circle cx="12" cy="12" r="3"/>'),
  arrowRight: svg('<path d="M5 12h14"/><path d="M12 5l7 7-7 7"/>'),
  undo: svg('<path d="M9 14L4 9l5-5"/><path d="M4 9h10.5a5.5 5.5 0 0 1 0 11H11"/>'),
  externalLink: svg('<path d="M15 3h6v6"/><path d="M10 14L21 3"/><path d="M18 13v6a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V8a2 2 0 0 1 2-2h6"/>'),
  alertTriangle: svg('<path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0Z"/><path d="M12 9v4"/><path d="M12 17h.01"/>'),
  info: svg('<circle cx="12" cy="12" r="10"/><path d="M12 16v-4"/><path d="M12 8h.01"/>'),
  zap: svg('<path d="M13 2L3 14h9l-1 8 10-12h-9l1-8z"/>'),
  filter: svg('<path d="M22 3H2l8 9.46V19l4 2v-8.54L22 3z"/>'),
  copy: svg('<rect x="9" y="9" width="13" height="13" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/>'),
  arrowUp: svg('<path d="m18 15-6-6-6 6"/>'),
  arrowDown: svg('<path d="m6 9 6 6 6-6"/>'),
  plus: svg('<path d="M12 5v14"/><path d="M5 12h14"/>'),
};

function iconHTML(name) {
  return ICONS[name] || "";
}

// Sonuç sayfasındaki ilerleme halkası. Yalnızca Sistem temasında görünür;
// doluluğu --ring-progress (0-100) belirler.
const RESULT_RING = `<svg class="result-ring" viewBox="0 0 120 120" aria-hidden="true">
  <path class="arcs" d="M9 42A54 54 0 0 1 98 21M111 78A54 54 0 0 1 22 99"/>
  <circle class="track" cx="60" cy="60" r="47"/><circle class="fill" cx="60" cy="60" r="47" pathLength="100"/>
  <path class="hexagon" d="M60 29 86.8 44.5v31L60 91 33.2 75.5v-31Z"/>
  <path class="tick" d="m48 60 9 9 16-18" pathLength="1"/><text x="60" y="66.5">%0</text>
  <g class="tip"><circle cx="60" cy="13" r="5"/></g></svg>`;

// kategori anahtarı -> ikon adı (gönderilen tasarımdaki gorsel/video/
// muzik/belge/arsiv/uygulama/diger kısaltmalarının karşılığı).
const CATEGORY_ICON = {
  Images: "image",
  Videos: "video",
  Audio: "audio",
  Documents: "document",
  Archives: "archive",
  Installers: "app",
  Others: "others",
};

// colorPickerPresets (theme.go) ile aynı sıradaki 7 renk noktası; her biri
// CSS değişkeni olarak style.css'te tanımlı (--preset-0 .. --preset-6).
const PRESET_COLOR_VAR = ["--preset-0", "--preset-1", "--preset-2", "--preset-3", "--preset-4", "--preset-5", "--preset-6"];

function categoryColorVar(colorIndex) {
  return PRESET_COLOR_VAR[colorIndex] || PRESET_COLOR_VAR[6];
}
