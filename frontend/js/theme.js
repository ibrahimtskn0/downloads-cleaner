// theme.js: tema seçimi ve Ayarlar sayfasındaki tema kartı. state, App, qs,
// qsa, esc ve saveSetting app.js'ten gelir.
//
// settings.theme: "system" | "light" | "dark" | "sistem-..." | "sistem-ozel".
// "sistem-" ile başlayanları css/sistem.css boyar. Hazır paletler Go'dan gelir
// (theme.go, state.palettes); "sistem-ozel" settings.customPalette'i kullanır.

const SISTEM_PREFIX = "sistem-";
const CUSTOM_THEME = "sistem-ozel";
const CLASSIC_THEMES = [
  { value: "system", label: "Windows'a uy" },
  { value: "light", label: "Açık" },
  { value: "dark", label: "Koyu" },
];
// Paletteki üç rengin sırası; theme.go'daki ThemePalette.Colors ile aynı.
const PALETTE_VARS = ["--sys-base", "--sys-accent", "--sys-bright"];
const PALETTE_LABELS = ["Zemin", "Vurgu", "Parlak"];

// Ayar dosyası elle bozulmuş ya da eksikse null döner; o zaman ilk palete
// düşülür (theme.go'daki sistemColors ile aynı davranış).
function customPalette() {
  const p = state.settings.customPalette;
  return Array.isArray(p) && p.length === 3 && p.every((c) => /^#[0-9a-f]{6}$/i.test(c)) ? p : null;
}

function activePalette() {
  const theme = state.settings.theme || "system";
  if (!theme.startsWith(SISTEM_PREFIX)) return null;
  const preset = state.palettes.find((p) => p.value === theme) || state.palettes[0];
  return (theme === CUSTOM_THEME && customPalette()) || preset.colors;
}

// WCAG karşıtlık oranı (1-21).
function contrastRatio(a, b) {
  const luminance = (hex) => {
    const [r, g, bl] = [1, 3, 5].map((i) => {
      const v = parseInt(hex.slice(i, i + 2), 16) / 255;
      return v <= 0.03928 ? v / 12.92 : ((v + 0.055) / 1.055) ** 2.4;
    });
    return 0.2126 * r + 0.7152 * g + 0.0722 * bl;
  };
  const [dark, light] = [luminance(a), luminance(b)].sort((x, y) => x - y);
  return (light + 0.05) / (dark + 0.05);
}

function applyTheme() {
  const root = document.documentElement;
  const theme = state.settings.theme || "system";
  const palette = activePalette();

  if (theme === "system") root.removeAttribute("data-theme");
  else root.setAttribute("data-theme", theme);
  PALETTE_VARS.forEach((name, i) => {
    if (palette) root.style.setProperty(name, palette[i]);
    else root.style.removeProperty(name);
  });
  // Koyu bir vurguda düğme yazısı zemin renginde okunmaz; daha okunur olanı al.
  if (palette && contrastRatio(palette[1], palette[0]) < contrastRatio(palette[1], palette[2])) {
    root.style.setProperty("--on-primary", "var(--sys-bright)");
  } else {
    root.style.removeProperty("--on-primary");
  }
  showPageOnce();
}

// Sayfa ilk kez görünürken renk geçişi oynamasın diye, "loading" sınıfı
// kalkmadan önce stil hesaplatılır.
function showPageOnce() {
  const root = document.documentElement;
  if (!root.classList.contains("loading")) return;
  getComputedStyle(root).getPropertyValue(PALETTE_VARS[0]);
  root.classList.remove("loading");
}

function paletteIcon([base, accent, bright]) {
  return `<svg viewBox="0 0 50 50" aria-hidden="true"><path d="M25 4 43.2 14.5v21L25 46 6.8 35.5v-21Z" fill="${base}" stroke="${accent}" stroke-width="3" stroke-linejoin="round"/>
    <path d="M22.3 13h5.4l-1.1 14h-3.2Z M25 29.8l3 3.2-3 3.2-3-3.2Z" fill="${bright}"/></svg>`;
}

const EMPTY_PALETTE_ICON = `<svg viewBox="0 0 50 50" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="2.5"><path d="M25 4 43.2 14.5v21L25 46 6.8 35.5v-21Z" stroke-dasharray="5 4"/><path d="M25 17v16M17 25h16"/></svg>`;

function paletteWarning([base, accent, bright]) {
  if (contrastRatio(base, bright) < 4.5) return "Parlak renk zeminde zor okunuyor. Daha açık bir renk seç.";
  if (contrastRatio(base, accent) < 3) return "Vurgu rengi zeminde zor seçiliyor. Daha parlak bir renk seç.";
  return "";
}

function renderThemeCard() {
  const host = qs("#themeCard");
  const current = state.settings.theme || "system";
  const isCustom = current === CUSTOM_THEME;
  const colors = isCustom ? [...activePalette()] : customPalette();
  const swatches = [...state.palettes, { value: CUSTOM_THEME, name: "Kendi renklerin", colors }];
  const selected = swatches.find((p) => p.value === current);

  host.innerHTML = `
    <div class="theme-head">
      <h2>Tema</h2>
      <div class="theme-classic">${CLASSIC_THEMES.map((t) => `
        <button class="pill-radio ${t.value === current ? "selected" : ""}" aria-pressed="${t.value === current}" data-value="${t.value}">${esc(t.label)}</button>`).join("")}
      </div>
    </div>
    <div class="theme-palettes">${swatches.map((p) => `
      <button class="theme-swatch" aria-pressed="${p.value === current}" aria-label="${esc(p.name)}" title="${esc(p.name)}" data-value="${p.value}">${p.colors ? paletteIcon(p.colors) : EMPTY_PALETTE_ICON}</button>`).join("")}
    </div>
    ${isCustom ? `
      <div class="theme-custom">${PALETTE_LABELS.map((label, i) => `
        <label><input type="color" data-index="${i}" value="${colors[i]}">${label}</label>`).join("")}
      </div>
      <span class="theme-warning" role="status">${paletteWarning(colors)}</span>` : `
      <span class="theme-name">${selected ? esc(selected.name) : "Altıgenlerden birini seçersen uygulama Sistem penceresi gibi görünür."}</span>`}`;

  qsa("[data-value]", host).forEach((btn) => {
    btn.addEventListener("click", async () => {
      const value = btn.dataset.value;
      await saveSetting((s) => {
        // İlk kez "Kendi renklerin" seçilince eldeki paletten başlanır.
        if (value === CUSTOM_THEME && !customPalette()) s.customPalette = [...(activePalette() || state.palettes[0].colors)];
        s.theme = value;
      });
      renderThemeCard();
      qs(`[data-value="${value}"]`, host).focus({ preventScroll: true });
    });
  });

  qsa("input[type=color]", host).forEach((input) => {
    // Renk seçicide gezerken yalnızca ekran boyanır, seçim bitince kaydedilir.
    input.addEventListener("input", () => {
      colors[Number(input.dataset.index)] = input.value;
      state.settings.customPalette = [...colors];
      applyTheme();
      qs(`[data-value="${CUSTOM_THEME}"]`, host).innerHTML = paletteIcon(colors);
      qs(".theme-warning", host).textContent = paletteWarning(colors);
    });
    input.addEventListener("change", () => saveSetting((s) => { s.customPalette = [...colors]; }));
  });
}
