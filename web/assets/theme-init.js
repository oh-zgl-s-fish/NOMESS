/* Early theme bootstrap. The server-injected style/boot JSON are the source
   of truth when present (html gets data-profile-id / data-theme-mode). Local
   storage is only used when the server did not provide a profile theme; it is
   never allowed to overwrite a server-injected theme. No network, no style
   or script element creation. */
(function () {
  var root = document.documentElement;
  var THEMES = { light: 1, dark: 1 };
  var DENSITIES = { comfortable: 1, compact: 1 };
  function darkPref() {
    try { return !!(window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches); } catch (err) { return false; }
  }
  function syncSystemMode() {
    var mode = root.getAttribute('data-theme-mode');
    if (mode !== 'system') return;
    root.setAttribute('data-theme', darkPref() ? 'dark' : 'light');
  }
  function applyThemeAttrs(theme) {
    if (!theme || typeof theme !== 'object') return;
    var mode = theme.mode === 'dark' ? 'dark' : (theme.mode === 'system' ? (darkPref() ? 'dark' : 'light') : 'light');
    root.setAttribute('data-theme', mode);
    root.setAttribute('data-theme-mode', theme.mode === 'dark' || theme.mode === 'system' ? theme.mode : 'light');
    if (DENSITIES[theme.density]) root.setAttribute('data-density', theme.density);
    if (typeof theme.radius === 'string') root.setAttribute('data-radius', theme.radius);
    if (Array.isArray(theme.glass && theme.glass.targets) && theme.glass.targets.length !== undefined) {
      root.setAttribute('data-glass-targets', theme.glass.targets.filter(function (x) {
        return ['topbar', 'summary', 'kpi', 'overlays'].indexOf(x) !== -1;
      }).join(' '));
    }
    if (theme.preset === 'bigscreen') root.setAttribute('data-bigscreen', 'true');
    else root.removeAttribute('data-bigscreen');
    if (theme.background && typeof theme.background.type === 'string') root.setAttribute('data-bg-kind', theme.background.type);
  }
  function applyLocalVars(theme) {
    if (!theme || typeof theme !== 'object') return;
    var mode = theme.mode === 'dark' ? 'dark' : (theme.mode === 'system' ? (darkPref() ? 'dark' : 'light') : 'light');
    var ink = mode === 'dark' ? '#F1F4FF' : '#0A1230';
    var muted = mode === 'dark' ? '#AFBBD8' : '#56627C';
    var primary = typeof theme.primary === 'string' ? theme.primary : '#002FA7';
    var accent = typeof theme.accent === 'string' ? theme.accent : '#4B78F5';
    var card = 24, dialog = 28, pill = 999;
    if (theme.radius === 'dialog') { card = 28; dialog = 28; }
    else if (theme.radius === 'pill') { card = 999; dialog = 999; pill = 999; }
    var scale = (parseInt(theme.font_scale, 10) || 100) / 100;
    var bodyPx = parseInt(theme.font_body_px, 10) || 14;
    var smallPx = parseInt(theme.font_small_px, 10) || 12;
    var lineHeight = typeof theme.line_height === 'number' ? theme.line_height : 1.5;
    var glass = theme.glass && typeof theme.glass.strength === 'number' ? theme.glass.strength : 0.55;
    var bg = mode === 'dark' ? '#0A1228' : '#F6F8FF';
    if (theme.background && theme.background.type === 'solid' && /^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$/.test(theme.background.value)) bg = theme.background.value;
    var style = root.style;
    style.setProperty('--lyra-theme-primary', primary);
    style.setProperty('--lyra-theme-accent', accent);
    style.setProperty('--lyra-theme-ink', ink);
    style.setProperty('--lyra-theme-muted', muted);
    style.setProperty('--lyra-theme-background', bg);
    style.setProperty('--body-bg', bg);
    style.setProperty('--ink', ink);
    style.setProperty('--ink-2', ink);
    style.setProperty('--muted', muted);
    style.setProperty('--lyra-theme-font-scale', scale.toFixed(2));
    style.setProperty('--lyra-theme-font-body-px', bodyPx + 'px');
    style.setProperty('--lyra-theme-font-small-px', smallPx + 'px');
    style.setProperty('--lyra-theme-line-height', lineHeight.toFixed(2));
    style.setProperty('--lyra-theme-radius-card', card + 'px');
    style.setProperty('--lyra-theme-radius-dialog', dialog + 'px');
    style.setProperty('--lyra-theme-radius-pill', pill + 'px');
    style.setProperty('--lyra-theme-glass-strength', glass.toFixed(2));
    style.setProperty('--r-card', card + 'px');
    style.setProperty('--r-dialog', dialog + 'px');
    style.setProperty('--r-pill', pill + 'px');
  }
  var server = root.hasAttribute('data-profile-id') || root.hasAttribute('data-theme-mode');
  if (server) {
    /* Server-injected CSS/boot JSON are authoritative; do not touch local
       theme variables. Sync system mode and presentation attrs that the
       server contract does not put on <html>. */
    syncSystemMode();
    try {
      window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', syncSystemMode);
    } catch (err) { /* old browser */ }
    document.addEventListener('DOMContentLoaded', function () {
      var el = document.getElementById('lyra-boot-profile');
      if (!el) return;
      try {
        var boot = JSON.parse(el.textContent || '');
        if (boot && boot.theme) applyThemeAttrs(boot.theme);
      } catch (err) { /* server JSON is validated; ignore malformed */ }
      syncSystemMode();
    });
    return;
  }
  /* Server profile theme unavailable: legacy/new local fallback. */
  var local = null;
  try {
    var raw = window.localStorage.getItem('lyra.theme.local.v1');
    if (raw) {
      var parsed = JSON.parse(raw);
      if (parsed && typeof parsed === 'object') local = parsed.theme && typeof parsed.theme === 'object' ? parsed.theme : parsed;
    }
    if (!local) {
      raw = window.localStorage.getItem('lyra.ui.v1');
      if (raw) {
        parsed = JSON.parse(raw);
        if (parsed && typeof parsed === 'object') {
          local = {
            preset: parsed.theme === 'dark' ? 'dark' : 'default',
            mode: parsed.theme === 'dark' ? 'dark' : 'light',
            density: parsed.density === 'compact' ? 'compact' : 'comfortable',
            font_scale: 100, font_body_px: 14, font_small_px: 12, line_height: 1.5, radius: 'card',
            glass: { strength: 0.55, targets: ['topbar', 'summary', 'kpi', 'overlays'] },
            background: { type: 'preset', value: 'ikb' }, primary: '#002FA7', accent: parsed.theme === 'dark' ? '#86A9FF' : '#4B78F5'
          };
        }
      }
    }
  } catch (err) { /* storage can be unavailable */ }
  if (local) {
    applyThemeAttrs(local);
    applyLocalVars(local);
    root.setAttribute('data-local-theme', 'true');
  }
})();
