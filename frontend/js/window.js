// window.js: Windows'un başlık çubuğu yerine sayfanın üstünde çizilen şerit:
// sürükleme alanı ile küçült / büyüt / kapat düğmeleri. Sürüklemeyi CSS'teki
// --wails-draggable, kenardan boyutlandırmayı Wails'in kendisi yapar.

function windowIcon(path) {
  return `<svg viewBox="0 0 10 10" fill="none" stroke="currentColor" aria-hidden="true">${path}</svg>`;
}

const WINDOW_ICONS = {
  minimise: windowIcon('<path d="M0 5.5h10"/>'),
  maximise: windowIcon('<path d="M.5.5h9v9h-9z"/>'),
  restore: windowIcon('<path d="M.5 2.5h7v7h-7z"/><path d="M2.5 2.5v-2h7v7h-2"/>'),
  close: windowIcon('<path d="m.5.5 9 9M9.5.5l-9 9"/>'),
};

function setWindowButton(id, icon, label) {
  const button = qs(id);
  button.innerHTML = WINDOW_ICONS[icon];
  button.title = label;
  button.setAttribute("aria-label", label);
}

async function renderMaximised() {
  const maximised = await window.runtime.WindowIsMaximised();
  if (maximised) setWindowButton("#btnMaximise", "restore", "Önceki boyuta döndür");
  else setWindowButton("#btnMaximise", "maximise", "Ekranı kapla");

  // Ekranı kaplarken kenar yok: köşedeki Kapat'a basmak boyutlandırma sayılmasın.
  const flags = window.wails.flags;
  flags.enableResize = !maximised;
  if (maximised && flags.resizeEdge) {
    flags.resizeEdge = undefined;
    document.documentElement.style.cursor = "";
  }
}

function wireWindowButtons() {
  // Wails kenarları outerWidth/outerHeight ile buluyor; bunlar Ctrl+tekerlek
  // yakınlaştırmasıyla ölçeklenmediği için sayfanın ortası kenar sanılabiliyor.
  // Çerçevesiz pencerede iç ve dış boyut aynı olduğundan iç boyut veriliyor.
  Object.defineProperty(window, "outerWidth", { get: () => window.innerWidth });
  Object.defineProperty(window, "outerHeight", { get: () => window.innerHeight });

  setWindowButton("#btnMinimise", "minimise", "Simge durumuna küçült");
  setWindowButton("#btnClose", "close", "Kapat (tepside çalışmaya devam eder)");
  qs("#btnMinimise").onclick = () => window.runtime.WindowMinimise();
  qs("#btnMaximise").onclick = () => window.runtime.WindowToggleMaximise();
  qs("#btnClose").onclick = () => window.runtime.Quit(); // yalnızca pencere kapanır (window.go)

  for (const area of [qs("#titlebar"), qs(".sidebar-brand")]) {
    area.addEventListener("dblclick", (e) => {
      if (!e.target.closest("button")) window.runtime.WindowToggleMaximise();
    });
  }

  let timer;
  window.addEventListener("resize", () => {
    clearTimeout(timer);
    timer = setTimeout(renderMaximised, 60);
  });
  renderMaximised();
}
