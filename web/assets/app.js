/* NOMESS web console — local static SPA. Vanilla ES2020, no framework, no external requests. */

const UI_KEY = 'lyra.ui.v1';
const LOCAL_THEME_KEY = 'lyra.theme.local.v1';
const PROFILE_SCHEMA_VERSION = 1;
const THEMES = ['light', 'dark'];
const DENSITIES = ['comfortable', 'compact'];
const THEME_NAMES = { light: '克莱因蓝浅玻璃', dark: '克莱因蓝深色' };
const THEME_SHORT = { light: '克莱因蓝', dark: '克莱因蓝 · 深色' };
const DENSITY_NAMES = { comfortable: '舒适', compact: '紧凑' };
const THEME_PRESET_OPTIONS = [
  { id: 'default', label: '克莱因蓝浅玻璃', hint: '默认 · 浅色毛玻璃', preview: 'preview-light' },
  { id: 'dark', label: '克莱因蓝深色', hint: '深色界面 · 提亮强调色', preview: 'preview-dark' },
  { id: 'system', label: '跟随系统', hint: '按系统明暗自动选择', preview: 'preview-system' },
  { id: 'compact', label: '紧凑', hint: '缩小间距 · 保留可读字号', preview: 'preview-compact' },
  { id: 'bigscreen', label: '大屏', hint: '隐藏导航 · 放大字号与间距', preview: 'preview-bigscreen' },
  { id: 'custom', label: '自定义', hint: '保留当前值，作为自定义起点', preview: 'preview-custom' }
];
const THEME_PRESET_LABELS = {
  default: '克莱因蓝浅玻璃', dark: '克莱因蓝深色', system: '跟随系统',
  compact: '紧凑', bigscreen: '大屏', custom: '自定义'
};
const LOCAL_BACKGROUNDS = {
  gradients: [
    { id: 'ikb', label: '克莱因蓝浅玻璃', light: ['#F6F8FF', '#EDF3FF', '#F8FAFF'], dark: ['#0A1228', '#111D3B', '#0B1226'] },
    { id: 'dawn', label: '晨曦', light: ['#FFF7F0', '#FBE9DA'], dark: ['#2A1712', '#1B0F0B'] },
    { id: 'dusk', label: '暮色', light: ['#F4F0FF', '#E6E0FF'], dark: ['#1A1530', '#0E0B1F'] },
    { id: 'aurora', label: '极光', light: ['#EEF9F7', '#E0F3FF'], dark: ['#071C1B', '#0B1226'] },
    { id: 'paper', label: '纸页', light: ['#FBFBF7', '#F2F2EA'], dark: ['#171717', '#0E0E0E'] },
    { id: 'midnight', label: '午夜', light: ['#EAF0FF', '#DCE7FF'], dark: ['#050A18', '#0B1226'] }
  ],
  presets: [
    { id: 'default', label: '默认', light: ['#FFFFFF'], dark: ['#0E1830'] },
    { id: 'ikb', label: '克莱因蓝', light: ['#F6F8FF'], dark: ['#0A1228'] },
    { id: 'warm', label: '暖色', light: ['#FFF6EC'], dark: ['#1A130C'] },
    { id: 'cool', label: '冷色', light: ['#F0F6FF'], dark: ['#0B1626'] },
    { id: 'contrast', label: '高对比', light: ['#FFFFFF'], dark: ['#000000'] }
  ]
};
const GLASS_TARGETS = [
  ['topbar', '顶部栏'], ['summary', '主视觉摘要卡'], ['kpi', 'KPI 卡片'], ['overlays', '弹层与浮层']
];
const HOME_COMPONENT_DEFAULT = [
  { id: 'kpi', visible: true, span: 3, title: '', time_range: 0, top_n: 0, source: '', view_id: '' },
  { id: 'tag_coverage', visible: true, span: 1, title: '', time_range: 0, top_n: 0, source: '', view_id: '' },
  { id: 'cover', visible: true, span: 1, title: '', time_range: 0, top_n: 0, source: '', view_id: '' },
  { id: 'lyrics', visible: true, span: 1, title: '', time_range: 0, top_n: 0, source: '', view_id: '' },
  { id: 'trend', visible: true, span: 2, title: '', time_range: 30, top_n: 0, source: '', view_id: '' },
  { id: 'sources', visible: true, span: 1, title: '', time_range: 0, top_n: 0, source: '', view_id: '' },
  { id: 'verification', visible: true, span: 1, title: '', time_range: 0, top_n: 0, source: '', view_id: '' },
  { id: 'writes', visible: true, span: 1, title: '', time_range: 0, top_n: 0, source: '', view_id: '' },
  { id: 'recent_runs', visible: true, span: 1, title: '', time_range: 0, top_n: 5, source: '', view_id: '' },
  { id: 'review', visible: true, span: 1, title: '', time_range: 0, top_n: 5, source: '', view_id: '' },
  { id: 'actions', visible: true, span: 1, title: '', time_range: 0, top_n: 0, source: '', view_id: '' },
  { id: 'missing_cover_dirs', visible: true, span: 1, title: '', time_range: 0, top_n: 5, source: '', view_id: '' },
  { id: 'disk_cache', visible: true, span: 1, title: '', time_range: 0, top_n: 0, source: '', view_id: '' },
  { id: 'saved_view_counts', visible: true, span: 1, title: '', time_range: 0, top_n: 0, source: '', view_id: '' },
  { id: 'quick_actions', visible: true, span: 1, title: '', time_range: 0, top_n: 0, source: '', view_id: '' },
  { id: 'system_status', visible: true, span: 1, title: '', time_range: 0, top_n: 0, source: '', view_id: '' }
];
/* Fixed M4 extension panels appended to the fixed design home. The profile's
   matching component config (title/params/visible) is honored; default data
   keeps all six visible. */
const HOME_EXTENSION_IDS = ['actions', 'missing_cover_dirs', 'disk_cache', 'saved_view_counts', 'quick_actions', 'system_status'];
const LOCAL_COMPONENT_META = {
  kpi: { title: '关键指标', kind: 'kpi', supports: [] },
  tag_coverage: { title: '标签字段覆盖', kind: 'coverage', supports: [] },
  cover: { title: '封面覆盖率', kind: 'coverage', supports: [] },
  lyrics: { title: '歌词覆盖率', kind: 'coverage', supports: [] },
  trend: { title: '30 天趋势', kind: 'chart', supports: ['time_range'] },
  sources: { title: '来源健康', kind: 'status', supports: ['source'] },
  verification: { title: '写入验证事件', kind: 'status', supports: ['time_range'] },
  writes: { title: '写入统计', kind: 'status', supports: ['time_range'] },
  recent_runs: { title: '最近任务', kind: 'list', supports: ['time_range', 'top_n'] },
  review: { title: '待审核队列', kind: 'list', supports: ['top_n'] },
  actions: { title: '系统动作', kind: 'actions', supports: [] },
  missing_cover_dirs: { title: '缺封面目录', kind: 'list', supports: ['top_n'] },
  disk_cache: { title: '磁盘/缓存', kind: 'status', supports: [] },
  saved_view_counts: { title: '保存视图', kind: 'status', supports: ['view_id'] },
  quick_actions: { title: '快捷动作', kind: 'actions', supports: [] },
  system_status: { title: '系统状态', kind: 'status', supports: [] }
};
const DEFAULT_VIEW_COLUMNS = ['title', 'artist', 'album', 'duration', 'cover', 'lyrics', 'state'];
const DEFAULT_TRACK_ORDER = ['tags', 'cover', 'lyrics', 'tag_candidates', 'cover_candidates', 'lyrics_candidates', 'history', 'files'];
const DEFAULT_PROFILE_THEME = {
  preset: 'default', mode: 'light', primary: '#002FA7', accent: '#4B78F5',
  background: { type: 'preset', value: 'ikb', asset: '' },
  glass: { strength: 0.55, targets: ['topbar', 'summary', 'kpi', 'overlays'] },
  density: 'comfortable', font_scale: 100, font_body_px: 14, font_small_px: 12,
  line_height: 1.5, radius: 'card', display_name: '', avatar: ''
};
const PROFILE_VIEW_COLUMNS = ['title', 'artist', 'album', 'year', 'format', 'duration', 'size', 'mtime', 'cover', 'lyrics', 'state', 'rel_path'];
const PROFILE_VIEW_SORTS = ['rel_path', 'title', 'artist', 'album', 'year', 'mtime', 'size', 'duration_ms', 'format', 'state'];
const PROFILE_FILTERS = ['all', 'missing_cover', 'missing_lyrics', 'missing_title', 'missing_artist', 'missing_album', 'missing_year', 'missing_genre', 'needs_review', 'no_match', 'error'];
const PROFILE_SECTIONS = ['tags', 'cover', 'lyrics', 'tag_candidates', 'cover_candidates', 'lyrics_candidates', 'history', 'files'];
const ROUTE_TITLES = {
  home: '首页', library: '曲库', track: '曲目详情', sources: '来源', runs: '任务',
  preferences: '个性化', notice: '使用须知', login: '登录', notfound: '页面不存在'
};
const NAV_FOR_ROUTE = { home: 'home', library: 'library', track: 'library', sources: 'sources', runs: 'runs', preferences: 'preferences' };

const STATE_LABELS = {
  new: '新发现', queued: '排队中', matched_auto: '自动匹配', needs_review: '待审核',
  no_match: '无匹配', error: '错误', blacklisted: '已驳回'
};
const SOURCE_STATUS = {
  disabled: { label: '未启用', tone: 'muted' },
  ok: { label: '正常', tone: 'ok' },
  degraded: { label: '降级', tone: 'warn' },
  schema_error: { label: '响应结构错误', tone: 'danger' },
  rule_error: { label: '规则错误', tone: 'danger' }
};
const JOB_STATE = {
  queued: { label: '排队中', tone: 'muted' },
  running: { label: '运行中', tone: 'info' },
  verifying: { label: '验证中', tone: 'info' },
  done: { label: '完成', tone: 'ok' },
  failed: { label: '失败', tone: 'danger' },
  canceled: { label: '已取消', tone: 'muted' }
};
const VERIFY_STATE = {
  verified: { label: '验证通过', tone: 'ok' },
  rolled_back: { label: '验证失败，已回滚', tone: 'danger' },
  restore_failed: { label: '恢复失败', tone: 'danger' }
};
const EDIT_FIELDS = [
  { key: 'title', label: '标题', tagFields: ['title'], multiline: false },
  { key: 'artists', label: '艺人', tagFields: ['artist', 'artists'], multiline: true },
  { key: 'album', label: '专辑', tagFields: ['album'], multiline: false },
  { key: 'album_artist', label: '专辑艺人', tagFields: ['album_artist'], multiline: false },
  { key: 'year', label: '年份', tagFields: ['year'], multiline: false },
  { key: 'genre', label: '流派', tagFields: ['genre'], multiline: false },
  { key: 'track_number', label: '曲号', tagFields: ['track_number'], multiline: false },
  { key: 'disc_number', label: '碟号', tagFields: ['disc_number'], multiline: false }
];
const TAG_FIELD_LABELS = {
  title: '标题', artist: '艺人', artists: '艺人', album: '专辑', album_artist: '专辑艺人',
  year: '年份', genre: '流派', track_number: '曲号', disc_number: '碟号'
};
const FIELD_ORDER = ['title', 'artist', 'album', 'album_artist', 'year', 'genre', 'track_number', 'disc_number'];
const TRACK_FILTERS = [
  ['all', '全部'], ['missing_cover', '缺封面'], ['missing_lyrics', '缺歌词'],
  ['missing_title', '缺标题'], ['missing_artist', '缺艺人'], ['missing_album', '缺专辑'],
  ['missing_year', '缺年份'], ['missing_genre', '缺流派'], ['needs_review', '待审核'],
  ['no_match', '无匹配'], ['error', '错误']
];

const state = {
  session: null,
  ui: defaultThemeObject(),
  route: null,
  routeKey: '',
  renderSeq: 0,
  routeAbort: null,
  pollTimer: null,
  pollFn: null,
  pollBusy: false,
  pendingScroll: false,
  noticeInfo: null,
  noticeDialogOpen: false,
  loginBusy: false,
  homeJob: null,
  sourceTests: {},
  sourcePriority: {
    loaded: false, loading: false, saving: false, restoring: false,
    error: null, saveError: null, saveErrorContext: '', savedMessage: '', dirty: false,
    available: [], hasRouting: false, routing: '', routingKnown: true,
    cjkFirst: [], source: '', schemaVersion: '', savedNs: 0, warnings: [],
    base: null, draft: null
  },
  track: null,
  profile: null,
  profiles: { available: false, loaded: false, loading: false, items: [], registry: [], error: null, source: 'local' },
  themeSource: 'local',
  themeBaseline: null,
  serverThemeInjected: false,
  bootTheme: null,
  bootProfileId: null,
  prefsTab: 'profiles',
  themeDraft: null,
  themeDraftDirty: false,
  homeDraft: null,
  homeDraftDirty: false,
  trackDraft: null,
  trackDraftDirty: false,
  homeEdit: false,
  homeComponents: null,
  homeWallTimer: null,
  homeWallBusy: false,
  library: null
};

const dom = {};

/* ------------------------------------------------------------------ helpers */

function $(sel, root) { return (root || document).querySelector(sel); }
function $$(sel, root) { return Array.from((root || document).querySelectorAll(sel)); }
function isObj(v) { return v !== null && typeof v === 'object' && !Array.isArray(v); }
function asArray(v) { return Array.isArray(v) ? v : []; }
function numOrNull(v) { return typeof v === 'number' && Number.isFinite(v) ? v : null; }
function str(v) { return typeof v === 'string' ? v : ''; }
function boolOrNull(v) { return typeof v === 'boolean' ? v : null; }

function appendChildren(parent, children) {
  for (const child of children) {
    if (child === null || child === undefined || child === false) continue;
    if (Array.isArray(child)) appendChildren(parent, child);
    else if (child instanceof Node) parent.appendChild(child);
    else parent.appendChild(document.createTextNode(String(child)));
  }
}

function h(tag, attrs, ...children) {
  const el = document.createElement(tag);
  if (attrs) {
    for (const [key, value] of Object.entries(attrs)) {
      if (value === null || value === undefined || value === false) continue;
      if (key === 'class' || key === 'className') {
        el.className = Array.isArray(value) ? value.filter(Boolean).join(' ') : String(value);
      } else if (key === 'text') {
        el.textContent = String(value);
      } else if (key === 'for') {
        el.htmlFor = String(value);
      } else if (key === 'dataset') {
        if (isObj(value)) for (const [dk, dv] of Object.entries(value)) if (dv !== null && dv !== undefined) el.dataset[dk] = String(dv);
      } else if (key === 'style') {
        if (isObj(value)) for (const [sk, sv] of Object.entries(value)) { if (sv !== null && sv !== undefined) el.style[sk] = String(sv); }
      } else if (key === 'value' && (tag === 'input' || tag === 'textarea' || tag === 'select' || tag === 'option')) {
        el.value = String(value);
      } else if (key === 'checked' || key === 'selected' || key === 'disabled' || key === 'required' || key === 'multiple' || key === 'readOnly') {
        el[key] = Boolean(value);
        if (key === 'readOnly' && value) el.setAttribute('readonly', '');
        if (key !== 'readOnly') el.setAttribute(key === 'checked' ? 'checked' : key === 'selected' ? 'selected' : key, '');
      } else if (key === 'open') {
        el.open = Boolean(value);
      } else if (typeof value === 'function' && key.slice(0, 2) === 'on') {
        el.addEventListener(key.slice(2).toLowerCase(), value);
      } else {
        el.setAttribute(key, String(value));
      }
    }
  }
  appendChildren(el, children);
  return el;
}

function svgIcon(name, cls) {
  const ns = 'http://www.w3.org/2000/svg';
  const svg = document.createElementNS(ns, 'svg');
  svg.setAttribute('class', cls || 'icon');
  svg.setAttribute('aria-hidden', 'true');
  svg.setAttribute('focusable', 'false');
  const use = document.createElementNS(ns, 'use');
  use.setAttribute('href', '#i-' + name);
  svg.appendChild(use);
  return svg;
}

function clearNode(el) { while (el.firstChild) el.removeChild(el.firstChild); }
function replaceChildrenSafe(el, ...nodes) { clearNode(el); appendChildren(el, nodes); }

function replaceContentPreservingFocus(container, newContent) {
  let spec = null;
  const active = document.activeElement;
  if (active && container.contains(active)) {
    spec = {
      key: active.getAttribute ? active.getAttribute('data-focus-key') : null,
      id: active.id || '',
      href: active.getAttribute ? active.getAttribute('href') : null
    };
  }
  container.replaceChildren(newContent);
  if (spec) {
    let target = null;
    if (spec.key) {
      try { target = container.querySelector('[data-focus-key="' + CSS.escape(spec.key) + '"]'); } catch (err) { target = null; }
    }
    if (!target && spec.id) {
      try { target = container.querySelector('#' + CSS.escape(spec.id)); } catch (err) { target = null; }
    }
    if (!target && spec.href) {
      const links = container.querySelectorAll('a[href]');
      for (const link of links) { if (link.getAttribute('href') === spec.href) { target = link; break; } }
    }
    if (target && typeof target.focus === 'function') target.focus({ preventScroll: true });
  }
}

function toNode(content) {
  if (content instanceof Node) return content;
  const frag = document.createDocumentFragment();
  appendChildren(frag, [content]);
  return frag;
}

/* ------------------------------------------------------------- presentation */

function fmtInt(v) {
  if (typeof v !== 'number' || !Number.isFinite(v)) return '—';
  return v.toLocaleString('zh-CN');
}
function fmtPct(v) {
  if (typeof v !== 'number' || !Number.isFinite(v)) return '—';
  const rounded = Math.round(v * 100) / 100;
  return rounded.toLocaleString('zh-CN', { maximumFractionDigits: 2 }) + '%';
}
function fmtPct1(v) {
  if (typeof v !== 'number' || !Number.isFinite(v)) return '—';
  return v.toLocaleString('zh-CN', { minimumFractionDigits: 1, maximumFractionDigits: 1 }) + '%';
}
function fmtBytes(v) {
  if (typeof v !== 'number' || !Number.isFinite(v) || v < 0) return '—';
  if (v < 1024) return v + ' B';
  const units = ['KB', 'MB', 'GB', 'TB'];
  let n = v / 1024;
  let i = 0;
  while (n >= 1024 && i < units.length - 1) { n /= 1024; i++; }
  return (Math.round(n * 10) / 10).toLocaleString('zh-CN') + ' ' + units[i];
}
function fmtDurationMs(ms) {
  if (typeof ms !== 'number' || !Number.isFinite(ms) || ms < 0) return '—';
  const total = Math.round(ms / 1000);
  const s = total % 60;
  const m = Math.floor(total / 60) % 60;
  const hr = Math.floor(total / 3600);
  if (hr > 0) return hr + ':' + String(m).padStart(2, '0') + ':' + String(s).padStart(2, '0');
  return m + ':' + String(s).padStart(2, '0');
}
function fmtElapsed(startNs, endNs) {
  if (typeof startNs !== 'number' || !Number.isFinite(startNs) || startNs <= 0) return '—';
  if (typeof endNs !== 'number' || !Number.isFinite(endNs) || endNs <= 0) return '进行中';
  const diff = Math.max(0, (endNs - startNs) / 1e6);
  const sec = Math.round(diff / 1000);
  if (sec < 60) return sec + ' 秒';
  const min = Math.floor(sec / 60);
  if (min < 60) return min + ' 分 ' + (sec % 60) + ' 秒';
  const hr = Math.floor(min / 60);
  return hr + ' 小时 ' + (min % 60) + ' 分';
}
function dateFromNs(ns) {
  if (typeof ns !== 'number' || !Number.isFinite(ns) || ns <= 0) return null;
  const d = new Date(ns / 1e6);
  return isNaN(d.getTime()) ? null : d;
}
function fmtDateTime(ns, withSeconds) {
  const d = dateFromNs(ns);
  if (!d) return '—';
  try {
    return new Intl.DateTimeFormat('zh-CN', {
      year: 'numeric', month: '2-digit', day: '2-digit',
      hour: '2-digit', minute: '2-digit',
      hour12: false
    }).format(d) + (withSeconds ? ':' + String(d.getSeconds()).padStart(2, '0') : '');
  } catch (err) {
    return d.toLocaleString();
  }
}
function fmtRel(ns) {
  const d = dateFromNs(ns);
  if (!d) return '—';
  const diff = Date.now() - d.getTime();
  if (diff >= 0 && diff < 60000) return '刚刚';
  if (diff >= 60000 && diff < 3600000) return Math.floor(diff / 60000) + ' 分钟前';
  if (diff >= 3600000 && diff < 86400000) return Math.floor(diff / 3600000) + ' 小时前';
  if (diff >= 86400000 && diff < 7 * 86400000) return Math.floor(diff / 86400000) + ' 天前';
  return fmtDateTime(ns);
}
function timeEl(ns, withSeconds) {
  if (typeof ns !== 'number' || !Number.isFinite(ns) || ns <= 0) return h('span', { class: 'muted', text: '—' });
  return h('span', { title: fmtDateTime(ns, true), text: fmtRel(ns) });
}
function fullTime(ns, withSeconds) {
  if (typeof ns !== 'number' || !Number.isFinite(ns) || ns <= 0) return h('span', { class: 'muted', text: '—' });
  return h('span', { title: fmtRel(ns), text: fmtDateTime(ns, withSeconds) });
}
function fileName(relPath) {
  const s = str(relPath);
  if (!s) return '—';
  const parts = s.split(/[\\/]/).filter(Boolean);
  return parts.length ? parts[parts.length - 1] : s;
}
function safeExternalUrl(url) {
  if (typeof url !== 'string' || !url) return '';
  try {
    const u = new URL(url, location.origin);
    if (u.protocol !== 'https:' && u.protocol !== 'http:') return '';
    return u.href;
  } catch (err) { return ''; }
}
function safeApiMediaUrl(url) {
  if (typeof url !== 'string' || !url) return '';
  if (url.charAt(0) !== '/' || url.slice(0, 2) === '//') return '';
  if (/[\u0000-\u001f\u007f]/.test(url)) return '';
  try {
    const u = new URL(url, location.origin);
    if (u.origin !== location.origin) return '';
    if (u.pathname.indexOf('/api/') !== 0) return '';
    return u.pathname + u.search;
  } catch (err) { return ''; }
}
function stateLabel(s) { return STATE_LABELS[s] || (s ? String(s) : '—'); }
function sourceStatus(s) {
  const hit = SOURCE_STATUS[s];
  return hit || { label: s ? String(s) : '未知', tone: 'muted' };
}
function jobStateInfo(s) { return JOB_STATE[s] || { label: s ? String(s) : '—', tone: 'muted' }; }
function verifyStateInfo(s) { return VERIFY_STATE[s] || { label: s ? String(s) : '—', tone: s ? 'warn' : 'muted' }; }
function sourceName(provider) { return provider ? String(provider) : '—'; }
function sourceInitial(provider) {
  const s = String(provider || '?').trim();
  return s ? s.charAt(0).toUpperCase() : '?';
}
function tagFieldLabel(field) { return TAG_FIELD_LABELS[field] || String(field); }

function toneStatusClass(tone) {
  if (tone === 'ok') return 'ok';
  if (tone === 'warn' || tone === 'info') return 'warn';
  if (tone === 'danger') return 'danger';
  return 'muted';
}
function roundChip(label, tone, iconName) {
  const cls = 'round ' + (tone === 'info' ? 'ok' : tone === 'warn' ? 'warn' : tone === 'danger' ? 'danger' : tone === 'ok' ? 'ok' : 'muted');
  return h('span', { class: cls }, iconName ? svgIcon(iconName, 'icon icon-sm') : null, label);
}
function statusInline(label, tone) {
  return h('span', { class: 'status ' + toneStatusClass(tone) }, h('i', { class: 'status-dot ' + (tone === 'info' ? 'ok' : tone === 'warn' ? 'warn' : tone === 'danger' ? 'danger' : tone === 'ok' ? 'ok' : '') }), label);
}
function hashChip(fullSha) {
  const sha = str(fullSha);
  if (!sha) return h('span', { class: 'muted', text: '—' });
  return h('span', { class: 'hash', title: sha, text: sha.slice(0, 8) });
}

/* --------------------------------------------------------------- loading UI */

function loadingBlock(text) {
  return h('div', { class: 'state state-loading page-loading', role: 'status' },
    h('span', { class: 'spinner', 'aria-hidden': 'true' }),
    h('span', { text: text || '正在载入…' }));
}
function errorBlock(err, onRetry) {
  const message = err && err.message ? err.message : String(err);
  const box = h('div', { class: 'state state-error', role: 'alert' },
    h('p', { class: 'state-title', text: '载入失败' }),
    h('p', { class: 'state-text', text: message }));
  if (onRetry) {
    box.appendChild(h('button', { class: 'btn-ghost btn-sm', type: 'button', 'data-focus-key': 'retry', onclick: onRetry }, svgIcon('refresh', 'icon icon-sm'), '重试'));
  }
  return box;
}
function emptyBlock(title, text, extra) {
  return h('div', { class: 'state state-empty' },
    h('p', { class: 'state-title', text: title }),
    text ? h('p', { class: 'state-text', text: text }) : null,
    extra || null);
}
function inlineEmpty(text) { return h('p', { class: 'empty-inline', text }); }

/* --------------------------------------------------------------------- api */

class ApiError extends Error {
  constructor(message, opts) {
    super(message);
    this.name = 'ApiError';
    this.status = opts && typeof opts.status === 'number' ? opts.status : 0;
    this.code = opts && typeof opts.code === 'string' ? opts.code : '';
    this.details = opts && opts.details !== undefined && opts.details !== null ? opts.details : null;
  }
}
function isFileChangedError(err) {
  return !!(err && err.name === 'ApiError' && (err.code === 'file_changed' ||
    (err.status === 409 && /file_changed|文件已被外部修改|文件已变化/.test(err.message || ''))));
}

function parseErrorPayload(data, status, fallback) {
  let message = '';
  let code = '';
  let details = null;
  if (typeof data === 'string') {
    message = data;
  } else if (isObj(data)) {
    if (typeof data.message === 'string') message = data.message;
    if (typeof data.error === 'string') {
      code = data.error;
      if (!message) message = data.error;
    } else if (isObj(data.error)) {
      if (typeof data.error.code === 'string') code = data.error.code;
      if (typeof data.error.message === 'string' && !message) message = data.error.message;
    }
    if (data.details !== undefined && data.details !== null) details = data.details;
  }
  if (!message) message = fallback || ('请求失败（HTTP ' + status + '）');
  return { message, code, details };
}

async function api(method, path, opts) {
  opts = opts || {};
  const upper = String(method || 'GET').toUpperCase();
  const headers = { Accept: 'application/json' };
  if (opts.headers && isObj(opts.headers)) Object.assign(headers, opts.headers);
  if (upper !== 'GET' && upper !== 'HEAD' && opts.sendCsrf !== false && state.session && state.session.csrf) {
    headers['X-CSRF-Token'] = state.session.csrf;
  }
  const init = { method: upper, credentials: 'same-origin', headers };
  if (opts.form instanceof FormData) {
    init.body = opts.form;
  } else if (opts.body !== undefined) {
    headers['Content-Type'] = 'application/json';
    init.body = JSON.stringify(opts.body);
  }
  if (opts.signal) init.signal = opts.signal;
  let res;
  try {
    res = await fetch(path, init);
  } catch (err) {
    if (err && err.name === 'AbortError') throw err;
    throw new ApiError('无法连接服务：' + (err && err.message ? err.message : '网络错误'), { status: 0, code: 'network_error' });
  }
  let data = null;
  if (res.status !== 204) {
    const ct = res.headers.get('content-type') || '';
    if (ct.indexOf('json') !== -1) {
      try { data = await res.json(); } catch (err) { data = null; }
    } else {
      try {
        const txt = await res.text();
        if (txt) data = { message: txt.replace(/\s+/g, ' ').trim().slice(0, 500) };
      } catch (err) { data = null; }
    }
  }
  if (!res.ok) {
    const parsed = parseErrorPayload(data, res.status, '请求失败（HTTP ' + res.status + '）');
    throw new ApiError(parsed.message, { status: res.status, code: parsed.code, details: parsed.details });
  }
  return data;
}

function normalizeSession(data) {
  const d = isObj(data) ? data : {};
  return {
    authenticated: d.authenticated === true,
    csrf: typeof d.csrf === 'string' ? d.csrf : '',
    notice_ack: d.notice_ack === true,
    writable: d.writable === true,
    version: typeof d.version === 'string' ? d.version : ''
  };
}
async function fetchSession() {
  const data = await api('GET', '/api/session', { sendCsrf: false });
  return normalizeSession(data);
}

function isWritable() { return !!(state.session && state.session.authenticated && state.session.writable === true); }

/* ------------------------------------------------------------- auth / notice */

function setLoginMessage(message, kind, retry) {
  const el = dom.loginError;
  clearNode(el);
  el.hidden = !message;
  el.classList.toggle('is-info', kind === 'info');
  el.setAttribute('role', kind === 'info' ? 'status' : 'alert');
  if (message) el.appendChild(document.createTextNode(message));
  if (retry) {
    el.appendChild(document.createTextNode(' '));
    el.appendChild(h('button', { class: 'btn-ghost btn-sm', type: 'button', onclick: function () { location.reload(); } }, svgIcon('refresh', 'icon icon-sm'), '重试连接'));
  }
}
function setLoginBusy(busy) {
  state.loginBusy = busy;
  const btn = dom.loginSubmit;
  btn.disabled = busy;
  btn.setAttribute('aria-busy', busy ? 'true' : 'false');
  btn.textContent = busy ? '正在登录…' : '登录';
}

function showLogin(opts) {
  opts = opts || {};
  stopPolling();
  stopHomeWallTimer();
  if (state.routeAbort) { try { state.routeAbort.abort(); } catch (err) { /* ignore */ } state.routeAbort = null; }
  closeNoticeDialog();
  closeThemePopover();
  dom.boot.hidden = true;
  dom.appView.hidden = true;
  dom.loginView.hidden = false;
  clearNode(dom.routeView);
  state.session = null;
  state.homeJob = null;
  state.sourceTests = {};
  state.track = null;
  setLoginBusy(false);
  setLoginMessage(opts.message || '', opts.kind || 'error', optBool(opts.retry));
  dom.tokenInput.value = '';
  document.title = '登录 · NOMESS';
  if (!opts.noFocus) {
    setTimeout(function () { try { dom.tokenInput.focus(); } catch (err) { /* ignore */ } }, 0);
  }
}
function optBool(v) { return v === true; }

function applyShell() {
  const s = state.session;
  if (!s || !s.authenticated) return;
  dom.topStatusText.textContent = s.writable ? '服务在线' : '只读模式';
  dom.topStatusDot.className = 'status-dot ' + (s.writable ? 'ok' : 'warn');
  dom.topStatus.title = s.version ? ('NOMESS ' + (String(s.version).charAt(0) === 'v' ? s.version : 'v' + s.version)) : '';
  dom.readonlyBanner.hidden = s.writable !== false;
  if (s.writable === false) {
    dom.readonlyText.textContent = '只读模式：服务端返回 writable=false。标签/封面/歌词编辑、候选应用与撤销已禁用；只读浏览仍然可用。具体原因请查看服务端日志与配置。';
  }
  if (s.version) {
    dom.footVersion.hidden = false;
    dom.footVersion.textContent = String(s.version).charAt(0) === 'v' ? s.version : 'v' + s.version;
  } else {
    dom.footVersion.hidden = true;
  }
  syncUiControls();
}

function setButtonBusy(btn, busy, busyText) {
  if (!btn) return;
  if (busy) {
    if (!btn.dataset.originalLabel) btn.dataset.originalLabel = btn.innerHTML;
    btn.disabled = true;
    btn.setAttribute('aria-busy', 'true');
    btn.textContent = busyText || '处理中…';
  } else {
    if (btn.dataset.originalLabel) {
      btn.innerHTML = btn.dataset.originalLabel;
      delete btn.dataset.originalLabel;
    }
    btn.disabled = false;
    btn.removeAttribute('aria-busy');
  }
}

async function onLoginSubmit(ev) {
  ev.preventDefault();
  if (state.loginBusy) return;
  const token = dom.tokenInput.value;
  if (!token) {
    setLoginMessage('请输入访问 token。', 'error');
    dom.tokenInput.focus();
    return;
  }
  setLoginMessage('', 'error');
  setLoginBusy(true);
  try {
    const resp = await api('POST', '/api/login', { body: { token }, sendCsrf: false });
    dom.tokenInput.value = '';
    let session = normalizeSession(resp);
    if (!session.authenticated) session = await fetchSession();
    if (!session.authenticated) {
      throw new ApiError('登录请求已返回，但服务端会话仍未建立。请检查浏览器是否允许本站 cookie。', { status: 0, code: 'login_no_session' });
    }
    if (!session.csrf) {
      throw new ApiError('会话已建立，但服务端没有返回 CSRF token，无法安全执行写入操作。', { status: 0, code: 'missing_csrf' });
    }
    await enterApp(session);
  } catch (err) {
    dom.tokenInput.value = '';
    let message = err && err.message ? err.message : String(err);
    if (err instanceof ApiError && err.status === 429) {
      const d = err.details || {};
      const wait = numOrNull(d.retry_after_seconds) !== null ? d.retry_after_seconds : numOrNull(d.retry_after);
      if (wait !== null) message += '（约 ' + wait + ' 秒后可重试）';
    }
    setLoginMessage(message, 'error');
    try { dom.tokenInput.focus(); } catch (e2) { /* ignore */ }
  } finally {
    setLoginBusy(false);
  }
}

async function onLogout() {
  if (!state.session || !state.session.authenticated) return;
  if (dom.logoutBtn.disabled) return;
  dom.logoutBtn.disabled = true;
  try {
    await api('POST', '/api/logout', { body: {} });
    showLogin({ message: '已退出登录。', kind: 'info', noFocus: false });
  } catch (err) {
    if (err instanceof ApiError && err.status === 401) {
      showLogin({ message: err.message || '会话已失效，请重新登录。', kind: 'error' });
    } else {
      toast(err && err.message ? err.message : String(err), 'error');
    }
  } finally {
    dom.logoutBtn.disabled = false;
  }
}

function onUnauthorized(message) {
  showLogin({ message: message || '会话已失效，请重新登录。', kind: 'error' });
}

function onNoticeRequired(message) {
  if (state.session) state.session.notice_ack = false;
  openBlockingNotice(message || '服务端要求先确认使用须知。');
}
function handleFailure(err) {
  if (!(err instanceof ApiError)) return false;
  if (err.status === 401) { onUnauthorized(err.message); return true; }
  if (err.status === 409 && err.code === 'notice_required') { onNoticeRequired(err.message); return true; }
  return false;
}

function normalizeNotice(data) {
  const d = isObj(data) ? data : {};
  const backup = isObj(d.backup) ? d.backup : null;
  return {
    version: str(d.version),
    ack: d.ack === true,
    accepted_ns: numOrNull(d.accepted_ns) || 0,
    accepted_via: str(d.accepted_via),
    accepted_remote: str(d.accepted_remote),
    text: str(d.text),
    roots: Array.isArray(d.roots) ? d.roots.filter(function (r) { return typeof r === 'string' && r.trim() !== ''; }) : [],
    writable: boolOrNull(d.writable),
    backup: backup
  };
}
async function loadNoticeInfo() {
  const data = await api('GET', '/api/notice');
  return normalizeNotice(data);
}

function backupPolicyText(info) {
  if (!info) return '';
  const b = info.backup;
  if (!b) return '';
  const parts = [];
  if (typeof b.retain_backups === 'boolean') {
    parts.push(b.retain_backups ? '验证通过后保留旧版本备份供 Undo' : '验证通过后不保留旧版本备份');
  }
  const days = numOrNull(b.backup_keep_days);
  if (days !== null) parts.push('保留 ' + fmtInt(days) + ' 天');
  const gb = numOrNull(b.backup_max_gb);
  if (gb !== null) parts.push('容量上限 ' + fmtInt(gb) + ' GB');
  return parts.join('；');
}

function noticeContent(info, opts) {
  opts = opts || {};
  const frag = document.createDocumentFragment();
  frag.appendChild(h('p', null,
    h('strong', { text: '本服务会写入曲库文件。' }),
    ' 本须知',
    h('strong', { text: '仅首次自动弹，此后不自动弹' }),
    '：只在安装后第一次使用时自动显示一次；确认后，任何页面、会话、重启、token 轮换或修改曲库根目录都不再自动弹出。以后可以从顶部或页脚的“使用须知”主动查看。'));
  frag.appendChild(h('p', { text: '本服务以它自己的运行用户身份，在下面这些目录里写文件：' }));
  if (info && info.roots.length) {
    const list = h('div', { class: 'notice-roots' });
    for (const root of info.roots) list.appendChild(h('code', { text: root }));
    frag.appendChild(list);
  } else if (info) {
    frag.appendChild(h('p', { class: 'notice-warn', text: '服务端未报告任何曲库根目录（roots 为空）。写入目标仍以服务端配置为准。' }));
  } else {
    frag.appendChild(h('p', { class: 'notice-warn', text: '当前未能从服务端读取曲库根目录与备份策略；下面只列出固定流程说明，写入目标以部署配置为准。' }));
  }
  frag.appendChild(h('p', { text: '会写什么：' }));
  frag.appendChild(h('ul', null,
    h('li', null, '修改 FLAC / MP3 的标签（标题、艺人、专辑、年份、曲号等）；'),
    h('li', null, '写专辑目录的 ', h('code', { text: 'cover.jpg' }), ' 或 ', h('code', { text: 'cover.png' }), '；'),
    h('li', null, '写音频旁的同名 ', h('code', { text: '.lrc' }), '（sidecar 歌词）。')));
  frag.appendChild(h('p', null,
    '不会做什么：不重命名、不移动、不删除音频；不下载音频、不转码；不修改 ',
    h('code', { text: 'navidrome.db' }),
    '；不改曲库之外的任何路径。标签只改元数据块，不改编码后的音频区。'));
  frag.appendChild(h('p', null,
    h('strong', { text: '写入不是静默的：' }),
    ' 每次写入前先留回滚备份，备份做不出来就不写；写入后回读标签 / 封面 / 歌词并比对音频区哈希；验证不通过会自动恢复备份，原文件回到写入前状态。恢复也失败会明确告警并保留备份与现场。'));
  frag.appendChild(h('p', { text: '写入从哪里来：你在这里手工保存标签/封面/歌词；自动刮削只写通过硬门槛的候选，低置信候选只进审核，不写文件。页面只有在服务端返回 verified 后才显示写入成功；入队不等于成功。' }));
  if (info) {
    const policy = backupPolicyText(info);
    if (policy) frag.appendChild(h('p', null, h('strong', { text: '当前备份保留策略：' }), policy + '。'));
    if (info.writable === false) {
      frag.appendChild(h('p', { class: 'notice-warn', text: '当前服务端报告只读（writable=false）：确认后进入只读界面，写入操作仍会被禁用。' }));
    } else if (info.writable === true) {
      frag.appendChild(h('p', { text: '当前服务端报告可写（writable=true）。' }));
    }
  }
  frag.appendChild(h('p', { text: '请确认：你已备份或快照曲库；运行用户对上述目录有写权限（没有权限时服务为只读模式）；自动匹配可能出错，第一次请先在曲库副本上跑一轮并 Undo，确认备份/恢复流程正常。' }));
  return frag;
}

function renderNoticeModal(info) {
  clearNode(dom.noticeCopy);
  appendChildren(dom.noticeCopy, [noticeContent(info)]);
}

function closeNoticeDialog() {
  state.noticeDialogOpen = false;
  if (dom.noticeDialog && dom.noticeDialog.open) {
    try { dom.noticeDialog.close(); } catch (err) { /* ignore */ }
  }
}

function openBlockingNotice(reason) {
  if (!state.session || !state.session.authenticated) return;
  state.noticeDialogOpen = true;
  dom.noticeAck.checked = false;
  dom.noticeConfirm.disabled = true;
  dom.noticeError.hidden = !reason;
  dom.noticeError.textContent = reason || '';
  renderNoticeModal(state.noticeInfo);
  if (!dom.noticeDialog.open) {
    try { dom.noticeDialog.showModal(); } catch (err) {
      try { dom.noticeDialog.setAttribute('open', ''); } catch (err2) { /* ignore */ }
    }
  }
  loadNoticeInfo().then(function (info) {
    state.noticeInfo = info;
    if (state.noticeDialogOpen && state.session && state.session.authenticated) {
      renderNoticeModal(info);
    }
    if (info.ack && state.session) {
      /* Server says it is already recorded. Do not trap the user behind a stale modal. */
      state.session.notice_ack = true;
      closeNoticeDialog();
    }
  }).catch(function (err) {
    if (err instanceof ApiError && err.status === 401) { onUnauthorized(err.message); return; }
    if (state.noticeDialogOpen && dom.noticeError.hidden) {
      dom.noticeError.hidden = false;
      dom.noticeError.textContent = '读取当前根目录/备份策略失败：' + (err && err.message ? err.message : String(err));
    }
  });
}

async function onNoticeAccept() {
  if (!dom.noticeAck.checked) return;
  if (dom.noticeConfirm.disabled) return;
  dom.noticeConfirm.disabled = true;
  dom.noticeError.hidden = true;
  const original = dom.noticeConfirm.textContent;
  dom.noticeConfirm.textContent = '正在确认…';
  try {
    const data = await api('POST', '/api/notice/accept', { body: { accept: true } });
    const info = normalizeNotice(data);
    if (!info.ack) {
      throw new ApiError('服务端返回成功，但须知状态仍为未确认；请刷新页面后重试。', { status: 0, code: 'notice_not_acked' });
    }
    state.noticeInfo = info;
    if (state.session) state.session.notice_ack = true;
    closeNoticeDialog();
    announce('使用须知已确认。');
    toast('使用须知已确认。', 'ok');
    if (state.route && state.route.name === 'notice') renderRoute({ nav: false });
  } catch (err) {
    if (err instanceof ApiError && err.status === 401) { onUnauthorized(err.message); return; }
    dom.noticeError.hidden = false;
    dom.noticeError.textContent = err && err.message ? err.message : String(err);
  } finally {
    dom.noticeConfirm.textContent = original;
    dom.noticeConfirm.disabled = !dom.noticeAck.checked || !state.noticeDialogOpen;
  }
}

/* ------------------------------------------------------- profile / theme engine */

function deepClone(v) {
  if (v === undefined) return undefined;
  try { return JSON.parse(JSON.stringify(v)); } catch (err) { return null; }
}
function isHexColor(v) {
  return typeof v === 'string' && /^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$/.test(v);
}
function validProfileThemePreset(v) {
  return THEME_PRESET_OPTIONS.some(function (o) { return o.id === v; });
}
function resolveThemeMode(theme) {
  const t = isObj(theme) ? theme : DEFAULT_PROFILE_THEME;
  if (t.mode === 'dark') return 'dark';
  if (t.mode === 'light') return 'light';
  try {
    if (window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)').matches) return 'dark';
  } catch (err) { /* ignore */ }
  return 'light';
}
function themesSame(a, b) {
  try { return JSON.stringify(a) === JSON.stringify(b); } catch (err) { return false; }
}
function defaultThemeObject() {
  return deepClone(DEFAULT_PROFILE_THEME);
}
function normalizeTheme(raw) {
  const base = defaultThemeObject();
  const d = isObj(raw) ? raw : {};
  const out = {};
  out.preset = validProfileThemePreset(d.preset) ? d.preset : 'custom';
  out.mode = (d.mode === 'light' || d.mode === 'dark' || d.mode === 'system') ? d.mode : base.mode;
  out.primary = isHexColor(d.primary) ? d.primary : base.primary;
  out.accent = isHexColor(d.accent) ? d.accent : base.accent;
  const bg = isObj(d.background) ? d.background : {};
  out.background = {
    type: (bg.type === 'solid' || bg.type === 'gradient' || bg.type === 'preset' || bg.type === 'image') ? bg.type : base.background.type,
    value: typeof bg.value === 'string' ? bg.value : base.background.value,
    asset: typeof bg.asset === 'string' ? bg.asset : base.background.asset
  };
  const glass = isObj(d.glass) ? d.glass : {};
  out.glass = {
    strength: (typeof glass.strength === 'number' && Number.isFinite(glass.strength)) ? Math.max(0, Math.min(1, glass.strength)) : base.glass.strength,
    targets: Array.isArray(glass.targets) ? glass.targets.filter(function (x) { return typeof x === 'string'; }) : base.glass.targets.slice()
  };
  out.density = (d.density === 'compact' || d.density === 'comfortable') ? d.density : base.density;
  out.font_scale = (typeof d.font_scale === 'number' && Number.isFinite(d.font_scale)) ? Math.round(d.font_scale) : base.font_scale;
  out.font_body_px = (typeof d.font_body_px === 'number' && Number.isFinite(d.font_body_px)) ? Math.round(d.font_body_px) : base.font_body_px;
  out.font_small_px = (typeof d.font_small_px === 'number' && Number.isFinite(d.font_small_px)) ? Math.round(d.font_small_px) : base.font_small_px;
  out.line_height = (typeof d.line_height === 'number' && Number.isFinite(d.line_height)) ? d.line_height : base.line_height;
  out.radius = (d.radius === 'card' || d.radius === 'dialog' || d.radius === 'pill') ? d.radius : base.radius;
  out.display_name = typeof d.display_name === 'string' ? d.display_name.slice(0, 80) : '';
  out.avatar = (d.avatar === 'avatar') ? 'avatar' : '';
  return out;
}
function defaultProfileData() {
  return {
    schema_version: PROFILE_SCHEMA_VERSION,
    theme: defaultThemeObject(),
    home: { mode: 'design', components: deepClone(HOME_COMPONENT_DEFAULT), refresh_seconds: 0 },
    views: [{
      id: 'all', name: '全部曲目', root: 0, dir: '', filter: 'all', q: '',
      sort: 'rel_path', order: 'asc', page_size: 100,
      columns: DEFAULT_VIEW_COLUMNS.slice(), layout: 'list', cover_size: 'sm', density: 'comfortable', pinned: true
    }],
    library: { default_view_id: 'all', remember_last: true },
    track: {
      collapsed: [], order: DEFAULT_TRACK_ORDER.slice(), advanced: false,
      cover_size: 'md', lyrics_size: 'md', editor_width: 'normal'
    }
  };
}
function normalizeView(raw) {
  const d = isObj(raw) ? raw : {};
  return {
    id: typeof d.id === 'string' ? d.id : '',
    name: typeof d.name === 'string' ? d.name : '',
    root: (typeof d.root === 'number' && Number.isFinite(d.root)) ? d.root : 0,
    dir: typeof d.dir === 'string' ? d.dir : '',
    filter: typeof d.filter === 'string' ? d.filter : 'all',
    q: typeof d.q === 'string' ? d.q : '',
    sort: typeof d.sort === 'string' ? d.sort : 'rel_path',
    order: d.order === 'desc' ? 'desc' : 'asc',
    page_size: (typeof d.page_size === 'number' && Number.isFinite(d.page_size)) ? d.page_size : 100,
    columns: Array.isArray(d.columns) ? d.columns.filter(function (x) { return typeof x === 'string'; }) : DEFAULT_VIEW_COLUMNS.slice(),
    layout: d.layout === 'grid' ? 'grid' : 'list',
    cover_size: (d.cover_size === 'sm' || d.cover_size === 'md' || d.cover_size === 'lg') ? d.cover_size : 'sm',
    density: d.density === 'compact' ? 'compact' : 'comfortable',
    pinned: d.pinned === true
  };
}
function normalizeProfileData(raw) {
  let d = raw;
  if (typeof d === 'string') {
    try { d = JSON.parse(d); } catch (err) { d = null; }
  }
  const base = defaultProfileData();
  if (!isObj(d)) return base;
  const out = base;
  out.theme = normalizeTheme(d.theme);
  const home = isObj(d.home) ? d.home : {};
  if (Array.isArray(home.components) && home.components.length) {
    const seen = {};
    out.home.components = [];
    home.components.forEach(function (c) {
      if (!isObj(c) || typeof c.id !== 'string' || seen[c.id]) return;
      if (!LOCAL_COMPONENT_META[c.id] && !(state.profiles.registry && (state.profiles.registry.components || []).some(function (x) { return x.id === c.id; }))) return;
      seen[c.id] = true;
      out.home.components.push({
        id: c.id,
        visible: c.visible === true,
        span: (typeof c.span === 'number' && c.span >= 1 && c.span <= 3) ? c.span : 1,
        title: typeof c.title === 'string' ? c.title : '',
        time_range: (typeof c.time_range === 'number' && [0, 7, 30, 90].indexOf(c.time_range) !== -1) ? c.time_range : 0,
        top_n: (typeof c.top_n === 'number' && c.top_n >= 0 && c.top_n <= 20) ? c.top_n : 0,
        source: typeof c.source === 'string' ? c.source : '',
        view_id: typeof c.view_id === 'string' ? c.view_id : ''
      });
    });
    const known = {};
    for (const c of out.home.components) known[c.id] = true;
    HOME_COMPONENT_DEFAULT.forEach(function (c) { if (!known[c.id]) out.home.components.push(deepClone(c)); });
  } else {
    out.home.components = deepClone(HOME_COMPONENT_DEFAULT);
  }
  out.home.mode = home.mode === 'components' ? 'components' : 'design';
  out.home.refresh_seconds = (home.refresh_seconds === 30 || home.refresh_seconds === 60) ? home.refresh_seconds : 0;
  out.views = Array.isArray(d.views) ? d.views.filter(isObj).map(normalizeView).filter(function (v) { return v.id && v.name; }) : deepClone(base.views);
  const lib = isObj(d.library) ? d.library : {};
  out.library = {
    default_view_id: typeof lib.default_view_id === 'string' ? lib.default_view_id : base.library.default_view_id,
    remember_last: lib.remember_last === true
  };
  const tr = isObj(d.track) ? d.track : {};
  out.track = {
    collapsed: Array.isArray(tr.collapsed) ? tr.collapsed.filter(function (x) { return typeof x === 'string' && x; }) : [],
    order: Array.isArray(tr.order) ? tr.order.filter(function (x) { return typeof x === 'string' && x; }) : base.track.order.slice(),
    advanced: tr.advanced === true,
    cover_size: (tr.cover_size === 'sm' || tr.cover_size === 'md' || tr.cover_size === 'lg') ? tr.cover_size : 'md',
    lyrics_size: (tr.lyrics_size === 'sm' || tr.lyrics_size === 'md' || tr.lyrics_size === 'lg') ? tr.lyrics_size : 'md',
    editor_width: tr.editor_width === 'wide' ? 'wide' : 'normal'
  };
  return out;
}
function normalizeProfileView(raw) {
  const d = isObj(raw) ? raw : {};
  let data = d.data;
  if (data === undefined && typeof d.data_json === 'string') {
    try { data = JSON.parse(d.data_json); } catch (err) { data = null; }
  }
  return {
    id: numOrNull(d.id),
    name: str(d.name),
    is_default: d.is_default === true,
    is_active: d.is_active === true,
    schema_version: numOrNull(d.schema_version),
    data: normalizeProfileData(data),
    assets: isObj(d.assets) ? d.assets : null,
    created_ns: numOrNull(d.created_ns),
    updated_ns: numOrNull(d.updated_ns)
  };
}
function profileAssetUrl(profile, kind) {
  if (!isObj(profile) || !isObj(profile.assets)) return '';
  const a = profile.assets[kind];
  if (!isObj(a)) return '';
  const url = str(a.url);
  if (url) return safeApiMediaUrl(url) || '';
  if (profile.id !== null && profile.id !== undefined) return '/api/profiles/' + encodeURIComponent(profile.id) + '/' + kind;
  return '';
}
function themeBackgroundFor(theme, mode, profile) {
  const b = isObj(theme.background) ? theme.background : {};
  const reg = state.profiles.registry && isObj(state.profiles.registry.backgrounds) ? state.profiles.registry.backgrounds : LOCAL_BACKGROUNDS;
  const gradients = asArray(reg.gradients);
  const presets = asArray(reg.presets);
  function find(list, id) {
    return list.find(function (x) { return isObj(x) && x.id === id; }) || null;
  }
  function gradientFor(ch) {
    const colors = mode === 'dark' ? asArray(ch.dark) : asArray(ch.light);
    if (!colors.length) return '';
    if (colors.length === 1) return colors[0];
    return 'linear-gradient(135deg, ' + colors.join(', ') + ')';
  }
  if (b.type === 'solid') return isHexColor(b.value) ? b.value : '';
  if (b.type === 'image') {
    const url = profileAssetUrl(profile, 'background');
    if (url) return 'url("' + url.replace(/"/g, '%22') + '") center/cover no-repeat fixed';
    return '';
  }
  if (b.type === 'gradient') {
    const ch = find(gradients, b.value);
    return ch ? gradientFor(ch) : '';
  }
  if (b.type === 'preset') {
    const ch = find(presets, b.value);
    return ch ? gradientFor(ch) : '';
  }
  return '';
}
function themeInkFor(mode) {
  return mode === 'dark' ? { ink: '#F1F4FF', muted: '#AFBBD8' } : { ink: '#0A1230', muted: '#56627C' };
}
function radiusValuesFor(r) {
  if (r === 'dialog') return { card: 28, dialog: 28, pill: 999 };
  if (r === 'pill') return { card: 999, dialog: 999, pill: 999 };
  return { card: 24, dialog: 28, pill: 999 };
}
function applyThemeToRoot(theme, opts) {
  const root = document.documentElement;
  const t = normalizeTheme(theme);
  const mode = resolveThemeMode(t);
  root.setAttribute('data-theme', mode);
  root.setAttribute('data-theme-mode', t.mode);
  root.setAttribute('data-density', t.density);
  root.setAttribute('data-radius', t.radius);
  root.setAttribute('data-bigscreen', t.preset === 'bigscreen' ? 'true' : 'false');
  root.setAttribute('data-bg-kind', t.background.type);
  root.setAttribute('data-bg-mode', mode);
  root.setAttribute('data-glass-targets', t.glass.targets.filter(function (x) {
    return GLASS_TARGETS.some(function (g) { return g[0] === x; });
  }).join(' '));
  if (opts && opts.attrsOnly) return;

  const inkMuted = themeInkFor(mode);
  const radius = radiusValuesFor(t.radius);
  let bg = themeBackgroundFor(t, mode, state.profile);
  if (!bg) {
    const fallback = mode === 'dark' ? '#0A1228' : '#F6F8FF';
    bg = fallback;
  }
  let ambient = 1;
  if (t.background.type === 'solid' || t.background.type === 'image') ambient = 0.15;
  else if (t.background.type === 'gradient') ambient = 0.55;

  const vars = {
    '--lyra-theme-primary': t.primary,
    '--lyra-theme-accent': t.accent,
    '--lyra-theme-ink': inkMuted.ink,
    '--lyra-theme-muted': inkMuted.muted,
    '--lyra-theme-background': bg,
    '--lyra-theme-font-scale': (t.font_scale / 100).toFixed(2),
    '--lyra-theme-font-body-px': t.font_body_px + 'px',
    '--lyra-theme-font-small-px': t.font_small_px + 'px',
    '--lyra-theme-line-height': t.line_height.toFixed(2),
    '--lyra-theme-radius-card': radius.card + 'px',
    '--lyra-theme-radius-dialog': radius.dialog + 'px',
    '--lyra-theme-radius-pill': radius.pill + 'px',
    '--lyra-theme-glass-strength': t.glass.strength.toFixed(2),
    '--ink': inkMuted.ink,
    '--ink-2': inkMuted.ink,
    '--muted': inkMuted.muted,
    '--body-bg': bg,
    '--r-card': radius.card + 'px',
    '--r-dialog': radius.dialog + 'px',
    '--r-pill': radius.pill + 'px',
    '--ambient-opacity': String(ambient),
    '--font-scale': String(t.font_scale / 100)
  };
  for (const [k, v] of Object.entries(vars)) root.style.setProperty(k, v);
}
function loadLocalTheme() {
  try {
    const raw = window.localStorage.getItem(LOCAL_THEME_KEY);
    if (raw) {
      const parsed = JSON.parse(raw);
      if (isObj(parsed)) return normalizeTheme(parsed.theme && isObj(parsed.theme) ? parsed.theme : parsed);
    }
  } catch (err) { /* storage unavailable */ }
  try {
    const legacy = JSON.parse(window.localStorage.getItem(UI_KEY) || 'null');
    if (isObj(legacy)) {
      const t = defaultThemeObject();
      if (legacy.theme === 'dark') { t.preset = 'dark'; t.mode = 'dark'; t.primary = '#002FA7'; t.accent = '#86A9FF'; }
      if (legacy.density === 'compact') t.density = 'compact';
      return t;
    }
  } catch (err) { /* storage unavailable */ }
  return defaultThemeObject();
}
function saveLocalTheme(theme) {
  try { window.localStorage.setItem(LOCAL_THEME_KEY, JSON.stringify({ schema_version: 1, theme: normalizeTheme(theme) })); } catch (err) { /* ignore */ }
  try { window.localStorage.setItem(UI_KEY, JSON.stringify({ theme: resolveThemeMode(theme), density: normalizeTheme(theme).density })); } catch (err) { /* ignore */ }
}
function loadUi() {
  if (state.serverThemeInjected && state.bootTheme) return normalizeTheme(state.bootTheme);
  return loadLocalTheme();
}
function saveUi() {
  if (state.themeSource === 'local') saveLocalTheme(state.ui);
}
function currentThemeModeLabel(theme) {
  const t = isObj(theme) ? theme : state.ui;
  if (t.preset === 'default') return '克莱因蓝';
  if (t.preset === 'dark') return '克莱因蓝 · 深色';
  if (t.preset === 'system') return '跟随系统';
  if (t.preset === 'compact') return '紧凑';
  if (t.preset === 'bigscreen') return '大屏';
  return '自定义';
}
function profileDisplayName() {
  const display = state.ui && typeof state.ui.display_name === 'string' ? state.ui.display_name.trim() : '';
  if (display) return display.slice(0, 80);
  if (state.profile && state.profile.name) return String(state.profile.name);
  return '本机主题';
}
function updateProfileChrome() {
  const active = state.profile;
  const sourceLabel = state.themeSource === 'local' ? '本机临时主题（服务端配置档未提供）' : '服务端配置档';
  const themeLabelText = currentThemeModeLabel(state.ui);
  if (dom.themeLabel) dom.themeLabel.textContent = themeLabelText;
  if (dom.footTheme) dom.footTheme.textContent = profileDisplayName() + ' · ' + (THEME_PRESET_LABELS[state.ui.preset] || '自定义');
  if (dom.footSource) dom.footSource.textContent = state.themeSource === 'local' ? '本机临时主题' : '服务端配置档';
  if (dom.profileChip) {
    dom.profileChip.hidden = false;
    const name = profileDisplayName().slice(0, 40);
    if (dom.profileChipName) dom.profileChipName.textContent = name;
    if (dom.profileChipAvatar) {
      clearNode(dom.profileChipAvatar);
      const url = state.ui && state.ui.avatar ? profileAssetUrl(active, 'avatar') : '';
      if (url) {
        const img = h('img', { src: url, alt: '', 'aria-hidden': 'true' });
        img.addEventListener('error', function () { replaceChildrenSafe(dom.profileChipAvatar, document.createTextNode((name || 'N').charAt(0))); });
        dom.profileChipAvatar.appendChild(img);
      } else {
        dom.profileChipAvatar.textContent = (name || 'N').charAt(0);
      }
    }
  }
  if (dom.profileSource) dom.profileSource.textContent = sourceLabel;
  updateThemePopupLabels();
}
function updateThemePopupLabels() {
  if (!dom.themePop) return;
  $$('[data-set-theme]', dom.themePop).forEach(function (btn) {
    const mode = btn.getAttribute('data-set-theme');
    btn.setAttribute('aria-pressed', resolveThemeMode(state.ui) === mode ? 'true' : 'false');
  });
  $$('[data-set-density]', dom.themePop).forEach(function (btn) {
    btn.setAttribute('aria-pressed', btn.getAttribute('data-set-density') === state.ui.density ? 'true' : 'false');
  });
}
function syncUiControls() {
  applyThemeToRoot(state.ui);
  updateProfileChrome();
}
function themePresetData(presetId) {
  const t = defaultThemeObject();
  t.preset = presetId;
  if (presetId === 'dark') {
    t.mode = 'dark'; t.primary = '#002FA7'; t.accent = '#86A9FF';
  } else if (presetId === 'system') {
    t.mode = 'system'; t.primary = '#002FA7'; t.accent = '#86A9FF';
  } else if (presetId === 'compact') {
    t.mode = 'light'; t.density = 'compact'; t.font_scale = 95; t.line_height = 1.45;
  } else if (presetId === 'bigscreen') {
    t.mode = 'dark'; t.primary = '#002FA7'; t.accent = '#86A9FF';
    t.font_scale = 115; t.font_body_px = 16; t.font_small_px = 13; t.line_height = 1.65;
  } else if (presetId === 'custom') {
    return normalizeTheme(state.ui);
  }
  return t;
}
function themeDraftBlocked() {
  if (hasUnsavedPrefsDraft()) {
    toast('当前有未保存的偏好草稿；请先保存或放弃。', 'error');
    return true;
  }
  return false;
}
async function saveActiveTheme(theme, opts) {
  opts = opts || {};
  if (!state.profile) return false;
  const data = deepClone(state.profile.data);
  data.theme = normalizeTheme(theme);
  const patched = await api('PUT', '/api/profiles/' + encodeURIComponent(state.profile.id), { body: { data } });
  const updated = normalizeProfileView(patched);
  state.profile = updated;
  const idx = state.profiles.items.findIndex(function (p) { return String(p.id) === String(updated.id); });
  if (idx !== -1) state.profiles.items[idx] = updated;
  state.ui = normalizeTheme(updated.data.theme);
  state.themeBaseline = normalizeTheme(updated.data.theme);
  state.themeSource = 'server';
  if (!opts.silent) syncUiControls();
  return true;
}
async function quickApplyThemePreset(presetId) {
  if (themeDraftBlocked()) return;
  if (themeDraftBusy) return;
  themeDraftBusy = true;
  const previous = normalizeTheme(state.ui);
  const next = themePresetData(presetId);
  if (presetId === 'custom') { themeDraftBusy = false; return; }
  applyThemeToRoot(next);
  state.ui = next;
  updateProfileChrome();
  if (!state.profile || state.themeSource === 'local') {
    state.themeSource = 'local';
    state.themeBaseline = normalizeTheme(next);
    saveLocalTheme(next);
    syncUiControls();
    themeDraftBusy = false;
    return;
  }
  try {
    await saveActiveTheme(next, { silent: true });
    syncUiControls();
  } catch (err) {
    if (err && err.name === 'AbortError') { themeDraftBusy = false; return; }
    state.ui = previous;
    syncUiControls();
    if (handleFailure(err)) { themeDraftBusy = false; return; }
    toast('外观保存失败：' + (err && err.message ? err.message : String(err)), 'error');
  } finally {
    themeDraftBusy = false;
  }
}
function setTheme(mode) {
  if (mode !== 'light' && mode !== 'dark') return;
  quickApplyThemePreset(mode === 'dark' ? 'dark' : 'default');
}
async function quickApplyDensity(density) {
  if (density !== 'comfortable' && density !== 'compact') return;
  if (themeDraftBlocked()) return;
  if (themeDraftBusy) return;
  themeDraftBusy = true;
  const previous = normalizeTheme(state.ui);
  const next = normalizeTheme(state.ui);
  next.density = density;
  if (next.preset !== 'custom') next.preset = 'custom';
  applyThemeToRoot(next);
  state.ui = next;
  updateProfileChrome();
  if (!state.profile || state.themeSource === 'local') {
    state.themeBaseline = normalizeTheme(next);
    saveLocalTheme(next);
    syncUiControls();
    themeDraftBusy = false;
    return;
  }
  try {
    await saveActiveTheme(next, { silent: true });
    syncUiControls();
  } catch (err) {
    state.ui = previous;
    syncUiControls();
    if (handleFailure(err)) { themeDraftBusy = false; return; }
    toast('密度保存失败：' + (err && err.message ? err.message : String(err)), 'error');
  } finally {
    themeDraftBusy = false;
  }
}
function setDensity(density) { quickApplyDensity(density); }
function resetAppearance() {
  const t = themePresetData('default');
  state.ui = t;
  state.themeSource = 'local';
  state.themeBaseline = normalizeTheme(t);
  saveLocalTheme(t);
  syncUiControls();
}

function openThemePopover() {
  dom.themePop.hidden = false;
  dom.themeToggle.setAttribute('aria-expanded', 'true');
}
function closeThemePopover(returnFocus) {
  if (!dom.themePop || dom.themePop.hidden) return;
  dom.themePop.hidden = true;
  dom.themeToggle.setAttribute('aria-expanded', 'false');
  if (returnFocus) dom.themeToggle.focus();
}

let themeDraftBusy = false;

/* --------------------------------------------------------------- profiles API */

function readBootProfile() {
  let boot = null;
  const el = document.getElementById('lyra-boot-profile');
  if (el) {
    try { boot = JSON.parse(el.textContent || ''); } catch (err) { boot = null; }
  }
  if (!isObj(boot) && isObj(window.__LYRA_BOOT_PROFILE__)) boot = window.__LYRA_BOOT_PROFILE__;
  if (!isObj(boot) || !isObj(boot.theme)) return null;
  return boot;
}
function detectServerTheme() {
  const root = document.documentElement;
  const styleEl = document.getElementById('lyra-theme-vars') || document.querySelector('style[data-lyra-theme]');
  const bootEl = document.getElementById('lyra-boot-profile');
  const attr = root.hasAttribute('data-profile-id') || root.hasAttribute('data-theme-mode');
  return !!(styleEl || bootEl || attr);
}
function profilesUnavailableError(err) {
  const status = err instanceof ApiError ? err.status : 0;
  const code = err instanceof ApiError ? err.code : '';
  const msg = err && err.message ? err.message : '配置档接口不可用';
  return { status, code, message: msg };
}
async function loadProfiles(opts) {
  opts = opts || {};
  if (!state.session || !state.session.authenticated) return false;
  state.profiles.loading = true;
  try {
    const raw = await api('GET', '/api/profiles', opts.signal ? { signal: opts.signal } : undefined);
    const items = asArray(raw && raw.items).filter(isObj).map(normalizeProfileView);
    if (!items.length) {
      state.profiles.available = false;
      state.profiles.loaded = true;
      state.profiles.items = [];
      state.profiles.error = '服务端返回 0 个配置档；未伪造配置档，继续使用当前展示来源。';
      return false;
    }
    state.profiles.available = true;
    state.profiles.loaded = true;
    state.profiles.items = items;
    state.profiles.registry = isObj(raw.registry) ? raw.registry : null;
    state.profiles.error = null;
    const activeId = raw.active_id !== undefined && raw.active_id !== null ? raw.active_id : null;
    const active = items.find(function (p) { return activeId !== null ? String(p.id) === String(activeId) : p.is_active === true; })
      || items.find(function (p) { return p.is_active === true; })
      || items.find(function (p) { return p.is_default === true; });
    if (!active) {
      state.profiles.available = false;
      state.profiles.error = '服务端未指明当前配置档；未猜测或伪造配置档。';
      return false;
    }
    state.profile = active;
    state.ui = normalizeTheme(active.data.theme);
    state.themeBaseline = normalizeTheme(active.data.theme);
    state.themeSource = 'server';
    state.themeDraft = null;
    state.themeDraftDirty = false;
    syncUiControls();
    return true;
  } catch (err) {
    if (err && err.name === 'AbortError') throw err;
    if (err instanceof ApiError && err.status === 401) { onUnauthorized(err.message); return false; }
    state.profiles.loading = false;
    state.profiles.loaded = true;
    state.profiles.available = false;
    state.profiles.error = profilesUnavailableError(err);
    if (state.serverThemeInjected && state.bootTheme) {
      state.ui = normalizeTheme(state.bootTheme);
      state.themeSource = 'server-boot';
    } else {
      state.themeSource = 'local';
      state.ui = loadLocalTheme();
    }
    state.themeBaseline = normalizeTheme(state.ui);
    syncUiControls();
    return false;
  } finally {
    state.profiles.loading = false;
  }
}
async function refreshProfilesAndRerender() {
  const ok = await loadProfiles();
  if (ok) {
    if (state.route && state.route.name === 'preferences') renderRoute({ nav: false });
    else { syncUiControls(); if (state.route && state.route.name === 'home') renderRoute({ nav: false }); }
  } else {
    syncUiControls();
  }
}
function profileById(id) {
  return state.profiles.items.find(function (p) { return String(p.id) === String(id); }) || null;
}
async function activateProfile(id) {
  const raw = await api('POST', '/api/profiles/' + encodeURIComponent(id) + '/activate', { body: {} });
  const p = normalizeProfileView(raw);
  state.profile = p;
  state.ui = normalizeTheme(p.data.theme);
  state.themeSource = 'server';
  await loadProfiles();
  syncUiControls();
  renderRoute({ nav: false });
}
async function saveProfileData(id, data, opts) {
  opts = opts || {};
  const body = { data: data };
  if (opts.name !== undefined) body.name = opts.name;
  if (opts.is_default === true) body.is_default = true;
  const raw = await api('PUT', '/api/profiles/' + encodeURIComponent(id), { body });
  return normalizeProfileView(raw);
}
async function createProfile(name, opts) {
  opts = opts || {};
  const body = { name: name };
  if (opts.clone_of !== undefined) body.clone_of = opts.clone_of;
  else if (opts.data !== undefined) body.data = opts.data;
  const raw = await api('POST', '/api/profiles', { body });
  return normalizeProfileView(raw);
}
async function cloneProfile(id) {
  const raw = await api('POST', '/api/profiles/' + encodeURIComponent(id) + '/clone', { body: {} });
  return normalizeProfileView(raw);
}
async function deleteProfile(id) {
  return api('DELETE', '/api/profiles/' + encodeURIComponent(id));
}
async function resetProfile(id) {
  const raw = await api('POST', '/api/profiles/' + encodeURIComponent(id) + '/reset', { body: {} });
  return normalizeProfileView(raw);
}
async function exportProfile(id) {
  return api('GET', '/api/profiles/' + encodeURIComponent(id) + '/export');
}
async function importProfile(doc) {
  const raw = await api('POST', '/api/profiles/import', { body: doc });
  return normalizeProfileView(raw);
}
async function uploadProfileAsset(id, kind, file) {
  const form = new FormData();
  form.append('file', file, file.name);
  const raw = await api('POST', '/api/profiles/' + encodeURIComponent(id) + '/' + kind, { form });
  return normalizeProfileView(raw);
}
function profileViewForData(data) {
  // Used for local-only editing (no server profile). Returns a fake-free
  // presentation object, never listed as a server profile.
  return {
    id: null, name: '本机临时主题', is_default: false, is_active: true,
    schema_version: PROFILE_SCHEMA_VERSION, data: normalizeProfileData(data),
    assets: null, created_ns: null, updated_ns: null
  };
}

/* ------------------------------------------------------- toasts / live text */

function announce(text) {
  if (!dom.live) return;
  dom.live.textContent = '';
  setTimeout(function () { dom.live.textContent = text; }, 20);
}
function toast(message, kind) {
  const type = kind === 'error' ? 'is-error' : kind === 'ok' ? 'is-ok' : '';
  const close = h('button', { class: 'toast-close', type: 'button', 'aria-label': '关闭提示' }, svgIcon('x', 'icon icon-sm'));
  const item = h('div', { class: 'toast ' + type, role: kind === 'error' ? 'alert' : 'status' },
    h('span', { class: 'grow', text: String(message) }), close);
  close.addEventListener('click', function () { item.remove(); });
  dom.toasts.appendChild(item);
  while (dom.toasts.children.length > 4) dom.toasts.removeChild(dom.toasts.firstChild);
  setTimeout(function () { if (item.isConnected) item.remove(); }, kind === 'error' ? 9000 : 5500);
}

/* ------------------------------------------------------------- poll manager */

function stopPolling() {
  if (state.pollTimer !== null) {
    clearInterval(state.pollTimer);
    state.pollTimer = null;
  }
  state.pollFn = null;
  state.pollBusy = false;
}
function setPolling(fn) {
  stopPolling();
  state.pollFn = fn;
  state.pollTimer = setInterval(async function () {
    if (state.pollBusy) return;
    state.pollBusy = true;
    try { await fn(); } catch (err) { /* callbacks handle their own errors; never let an interval die loudly */ }
    finally { state.pollBusy = false; }
  }, 2000);
}
function jobIsActive(job) {
  return !!job && ['queued', 'running', 'verifying'].indexOf(job.state) !== -1;
}
function statsHasRunningWork(stats) {
  if (!isObj(stats)) return false;
  const worker = isObj(stats.worker) ? stats.worker : {};
  const jobs = isObj(stats.jobs) ? stats.jobs : {};
  if (worker.running === true) return true;
  if (numOrNull(jobs.running) !== null && jobs.running > 0) return true;
  if (numOrNull(jobs.verifying) !== null && jobs.verifying > 0) return true;
  if (numOrNull(jobs.queued) !== null && jobs.queued > 0 && worker.available === true && worker.running !== false) return true;
  const runs = asArray(stats.recent_runs);
  for (const run of runs) {
    if (isObj(run) && numOrNull(run.started_ns) !== null && run.started_ns > 0 &&
        (numOrNull(run.finished_ns) === null || run.finished_ns <= 0) && !run.exit_state) return true;
  }
  return false;
}
function jobsHaveActive(list) {
  for (const job of asArray(list)) {
    if (isObj(job) && ['queued', 'running', 'verifying'].indexOf(job.state) !== -1) return true;
  }
  return false;
}
function runsHaveActive(list) {
  for (const run of asArray(list)) {
    if (isObj(run) && numOrNull(run.started_ns) !== null && run.started_ns > 0 &&
        (numOrNull(run.finished_ns) === null || run.finished_ns <= 0) && !run.exit_state) return true;
  }
  return false;
}

/* ------------------------------------------------------------------- router */

function parseLocation() {
  let path = location.pathname;
  if (path.length > 1) path = path.replace(/\/+$/, '') || '/';
  const query = new URLSearchParams(location.search);
  if (path === '/' || path === '/index.html') return { name: 'home', path, query, key: path + location.search };
  if (path === '/library') return { name: 'library', path, query, key: path + location.search };
  let lv = path.match(/^\/library\/view\/([^/]+)$/);
  if (lv) {
    let vid = lv[1];
    try { vid = decodeURIComponent(vid); } catch (err) { /* keep raw */ }
    return { name: 'library', path, query, viewId: vid, key: path + location.search };
  }
  let m = path.match(/^\/track\/([^/]+)$/);
  if (m) {
    let id = m[1];
    try { id = decodeURIComponent(id); } catch (err) { /* keep raw */ }
    return { name: 'track', path, query, id, key: path + location.search };
  }
  if (path === '/sources') return { name: 'sources', path, query, key: path + location.search };
  if (path === '/runs') return { name: 'runs', path, query, key: path + location.search };
  if (path === '/preferences') return { name: 'preferences', path, query, key: path + location.search };
  if (path === '/notice') return { name: 'notice', path, query, key: path + location.search };
  if (path === '/login') return { name: 'login', path, query, key: path + location.search };
  return { name: 'notfound', path, query, key: path + location.search };
}

function closeAllMenus() {
  closeThemePopover(false);
}

function navigate(to, opts) {
  opts = opts || {};
  const url = new URL(to, location.origin);
  if (url.origin !== location.origin) { location.href = to; return; }
  if (url.pathname.indexOf('/api/') === 0 || url.pathname.indexOf('/assets/') === 0) return;
  const samePath = url.pathname === location.pathname;
  const next = url.pathname + url.search + url.hash;
  if (opts.replace) history.replaceState({}, '', next);
  else history.pushState({}, '', next);
  state.pendingScroll = !samePath;
  closeAllMenus();
  renderRoute({ nav: true });
}

function updateNavAndTitle(route) {
  const activeNav = NAV_FOR_ROUTE[route.name] || '';
  $$('.nav a[data-nav]').forEach(function (a) {
    const on = a.getAttribute('data-nav') === activeNav;
    a.classList.toggle('active', on);
    if (on) a.setAttribute('aria-current', 'page'); else a.removeAttribute('aria-current');
  });
  document.title = (ROUTE_TITLES[route.name] || 'NOMESS') + ' · NOMESS';
}

function routeLoadingText(name) {
  switch (name) {
    case 'home': return '正在读取统计…';
    case 'library': return '正在读取曲库…';
    case 'track': return '正在读取曲目详情…';
    case 'sources': return '正在读取来源健康…';
    case 'runs': return '正在读取任务与运行…';
    case 'preferences': return '正在读取个性化设置…';
    case 'notice': return '正在读取使用须知…';
    default: return '正在载入…';
  }
}

async function renderRoute(opts) {
  opts = opts || {};
  const prevRoute = state.route;
  const nextParsed = parseLocation();
  if (prevRoute && prevRoute.name === 'preferences' && nextParsed.name !== 'preferences') {
    if (state.themeDraftDirty) {
      state.ui = normalizeTheme(state.themeBaseline || state.ui);
      state.themeDraftDirty = false;
      state.themeDraft = null;
      applyThemeToRoot(state.ui);
      updateProfileChrome();
      toast('已放弃未保存的外观预览；首屏/配置档仍以服务端真源为准。', 'info');
      announce('已放弃未保存的外观预览。');
    }
    state.homeDraft = null;
    state.homeDraftDirty = false;
    state.trackDraft = null;
    state.trackDraftDirty = false;
  }
  const seq = ++state.renderSeq;
  stopPolling();
  stopHomeWallTimer();
  if (state.routeAbort) {
    try { state.routeAbort.abort(); } catch (err) { /* ignore */ }
    state.routeAbort = null;
  }
  const route = parseLocation();
  state.route = route;
  state.routeKey = route.key;
  updateNavAndTitle(route);

  if (!state.session || !state.session.authenticated) {
    showLogin({});
    return;
  }
  if (route.name === 'login') {
    history.replaceState({}, '', '/');
    renderRoute({ nav: false });
    return;
  }
  dom.appView.hidden = false;
  dom.loginView.hidden = true;

  const controller = new AbortController();
  state.routeAbort = controller;
  const ctx = { seq, signal: controller.signal };
  const content = dom.routeView;
  clearNode(content);
  content.appendChild(loadingBlock(routeLoadingText(route.name)));

  try {
    await renderRouteView(route, ctx, content);
  } catch (err) {
    if (err && err.name === 'AbortError') return;
    if (seq !== state.renderSeq) return;
    if (!handleFailure(err)) content.replaceChildren(errorBlock(err, function () { renderRoute({ nav: false }); }));
  }
  if (seq !== state.renderSeq) return;
  if (!state.session || !state.session.authenticated) return;
  if (state.routeAbort === controller) state.routeAbort = null;

  if (opts.nav) {
    if (state.pendingScroll) { window.scrollTo(0, 0); state.pendingScroll = false; }
    const title = content.querySelector('[data-page-title]') || content.querySelector('h1');
    if (title) {
      if (!title.hasAttribute('tabindex')) title.setAttribute('tabindex', '-1');
      try { title.focus({ preventScroll: true }); } catch (err) { /* ignore */ }
    } else {
      try { dom.main.focus({ preventScroll: true }); } catch (err) { /* ignore */ }
    }
  }
}

/* ------------------------------------------------------------- route binding */

function onDocumentClick(ev) {
  const target = ev.target;
  if (!(target instanceof Element)) return;

  const themeBtn = target.closest('[data-set-theme]');
  if (themeBtn) {
    setTheme(themeBtn.getAttribute('data-set-theme'));
    return;
  }
  const densityBtn = target.closest('[data-set-density]');
  if (densityBtn) {
    setDensity(densityBtn.getAttribute('data-set-density'));
    return;
  }

  if (!dom.themePop.hidden && !dom.themePop.contains(target) && !dom.themeToggle.contains(target)) {
    closeThemePopover(false);
  }

  if (ev.defaultPrevented || ev.button !== 0 || ev.metaKey || ev.ctrlKey || ev.shiftKey || ev.altKey) return;
  const anchor = target.closest('a[data-link]');
  if (!anchor) return;
  if (anchor.hasAttribute('download') || anchor.getAttribute('target') === '_blank') return;
  const href = anchor.getAttribute('href');
  if (!href || href.charAt(0) === '#' || href.indexOf('javascript:') === 0) return;
  let url;
  try { url = new URL(href, location.href); } catch (err) { return; }
  if (url.origin !== location.origin) return;
  if (url.pathname.indexOf('/api/') === 0 || url.pathname.indexOf('/assets/') === 0) return;
  ev.preventDefault();
  navigate(url.pathname + url.search + url.hash);
}

function onDocumentKeydown(ev) {
  if (ev.key === 'Escape' && dom.themePop && !dom.themePop.hidden) {
    closeThemePopover(true);
  }
}

function onPopstate() {
  closeAllMenus();
  state.pendingScroll = false;
  renderRoute({ nav: false });
}

function bindShell() {
  dom.loginForm.addEventListener('submit', onLoginSubmit);
  dom.logoutBtn.addEventListener('click', onLogout);
  dom.themeToggle.addEventListener('click', function () {
    if (dom.themePop.hidden) openThemePopover(); else closeThemePopover(false);
  });
  dom.themeClose.addEventListener('click', function () { closeThemePopover(true); });
  dom.noticeAck.addEventListener('change', function () {
    dom.noticeConfirm.disabled = !dom.noticeAck.checked;
    if (dom.noticeAck.checked) { dom.noticeError.hidden = true; dom.noticeError.textContent = ''; }
  });
  dom.noticeConfirm.addEventListener('click', onNoticeAccept);
  dom.noticeDialog.addEventListener('cancel', function (ev) {
    /* Blocking installation-level notice: Escape must not bypass it. */
    ev.preventDefault();
  });
  const appView = dom.appView;
  appView.addEventListener('click', function (ev) {
    if (state.noticeDialogOpen) return;
  });
  document.addEventListener('click', onDocumentClick);
  document.addEventListener('keydown', onDocumentKeydown);
  window.addEventListener('popstate', onPopstate);
  if (window.matchMedia) {
    try {
      window.matchMedia('(prefers-color-scheme: dark)').addEventListener('change', function () {
        if (state.ui && state.ui.mode === 'system') { applyThemeToRoot(state.ui); updateProfileChrome(); }
      });
    } catch (err) { /* older browsers */ }
  }
}

/* ------------------------------------------------------------------ boot */

async function boot() {
  state.serverThemeInjected = detectServerTheme();
  const boot = readBootProfile();
  if (boot) {
    state.bootTheme = normalizeTheme(boot.theme);
    state.bootProfileId = numOrNull(boot.profile_id);
    state.ui = state.bootTheme;
    state.themeSource = 'server-boot';
  } else {
    state.ui = loadLocalTheme();
    state.themeSource = 'local';
  }
  /* On a server-injected shell the injected CSS variables are the first-paint
     source. Apply only the non-CSS attrs/labels here; the full profile is
     fetched after login. A 501/401/offline server falls back to the local
     theme, clearly marked as such in the UI. */
  if (state.serverThemeInjected) {
    applyThemeToRoot(state.ui, { attrsOnly: true });
    updateProfileChrome();
  } else {
    applyThemeToRoot(state.ui);
    updateProfileChrome();
  }
  state.themeBaseline = normalizeTheme(state.ui);
  bindShell();
  try {
    const session = await fetchSession();
    if (!session.authenticated) {
      showLogin({});
      return;
    }
    if (!session.csrf) {
      showLogin({ message: '服务端未返回 CSRF token，无法安全执行写入操作。', kind: 'error' });
      return;
    }
    await enterApp(session);
  } catch (err) {
    if (err instanceof ApiError && err.status === 401) {
      showLogin({});
      return;
    }
    showLogin({
      message: err && err.message ? err.message : String(err),
      kind: 'error',
      retry: true
    });
  }
}

async function enterApp(session) {
  state.session = session;
  if (state.routeAbort) { try { state.routeAbort.abort(); } catch (err) { /* ignore */ } state.routeAbort = null; }
  stopPolling();
  dom.boot.hidden = true;
  dom.loginView.hidden = true;
  dom.appView.hidden = false;
  dom.tokenInput.value = '';
  setLoginMessage('', 'error');
  await loadProfiles();
  if (!state.session || !state.session.authenticated) return;
  applyShell();
  if (!session.notice_ack) {
    openBlockingNotice();
  } else {
    closeNoticeDialog();
  }
  if (parseLocation().name === 'login') history.replaceState({}, '', '/');
  await renderRoute({ nav: false });
}

/* ---------------------------------------------------------------- boot DOM */

function cacheDom() {
  dom.boot = document.getElementById('boot');
  dom.loginView = document.getElementById('loginView');
  dom.loginForm = document.getElementById('loginForm');
  dom.loginSubmit = document.getElementById('loginSubmit');
  dom.tokenInput = document.getElementById('tokenInput');
  dom.loginError = document.getElementById('loginError');
  dom.appView = document.getElementById('appView');
  dom.main = document.getElementById('main');
  dom.routeView = document.getElementById('routeView');
  dom.themeToggle = document.getElementById('themeToggle');
  dom.themePop = document.getElementById('themePop');
  dom.themeClose = document.getElementById('themeClose');
  dom.themeLabel = document.getElementById('themeLabel');
  dom.profileChip = document.getElementById('profileChip');
  dom.profileChipName = document.getElementById('profileChipName');
  dom.profileChipAvatar = document.getElementById('profileChipAvatar');
  dom.profileSource = document.getElementById('profileSource');
  dom.footTheme = document.getElementById('footTheme');
  dom.footSource = document.getElementById('footSource');
  dom.footVersion = document.getElementById('footVersion');
  dom.logoutBtn = document.getElementById('logoutBtn');
  dom.topStatus = document.getElementById('topStatus');
  dom.topStatusDot = document.getElementById('topStatusDot');
  dom.topStatusText = document.getElementById('topStatusText');
  dom.readonlyBanner = document.getElementById('readonlyBanner');
  dom.readonlyText = document.getElementById('readonlyText');
  dom.noticeDialog = document.getElementById('noticeDialog');
  dom.noticeCopy = document.getElementById('noticeCopy');
  dom.noticeAck = document.getElementById('noticeAck');
  dom.noticeConfirm = document.getElementById('noticeConfirm');
  dom.noticeError = document.getElementById('noticeError');
  dom.toasts = document.getElementById('toasts');
  dom.live = document.getElementById('live');
}

/* -------------------------------------------------------------- shared view bits */

function versionText(version) {
  const v = str(version);
  if (!v) return '';
  return v.charAt(0) === 'v' ? v : 'v' + v;
}

function pageHead(opts) {
  opts = opts || {};
  const left = h('div', null);
  if (opts.back) {
    left.appendChild(h('p', { class: 'crumbs', style: { marginBottom: '10px' } },
      h('a', { href: opts.back.href, 'data-link': true, class: 'text-link' }, svgIcon('arrow', 'icon icon-sm'), opts.back.label)));
  }
  if (opts.eyebrow) left.appendChild(h('span', { class: 'eyebrow', text: opts.eyebrow }));
  const title = h('h1', { 'data-page-title': '' });
  appendChildren(title, [opts.title || '']);
  left.appendChild(title);
  if (opts.lead) {
    const lead = h('p', { class: 'page-lead' });
    appendChildren(lead, [opts.lead]);
    left.appendChild(lead);
  }
  let right = null;
  if (opts.actions) {
    right = h('div', { class: 'page-actions' });
    appendChildren(right, [opts.actions]);
  }
  return h('div', { class: 'page-head' }, left, right);
}

function panelHead(eyebrow, title, hint, side) {
  const left = h('div', null,
    eyebrow ? h('span', { class: 'eyebrow', text: eyebrow }) : null,
    h('h2', null, title),
    hint ? h('p', { class: 'panel-hint' }, hint) : null);
  return h('div', { class: 'panel-head' }, left, side ? h('div', { class: 'side' }, side) : null);
}

function internalLink(href, label, attrs, iconName) {
  const a = h('a', Object.assign({ href, 'data-link': true }, attrs || {}));
  if (iconName) a.appendChild(svgIcon(iconName, 'icon icon-sm'));
  if (label !== null && label !== undefined) appendChildren(a, [label]);
  return a;
}
function textLink(href, label) {
  return h('a', { class: 'text-link', href, 'data-link': true }, label, svgIcon('arrow', 'icon icon-sm'));
}
function tableEmptyRow(colspan, text) {
  return h('tr', null, h('td', { class: 'empty-cell', colspan: String(colspan), text }));
}
function kv(meta, label, value, cls) {
  const item = h('div', { class: 'meta-item' });
  item.appendChild(h('span', { class: 'meta-label', text: label }));
  const val = h('div', { class: 'meta-value' + (cls ? ' ' + cls : '') });
  appendChildren(val, [value === null || value === undefined || value === '' ? '—' : value]);
  item.appendChild(val);
  meta.appendChild(item);
}
function statusChipForVerify(state) {
  const info = verifyStateInfo(state);
  return roundChip(info.label, info.tone);
}

/* ------------------------------------------------------------------- home */

function readStats(raw) {
  const d = isObj(raw) ? raw : {};
  return {
    scanned: d.scanned === true,
    tracks: numOrNull(d.track_count),
    albums: numOrNull(d.album_count),
    tag: isObj(d.tag_coverage) ? d.tag_coverage : null,
    cover: isObj(d.cover) ? d.cover : null,
    lyrics: isObj(d.lyrics) ? d.lyrics : null,
    states: isObj(d.states) ? d.states : null,
    verification: isObj(d.verification) ? d.verification : null,
    writes: isObj(d.writes) ? d.writes : null,
    jobs: isObj(d.jobs) ? d.jobs : null,
    worker: isObj(d.worker) ? d.worker : null,
    sources: isObj(d.sources) ? d.sources : null,
    runs: asArray(d.recent_runs),
    daily: asArray(d.stats_daily),
    hasTrends: d.has_trends === true,
    trendSvg: str(d.trend_svg),
    version: str(d.version) || (state.session ? state.session.version : ''),
    generatedNs: numOrNull(d.generated_ns) || 0
  };
}

/* Weighted library health. The five primary dimensions get 80% total; the
   five secondary tag fields share the remaining 20%. Percentages come from
   the server; missing/absent components are excluded rather than invented. */
const HEALTH_WEIGHTS = {
  title: 16, artist: 16, album: 16, cover: 16, lyrics: 16,
  album_artist: 4, year: 4, genre: 4, track_number: 4, disc_number: 4
};
function tagCoverageHealth(tag, cover, lyrics) {
  const tagMap = isObj(tag) ? tag : {};
  const coverPct = isObj(cover) ? numOrNull(cover.tracks_percent) : null;
  const lyricsPct = isObj(lyrics) ? numOrNull(lyrics.percent) : null;
  const values = [];
  for (const key of Object.keys(HEALTH_WEIGHTS)) {
    let pct = null;
    if (key === 'cover') pct = coverPct;
    else if (key === 'lyrics') pct = lyricsPct;
    else {
      const entry = tagMap[key];
      if (isObj(entry) && numOrNull(entry.total) !== null && numOrNull(entry.total) > 0) pct = numOrNull(entry.percent);
    }
    if (pct !== null) values.push({ pct: pct, weight: HEALTH_WEIGHTS[key] });
  }
  if (!values.length) return { avg: null, count: 0 };
  let sum = 0;
  let weightSum = 0;
  for (const v of values) { sum += v.pct * v.weight; weightSum += v.weight; }
  return { avg: sum / weightSum, count: values.length };
}
function homeJobRunning() {
  const j = state.homeJob;
  return !!j && j.workerStarted !== false && jobIsActive(j);
}
function homeShouldPoll(stats) {
  return statsHasRunningWork(stats) || homeJobRunning();
}
function parseEnqueueResponse(resp) {
  const d = isObj(resp) ? resp : {};
  const rawId = numOrNull(d.id) !== null ? d.id : numOrNull(d.job_id);
  return {
    id: rawId,
    state: typeof d.state === 'string' ? d.state : 'queued',
    workerStarted: d.worker_started === false ? false : true,
    lastError: str(d.last_error),
    result: d.result !== undefined ? d.result : null
  };
}
function applyHomeJob(data) {
  const j = state.homeJob;
  if (!j || !isObj(data)) return;
  if (typeof data.state === 'string') j.state = data.state;
  if (typeof data.last_error === 'string') j.lastError = data.last_error;
  if (data.result !== undefined) j.result = data.result;
  j.pollError = '';
}
async function syncHomeJob(signal) {
  const j = state.homeJob;
  if (!j || !j.id || j.workerStarted === false || !jobIsActive(j)) return;
  try {
    const data = await api('GET', '/api/jobs/' + encodeURIComponent(j.id), signal ? { signal } : undefined);
    applyHomeJob(data);
  } catch (err) {
    if (err && err.name === 'AbortError') throw err;
    if (handleFailure(err)) return;
    if (err instanceof ApiError && err.status === 404) {
      j.state = 'failed';
      j.pollError = '任务已不存在（HTTP 404）：' + err.message;
    } else {
      j.pollError = '查询任务状态失败：' + (err && err.message ? err.message : String(err));
    }
  }
}
function homeJobStatusInfo() {
  const j = state.homeJob;
  if (!j) return { text: '', tone: '' };
  const id = j.id ? '#' + j.id : '(无编号)';
  const label = jobStateInfo(j.state).label;
  const workerNote = j.workerStarted === false ? '；worker 未自动启动，需要 `nomess work` 或 cron' : '';
  let text = '';
  let tone = '';
  if (j.state === 'queued') {
    text = '已入队：任务 ' + id + '（queued）' + workerNote + '。入队不等于写入成功。';
    tone = 'info';
  } else if (j.state === 'running') {
    text = '任务进行中：任务 ' + id + '（running）' + workerNote + '。';
    tone = 'info';
  } else if (j.state === 'verifying') {
    text = '任务进行中：任务 ' + id + '（verifying），正在验证。';
    tone = 'info';
  } else if (j.state === 'done') {
    text = '任务结束：任务 ' + id + '（done）。写入结果请看验证计数与曲目历史。';
    tone = 'ok';
  } else if (j.state === 'failed') {
    text = '任务失败：任务 ' + id + '（failed）' + (j.lastError ? '：' + j.lastError : '。服务端未返回错误信息。');
    tone = 'danger';
  } else if (j.state === 'canceled') {
    text = '任务已取消：任务 ' + id + '（canceled）。';
    tone = 'warn';
  } else {
    text = '任务 ' + id + ' 当前状态：' + (j.state || '未知') + '。';
    tone = '';
  }
  if (j.pollError) text += ' ' + j.pollError;
  return { text, tone };
}
function showHomeJobStatus(text, tone) {
  const el = document.getElementById('homeJobStatus');
  if (el) {
    el.hidden = !text;
    el.textContent = text || '';
    const inHero = !!el.closest('.hero');
    el.className = (inHero ? 'hero-status' : 'home-job-status') + (tone === 'danger' ? ' is-danger' : tone === 'ok' ? ' is-ok' : '');
  }
  if (text) announce(text);
}

function buildKpi(opts) {
  const card = h('article', {
    class: 'kpi' + (opts.tone === 'warn' ? ' is-warn' : opts.tone === 'danger' ? ' is-danger' : ''),
    title: opts.title || null
  });
  card.appendChild(h('div', { class: 'kpi-top' },
    h('span', { class: 'kpi-icon' }, svgIcon(opts.icon)),
    h('span', { text: opts.label })));
  card.appendChild(h('div', { class: 'kpi-value' + (opts.missing ? ' is-missing' : ''), text: opts.value }));
  const sub = h('div', { class: 'kpi-sub' });
  appendChildren(sub, [opts.sub || '']);
  card.appendChild(sub);
  return card;
}

function tagCoverageNumber(tag, field) {
  if (!tag || !isObj(tag[field])) return { pct: null, have: null, total: null };
  const e = tag[field];
  return { pct: numOrNull(e.percent), have: numOrNull(e.have), total: numOrNull(e.total) };
}

function buildHomeHero(s) {
  const worker = s.worker;
  const running = homeJobRunning();
  const canWrite = isWritable();
  const needsReview = s.states ? numOrNull(s.states.needs_review) : null;

  const kicker = h('div', { class: 'hero-kicker' });
  kicker.appendChild(h('span', { text: 'Library overview' }));
  if (s.version) {
    kicker.appendChild(h('span', { class: 'sep', 'aria-hidden': 'true' }));
    kicker.appendChild(h('span', { text: versionText(s.version) }));
  }
  if (s.generatedNs) {
    kicker.appendChild(h('span', { class: 'sep', 'aria-hidden': 'true' }));
    kicker.appendChild(h('span', { title: fmtDateTime(s.generatedNs, true), text: '统计生成于 ' + fmtDateTime(s.generatedNs) }));
  }
  kicker.appendChild(h('span', { class: 'sep', 'aria-hidden': 'true' }));
  kicker.appendChild(h('span', { class: 'hero-badge', text: s.scanned ? '已扫描' : '尚未扫描' }));
  if (worker) {
    let label;
    let title = 'worker 状态来自 /api/stats';
    if (worker.available === false) label = 'Worker 不可用';
    else if (worker.running === true) {
      const rj = numOrNull(worker.running_jobs);
      label = 'Worker 运行中' + (rj !== null && rj > 0 ? ' · ' + fmtInt(rj) + ' 个任务' : '');
    } else if (str(worker.last_error)) label = 'Worker 上次失败';
    else label = 'Worker 空闲';
    if (str(worker.last_error)) title = '最近 worker 错误：' + worker.last_error;
    kicker.appendChild(h('span', { class: 'sep', 'aria-hidden': 'true' }));
    kicker.appendChild(h('span', { class: 'hero-badge', title, text: label }));
  }

  const health = tagCoverageHealth(s.tag, s.cover, s.lyrics);
  const healthValue = !s.scanned || health.avg === null ? '—' : fmtPct1(health.avg);
  const tracksValue = s.scanned && s.tracks !== null ? fmtInt(s.tracks) : '—';
  const albumsValue = s.scanned && s.albums !== null ? fmtInt(s.albums) : '—';

  const titleNode = h('h1', { 'data-page-title': '', id: 'heroTitle' });
  if (!s.scanned) {
    titleNode.appendChild(document.createTextNode('尚未扫描'));
  } else if (health.avg === null) {
    titleNode.appendChild(document.createTextNode('曲库体检 '));
    titleNode.appendChild(h('em', { text: '—' }));
  } else {
    titleNode.appendChild(document.createTextNode('曲库体检 '));
    titleNode.appendChild(h('em', { text: fmtPct1(health.avg) }));
  }

  const sub = h('p', { class: 'hero-sub' });
  sub.appendChild(document.createTextNode('综合完整率 '));
  sub.appendChild(h('strong', { text: healthValue }));
  sub.appendChild(document.createTextNode(' · '));
  sub.appendChild(h('strong', { text: tracksValue }));
  sub.appendChild(document.createTextNode(' 首曲目 · '));
  sub.appendChild(h('strong', { text: albumsValue }));
  sub.appendChild(document.createTextNode(' 张专辑'));

  const runBtn = h('button', {
    class: 'btn btn-light', type: 'button', 'data-focus-key': 'home-run',
    disabled: running || !canWrite,
    title: !canWrite ? '服务端报告只读，不能入队写入任务' : (running ? '已有任务进行中' : '只写通过硬门槛的候选；写入前备份、写后验证'),
  }, '运行刮削');
  const scanBtn = h('button', {
    class: 'btn btn-glass', type: 'button', 'data-focus-key': 'home-scan',
    disabled: running,
    title: running ? '已有任务进行中' : '扫描曲库（不写音频文件）',
  }, svgIcon('refresh', 'icon icon-sm'), '扫描曲库');
  const pendingLink = h('a', {
    class: 'btn btn-link', href: '/library?filter=needs_review', 'data-link': true, 'data-focus-key': 'home-review'
  }, '查看待审核');
  if (needsReview !== null) pendingLink.appendChild(h('span', { class: 'btn-count', text: fmtInt(needsReview) }));
  runBtn.addEventListener('click', function () { startHomeJob('scrape', runBtn); });
  scanBtn.addEventListener('click', function () { startHomeJob('scan', scanBtn); });

  const actions = h('div', { class: 'hero-actions' }, runBtn, scanBtn, pendingLink);
  const statusInfo = homeJobStatusInfo();
  const statusEl = h('p', {
    id: 'homeJobStatus',
    class: 'hero-status' + (statusInfo.tone === 'danger' ? ' is-danger' : statusInfo.tone === 'ok' ? ' is-ok' : ''),
    role: 'status', 'aria-live': 'polite',
    hidden: !statusInfo.text
  }, statusInfo.text);

  const policy = state.noticeInfo ? backupPolicyText(state.noticeInfo) : '';
  const note = h('p', { class: 'hero-note' });
  note.appendChild(document.createTextNode('操作只入队、不弹确认框；入队不等于写入成功。写入经 worker 先备份、写后回读验证，验证失败自动恢复。'));
  if (policy) note.appendChild(document.createTextNode(' 当前备份策略：' + policy + '。'));
  note.appendChild(document.createTextNode(' 服务端未返回“预计将处理多少首”的预览字段，本页不编造该数字。'));

  const copy = h('div', { class: 'hero-copy' }, kicker, titleNode, sub, actions, statusEl, note);

  const side = h('aside', { class: 'hero-side', 'aria-label': '写入验证摘要' });
  side.appendChild(h('div', { class: 'hero-side-head' }, h('span', { text: '写入验证' })));
  const ver = s.verification;
  const verified = ver ? numOrNull(ver.verified) : null;
  const rolledBack = ver ? numOrNull(ver.rolled_back) : null;
  const restoreFailed = ver ? numOrNull(ver.restore_failed) : null;
  side.appendChild(h('div', { class: 'hero-number', text: verified === null ? '—' : fmtInt(verified) }));
  side.appendChild(h('div', { class: 'hero-side-sub', text: ver ? '已验证写入（verification.verified）' : '服务端未返回 verification' }));
  const today = s.writes && isObj(s.writes.today) ? s.writes.today : null;
  const mini = h('div', { class: 'hero-mini' },
    h('div', null, h('span', { text: '已回滚' }), h('strong', { class: (rolledBack || 0) > 0 ? 'is-danger' : '', text: rolledBack === null ? '—' : fmtInt(rolledBack) })),
    h('div', null, h('span', { text: '恢复失败' }), h('strong', { class: (restoreFailed || 0) > 0 ? 'is-danger' : '', text: restoreFailed === null ? '—' : fmtInt(restoreFailed) })),
    h('div', null, h('span', { text: '今日写入' }), h('strong', { text: today ? fmtInt(today.written) : '—' })));
  side.appendChild(mini);
  if (today) {
    const failLine = '今日失败 ' + fmtInt(today.failed) + ' · 验证失败 ' + fmtInt(today.verify_failed);
    side.appendChild(h('p', { class: 'hero-side-sub', style: { marginTop: '12px', marginBottom: '0' }, text: failLine }));
  }
  if (s.writes && isObj(s.writes.last_7_days)) {
    const w = s.writes.last_7_days;
    side.appendChild(h('p', {
      class: 'hero-side-sub', style: { marginTop: '5px', marginBottom: '0' },
      text: '近 7 天写入 ' + fmtInt(w.written) + ' · 失败 ' + fmtInt(w.failed) + ' · 验证失败 ' + fmtInt(w.verify_failed)
    }));
  }

  return h('section', { class: 'hero', 'aria-labelledby': 'heroTitle' },
    h('div', { class: 'hero-disc', 'aria-hidden': 'true' }),
    copy,
    side);
}

function buildHomeKpis(s) {
  const cards = [];
  cards.push(buildKpi({
    icon: 'note', label: '曲目', value: s.tracks === null ? '—' : fmtInt(s.tracks), missing: s.tracks === null,
    sub: s.scanned ? '音频文件已入库' : '尚未扫描',
    title: '曲目数来自服务端 stats.track_count，前端不重算。'
  }));
  cards.push(buildKpi({
    icon: 'vinyl', label: '专辑', value: s.albums === null ? '—' : fmtInt(s.albums), missing: s.albums === null,
    sub: '本地归并口径',
    title: '专辑数来自服务端 stats.album_count（本地归并）。'
  }));
  const sr = s.states ? numOrNull(s.states.needs_review) : null;
  cards.push(buildKpi({
    icon: 'review', label: '待审核', value: sr === null ? '—' : fmtInt(sr), missing: sr === null,
    sub: 'needs_review · 需人工确认',
    title: 'needs_review 计数来自服务端 states；no_match 与 error 分开显示。'
  }));
  const coverTotal = s.cover ? numOrNull(s.cover.tracks_total) : null;
  const coverPct = s.cover ? numOrNull(s.cover.tracks_percent) : null;
  const coverHave = s.cover ? numOrNull(s.cover.tracks_have) : null;
  let coverSub = '服务端未返回封面统计';
  if (s.cover) {
    coverSub = '曲目 ' + fmtInt(coverHave) + ' / ' + fmtInt(coverTotal) + ' · 专辑 ' +
      fmtPct(numOrNull(s.cover.albums_percent)) + '（' + fmtInt(numOrNull(s.cover.albums_have)) + ' / ' + fmtInt(numOrNull(s.cover.albums_total)) + '）';
  }
  cards.push(buildKpi({
    icon: 'image', label: '封面覆盖',
    value: coverPct === null || coverTotal === 0 ? '—' : fmtPct(coverPct),
    missing: coverPct === null || coverTotal === 0,
    sub: coverSub,
    title: '封面覆盖率来自服务端 cover.tracks_percent / albums_percent；曲目与专辑口径分别显示。'
  }));
  const lyricsTotal = s.lyrics ? numOrNull(s.lyrics.total) : null;
  const lyricsPct = s.lyrics ? numOrNull(s.lyrics.percent) : null;
  const lyricsHave = s.lyrics ? numOrNull(s.lyrics.have) : null;
  cards.push(buildKpi({
    icon: 'lyrics', label: '歌词覆盖',
    value: lyricsPct === null || lyricsTotal === 0 ? '—' : fmtPct(lyricsPct),
    missing: lyricsPct === null || lyricsTotal === 0,
    sub: s.lyrics ? '曲目 ' + fmtInt(lyricsHave) + ' / ' + fmtInt(lyricsTotal) : '服务端未返回歌词统计',
    title: '歌词覆盖率来自服务端 lyrics.percent；曲目口径。'
  }));
  const today = s.writes && isObj(s.writes.today) ? s.writes.today : null;
  const todayWritten = today ? numOrNull(today.written) : null;
  let todaySub = '服务端未返回写入统计';
  if (today) {
    const failed = numOrNull(today.failed);
    const verifyFailed = numOrNull(today.verify_failed);
    todaySub = h('span', { class: (failed > 0 || verifyFailed > 0) ? 'bad' : '', text: '失败 ' + fmtInt(failed) + ' · 验证失败 ' + fmtInt(verifyFailed) });
  }
  cards.push(buildKpi({
    icon: 'upload', label: '今日写入',
    value: todayWritten === null ? '—' : fmtInt(todayWritten), missing: todayWritten === null,
    sub: todaySub,
    title: '今日写入数来自服务端 writes.today.written；失败/验证失败分开显示。'
  }));
  return h('section', { class: 'kpis', 'aria-label': '曲库概览' }, cards);
}

const TREND_SVG_DROP = new Set(['script', 'foreignobject', 'iframe', 'object', 'embed', 'audio', 'video', 'canvas', 'link', 'meta', 'image']);

function sanitizeServerSvg(markup) {
  let doc;
  try { doc = new DOMParser().parseFromString(markup, 'image/svg+xml'); } catch (err) { return null; }
  if (!doc || !doc.documentElement || doc.documentElement.nodeName.toLowerCase() !== 'svg') return null;
  if (doc.getElementsByTagName('parsererror').length) return null;
  const walk = function (node) {
    const kids = Array.from(node.childNodes);
    for (const child of kids) {
      if (child.nodeType === 1) {
        const name = child.nodeName.toLowerCase();
        if (TREND_SVG_DROP.has(name)) { child.remove(); continue; }
        const attrs = Array.from(child.attributes || []);
        for (const attr of attrs) {
          const an = attr.name.toLowerCase();
          const av = attr.value || '';
          if (an.indexOf('on') === 0) { child.removeAttribute(attr.name); continue; }
          if (an === 'href' || an === 'xlink:href') {
            if (av.charAt(0) !== '#') child.removeAttribute(attr.name);
            continue;
          }
          if (an === 'style') {
            if (/@import|expression\s*\(|javascript:/i.test(av) || /url\s*\(\s*['"]?(?!\s*#)/i.test(av)) child.removeAttribute(attr.name);
            continue;
          }
          if (/javascript:/i.test(av) || /data:text\/html/i.test(av)) { child.removeAttribute(attr.name); continue; }
          if (/url\s*\(\s*['"]?(?!\s*#)/i.test(av)) child.removeAttribute(attr.name);
        }
        if (name === 'style' && /@import|url\s*\(\s*['"]?(?!\s*#)/i.test(child.textContent || '')) { child.remove(); continue; }
        walk(child);
      }
    }
  };
  walk(doc.documentElement);
  const svg = document.importNode(doc.documentElement, true);
  if (!svg.getAttribute('role')) svg.setAttribute('role', 'img');
  if (!svg.getAttribute('aria-label')) svg.setAttribute('aria-label', '近 30 天治理趋势图（服务端生成）');
  svg.setAttribute('focusable', 'false');
  return svg;
}

function buildTrendPanel(s, opts) {
  opts = opts || {};
  const range = [7, 30, 90].indexOf(Number(opts.rangeDays)) !== -1 ? Number(opts.rangeDays) : 30;
  const panel = h('article', { class: 'panel progress-panel' });
  panel.appendChild(panelHead(range + ' days', '治理进度', '最近 ' + range + ' 天每日快照 · 左轴覆盖率 / 右轴每日刮削条数', null));
  if (str(s.trendSvg).trim()) {
    const svg = sanitizeServerSvg(s.trendSvg);
    if (svg) {
      panel.appendChild(h('p', { class: 'scroll-hint', text: '窄屏可左右滑动图表查看完整 30 天。' }));
      panel.appendChild(h('div', {
        class: 'chart-wrap', tabindex: '0', role: 'group',
        'aria-label': '最近 ' + range + ' 天趋势图（宽屏可完整查看；窄屏可左右滚动）'
      }, svg));
      panel.appendChild(h('div', { class: 'chart-foot' },
        h('span', { text: '曲线与柱均来自服务端生成的 trend_svg（最近 ' + range + ' 天 stats_daily 每日快照）；缺失日期不补点，前端不重算。' })));
    } else {
      panel.appendChild(h('div', { class: 'chart-empty' },
        h('p', { class: 'state-title', text: '趋势图无法解析' }),
        h('p', { class: 'state-text', text: '服务端返回的 trend_svg 不是可解析的 SVG；本页不绘制替代曲线。' })));
    }
  } else if (!s.hasTrends) {
    panel.appendChild(h('div', { class: 'chart-empty' },
      h('p', { class: 'state-title', text: '暂无趋势数据' }),
      h('p', { class: 'state-text', text: '服务端 has_trends=false。每日快照只在 run 结束后生成；缺失日期不补点，本页不绘制替代曲线。' })));
  } else {
    panel.appendChild(h('div', { class: 'chart-empty' },
      h('p', { class: 'state-title', text: '服务端未返回趋势图' }),
      h('p', { class: 'state-text', text: '服务端标记 has_trends=true，但 trend_svg 为空；本页不绘制替代曲线。' })));
  }
  return panel;
}

function buildFieldPanel(s) {
  const panel = h('article', { class: 'panel field-panel' });
  panel.appendChild(panelHead('Fields', '标签字段覆盖', '以曲目数为分母 · 逐字段显示；曲库体检按标题/艺人/专辑/封面/歌词 80% + 其他标签 20% 加权', null));
  const fields = h('div', { class: 'fields' });
  let shown = 0;
  if (s.tag) {
    for (const field of FIELD_ORDER) {
      const entry = s.tag[field];
      if (!isObj(entry)) continue;
      shown++;
      const pct = numOrNull(entry.percent);
      const have = numOrNull(entry.have);
      const total = numOrNull(entry.total);
      const usable = pct !== null && total !== null && total > 0;
      const bar = h('div', { class: 'bar', role: 'img', 'aria-label': tagFieldLabel(field) + '覆盖率 ' + (usable ? fmtPct(pct) : '未知') });
      if (usable) {
        const fill = h('i');
        fill.style.width = Math.max(0, Math.min(100, pct)) + '%';
        bar.appendChild(fill);
      }
      const value = h('span', { class: 'field-value' });
      value.appendChild(document.createTextNode(usable ? fmtPct(pct) : '—'));
      value.appendChild(h('span', { class: 'field-count', text: fmtInt(have) + ' / ' + fmtInt(total) }));
      fields.appendChild(h('div', { class: 'field' },
        h('span', { class: 'field-label', text: tagFieldLabel(field) }),
        bar,
        value));
    }
  }
  if (!shown) {
    fields.appendChild(inlineEmpty('服务端未返回 tag_coverage 字段覆盖数据。'));
  }
  panel.appendChild(fields);
  const note = h('p', { class: 'soft-note' },
    svgIcon('shield', 'icon'),
    h('span', { text: '曲库体检按权重计算：标题、艺人、专辑、封面、歌词各 16%（合计 80%）；专辑艺人、年份、流派、曲号、碟号各 4%（合计 20%）。逐字段覆盖率来自服务端 tag_coverage / cover / lyrics，缺失字段不补 0。' }));
  panel.appendChild(note);
  return panel;
}

function sourceHealthChip(item) {
  let tone;
  let label;
  if (typeof item.status === 'string' && item.status) {
    const st = sourceStatus(item.status);
    tone = st.tone;
    label = st.label;
  } else if (item.enabled === true) { tone = 'ok'; label = '已启用'; }
  else if (item.enabled === false) { tone = 'muted'; label = '未启用'; }
  else { tone = 'muted'; label = '状态未知'; }
  return statusInline(label, tone === 'muted' ? 'muted' : tone);
}

function buildSourcesPanel(s) {
  const panel = h('article', { class: 'panel' });
  const src = s.sources;
  let hint = '按已启用状态与规则 SHA 查看来源健康';
  let side = textLink('/sources', '查看来源');
  if (src) hint = '已启用 ' + fmtInt(numOrNull(src.enabled)) + ' / ' + fmtInt(numOrNull(src.total)) + ' · 规则错误 ' + fmtInt(numOrNull(src.rule_error));
  panel.appendChild(panelHead('Sources', '来源健康', hint, side));
  const items = src ? asArray(src.items) : [];
  if (!items.length) {
    panel.appendChild(inlineEmpty(src ? '服务端返回 0 个来源。' : '服务端未返回来源数据。'));
    return panel;
  }
  const table = h('table', { class: 'data home-sources-table' });
  panel.appendChild(h('p', { class: 'scroll-hint', text: '窄屏可左右滑动来源表查看全部列。' }));
  const thead = h('thead', null, h('tr', null,
    h('th', { scope: 'col', text: '来源' }),
    h('th', { scope: 'col', text: '状态' }),
    h('th', { scope: 'col', text: '最近成功' }),
    h('th', { scope: 'col', class: 'num', text: '请求' }),
    h('th', { scope: 'col', class: 'num', text: '错误' }),
    h('th', { scope: 'col', class: 'num', text: 'schema' }),
    h('th', { scope: 'col', text: '规则' })));
  const tbody = h('tbody');
  for (const item of items) {
    if (!isObj(item)) continue;
    const provider = sourceName(item.provider);
    const nameCell = h('td', { class: 'wrap-cell' });
    nameCell.appendChild(h('span', { class: 'source' },
      h('span', { class: 'source-badge', 'aria-hidden': 'true', text: sourceInitial(item.provider) }),
      h('span', { text: provider })));
    if (str(item.last_error)) {
      nameCell.appendChild(h('div', { class: 'source-err-line', title: item.last_error, text: '最近错误：' + item.last_error }));
    }
    const errN = numOrNull(item.errors);
    const schemaN = numOrNull(item.schema_errors);
    tbody.appendChild(h('tr', null,
      nameCell,
      h('td', null, sourceHealthChip(item)),
      h('td', null, timeEl(numOrNull(item.last_ok_ns))),
      h('td', { class: 'num', text: fmtInt(numOrNull(item.requests)) }),
      h('td', { class: 'num' + (errN !== null && errN > 0 ? ' error-text' : '') }, errN !== null && errN > 0 ? fmtInt(errN) : h('span', { text: fmtInt(errN) })),
      h('td', { class: 'num' + (schemaN !== null && schemaN > 0 ? ' error-text' : '') }, schemaN !== null && schemaN > 0 ? fmtInt(schemaN) : h('span', { text: fmtInt(schemaN) })),
      h('td', null, hashChip(item.rule_sha))));
  }
  table.appendChild(thead);
  table.appendChild(tbody);
  panel.appendChild(h('div', { class: 'table-scroll' }, table));
  return panel;
}

function buildActionPanel(s) {
  const panel = h('article', { class: 'panel action-card' });
  panel.appendChild(panelHead('Needs attention', '需要处理', 'needs_review / no_match / error 分开计数', textLink('/runs', '全部任务')));
  if (!s.states) {
    panel.appendChild(inlineEmpty('服务端未返回 states 计数。'));
  } else {
    const list = h('div', { class: 'action-list' });
    const rows = [
      { key: 'needs_review', filter: 'needs_review', icon: 'review', tone: '', label: '待审核', desc: 'needs_review · 需要人工确认' },
      { key: 'no_match', filter: 'no_match', icon: 'warning', tone: 'warn', label: '无匹配', desc: 'no_match · 没有通过匹配的结果' },
      { key: 'error', filter: 'error', icon: 'warning', tone: 'danger', label: '错误', desc: 'error · 状态错误，需要检查' }
    ];
    for (const row of rows) {
      const count = numOrNull(s.states[row.key]);
      const link = h('a', {
        class: 'action-row', href: '/library?filter=' + row.filter, 'data-link': true, 'data-focus-key': 'home-pending-' + row.key
      });
      link.appendChild(h('span', { class: 'action-icon ' + row.tone }, svgIcon(row.icon)));
      const copy = h('span', { class: 'action-copy' });
      copy.appendChild(h('strong', { text: fmtInt(count) + ' 首' + row.label }));
      copy.appendChild(h('small', { text: row.desc }));
      link.appendChild(copy);
      link.appendChild(svgIcon('arrow', 'icon'));
      list.appendChild(link);
    }
    const failedJobs = s.jobs ? numOrNull(s.jobs.failed) : null;
    if (failedJobs !== null) {
      const link = h('a', {
        class: 'action-row', href: '/runs', 'data-link': true, 'data-focus-key': 'home-failed-jobs'
      });
      link.appendChild(h('span', { class: 'action-icon ' + (failedJobs > 0 ? 'danger' : '') }, svgIcon('shield')));
      const copy = h('span', { class: 'action-copy' });
      copy.appendChild(h('strong', { text: fmtInt(failedJobs) + ' 个失败任务' }));
      copy.appendChild(h('small', { text: 'jobs.failed · 失败原因在任务列表里显示' }));
      link.appendChild(copy);
      link.appendChild(svgIcon('arrow', 'icon'));
      list.appendChild(link);
    }
    panel.appendChild(list);
    if (s.worker && str(s.worker.last_error)) {
      panel.appendChild(h('p', { class: 'source-error', text: 'Worker 最近错误：' + s.worker.last_error }));
    }
    const needsReview = numOrNull(s.states.needs_review);
    panel.appendChild(h('div', { class: 'action-foot' },
      h('a', { class: 'btn-primary btn-block', href: '/library?filter=needs_review', 'data-link': true, 'data-focus-key': 'home-open-review' },
        '打开审核队列' + (needsReview !== null ? '（' + fmtInt(needsReview) + '）' : ''))));
  }
  return panel;
}

function runExitChip(exitState) {
  const value = str(exitState);
  if (!value) return h('span', { class: 'muted', text: '—' });
  if (value === 'ok' || value === 'success') return roundChip(value, 'ok', 'check');
  if (value === 'partial') return roundChip(value, 'warn');
  return roundChip(value, 'danger');
}

function buildRecentRunsPanel(s) {
  const panel = h('article', { class: 'panel tasks-panel' });
  panel.appendChild(panelHead('Runs', '最近任务', '只写通过硬门槛的候选；写入前备份、写后读回验证', textLink('/runs', '查看全部任务')));
  const runs = s.runs;
  if (!runs.length) {
    panel.appendChild(inlineEmpty('暂无任务记录。'));
    return panel;
  }
  const table = h('table', { class: 'data home-runs-table' });
  panel.appendChild(h('p', { class: 'scroll-hint', text: '窄屏可左右滑动任务表查看全部列。' }));
  table.appendChild(h('thead', null, h('tr', null,
    h('th', { scope: 'col', text: '开始' }),
    h('th', { scope: 'col', text: '触发' }),
    h('th', { scope: 'col', class: 'num', text: '请求' }),
    h('th', { scope: 'col', class: 'num', text: '写入' }),
    h('th', { scope: 'col', class: 'num', text: '已验证' }),
    h('th', { scope: 'col', class: 'num', text: '验证失败' }),
    h('th', { scope: 'col', class: 'num', text: '已回滚' }),
    h('th', { scope: 'col', class: 'num', text: '恢复失败' }),
    h('th', { scope: 'col', class: 'num', text: '错误' }),
    h('th', { scope: 'col', text: '退出状态' }),
    h('th', { scope: 'col', text: '耗时' }))));
  const tbody = h('tbody');
  for (const run of runs) {
    if (!isObj(run)) continue;
    const trigger = h('td', null, h('span', { class: 'trigger', text: str(run.trigger) || '—' }));
    if (run.dry_run === true) trigger.appendChild(h('span', { class: 'chip is-warn', style: { marginLeft: '6px' }, text: 'dry_run' }));
    const vf = numOrNull(run.verify_failed);
    const rb = numOrNull(run.rolled_back);
    const rf = numOrNull(run.restore_failed);
    const er = numOrNull(run.errors);
    tbody.appendChild(h('tr', null,
      h('td', null, fullTime(numOrNull(run.started_ns))),
      trigger,
      h('td', { class: 'num', text: fmtInt(numOrNull(run.requests)) }),
      h('td', { class: 'num', text: fmtInt(numOrNull(run.written)) }),
      h('td', { class: 'num', text: fmtInt(numOrNull(run.verified)) }),
      h('td', { class: 'num' + (vf !== null && vf > 0 ? ' error-text' : ''), text: fmtInt(vf) }),
      h('td', { class: 'num' + (rb !== null && rb > 0 ? ' error-text' : ''), text: fmtInt(rb) }),
      h('td', { class: 'num' + (rf !== null && rf > 0 ? ' error-text' : ''), text: fmtInt(rf) }),
      h('td', { class: 'num' + (er !== null && er > 0 ? ' error-text' : ''), text: fmtInt(er) }),
      h('td', null, runExitChip(run.exit_state)),
      h('td', { text: fmtElapsed(numOrNull(run.started_ns), numOrNull(run.finished_ns)) })));
  }
  table.appendChild(tbody);
  panel.appendChild(h('div', { class: 'table-scroll' }, table));
  return panel;
}

function buildHome(stats, opts) {
  opts = opts || {};
  const s = readStats(stats);
  const root = h('div', { id: 'homeRoot' });
  root.appendChild(buildHomeHero(s));
  if (!s.scanned || (s.tracks !== null && s.tracks === 0)) {
    const empty = h('div', { class: 'state state-empty section-gap' },
      h('p', { class: 'state-title', text: !s.scanned ? '尚未扫描' : '曲库中没有曲目' }),
      h('p', {
        class: 'state-text',
        text: !s.scanned
          ? '服务端返回 scanned=false：曲库还没有入库曲目。覆盖率与趋势在服务端有数据之前不会显示替代数值；可点击上方“扫描曲库”。'
          : '服务端返回 track_count=0。请检查配置的曲库根目录与扫描任务；覆盖率与趋势没有可展示的数据。'
      }));
    root.appendChild(empty);
  }
  root.appendChild(buildHomeKpis(s));
  root.appendChild(h('div', { class: 'split' }, buildTrendPanel(s), buildFieldPanel(s)));
  root.appendChild(h('div', { class: 'split' }, buildSourcesPanel(s), buildActionPanel(s)));
  root.appendChild(buildRecentRunsPanel(s));
  const extensions = buildDesignHomeExtensions(opts.extensions);
  if (extensions) root.appendChild(extensions);
  return root;
}

function buildDesignHomeExtensions(extras) {
  const items = homeExtensionItems();
  if (!items.length) return null;
  /* buildHomeComponent reads payloads through state.homeComponents; this cache
     is local to the current render and is replaced by the components renderer
     when that mode is used. */
  state.homeComponents = extras && isObj(extras.components) ? extras.components : {};
  const failedIds = extras && Array.isArray(extras.failed) ? extras.failed : [];
  const failed = items.filter(function (c) { return failedIds.indexOf(c.id) !== -1; });
  const section = h('section', { class: 'section-gap home-extensions', 'aria-labelledby': 'homeExtensionsTitle' });
  section.setAttribute('data-home-extensions', 'true');
  section.appendChild(h('div', { class: 'home-extensions-head' },
    h('div', null,
      h('span', { class: 'eyebrow', text: 'More' }),
      h('h2', { id: 'homeExtensionsTitle', text: '更多 / 扩展面板' })),
    h('p', { class: 'pref-note', text: '当前配置档中已显示的 M4 扩展组件；数据来自独立的组件接口，核心设计稿仍使用完整 /api/stats。' })));
  if (failed.length) {
    section.appendChild(h('p', { class: 'soft-note home-extensions-error', role: 'status' },
      svgIcon('warning', 'icon'),
      h('span', { text: '部分扩展数据暂时不可用：' + failed.map(function (c) {
        return componentTitleOf(c, componentMetaFor(c.id)) + '（' + c.id + '）';
      }).join('、') + '；核心设计稿和其余扩展仍正常显示。' })));
  }
  const grid = h('div', { class: 'home-grid' });
  for (const c of items) grid.appendChild(buildHomeComponent(c));
  section.appendChild(grid);
  return section;
}

/* ---------------------------------------------------------- home components */

function homeComponentMode() {
  return !!(state.profile && isObj(state.profile.data) && isObj(state.profile.data.home) && state.profile.data.home.mode === 'components');
}
function componentMetaFor(id) {
  const reg = state.profiles.registry && Array.isArray(state.profiles.registry.components) ? state.profiles.registry.components : [];
  const found = reg.find(function (x) { return isObj(x) && x.id === id; });
  const local = LOCAL_COMPONENT_META[id] || null;
  if (found) {
    return {
      id: id, title: str(found.title) || (local && local.title) || id,
      description: str(found.description), kind: str(found.kind) || (local && local.kind) || '',
      supports: Array.isArray(found.supports) ? found.supports.slice() : (local && local.supports ? local.supports.slice() : []),
      default_visible: found.default_visible === true,
      default_span: numOrNull(found.default_span) || 1
    };
  }
  if (local) return { id: id, title: local.title, description: '', kind: local.kind, supports: local.supports.slice(), default_visible: true, default_span: 1 };
  return null;
}
function componentTitleOf(c, meta) {
  return str(c && c.title) || (meta && str(meta.title)) || (c && c.id) || '组件';
}
function homeVisibleComponents() {
  if (!homeComponentMode()) return [];
  const list = asArray(state.profile.data.home.components).filter(isObj);
  return list.filter(function (c) { return c.visible === true; });
}
function componentQueryParams(c, meta) {
  const out = {};
  const supports = meta && Array.isArray(meta.supports) ? meta.supports : [];
  if (supports.indexOf('time_range') !== -1 && [7, 30, 90].indexOf(Number(c.time_range)) !== -1) out.range_days = Number(c.time_range);
  if (supports.indexOf('top_n') !== -1 && Number(c.top_n) > 0) out.top_n = Number(c.top_n);
  if (supports.indexOf('source') !== -1 && str(c.source)) out.source = str(c.source);
  if (supports.indexOf('view_id') !== -1 && str(c.view_id)) out.view_id = str(c.view_id);
  return out;
}
function homeExtensionItems() {
  if (!state.profile || !isObj(state.profile.data) || !isObj(state.profile.data.home)) return [];
  const byId = {};
  asArray(state.profile.data.home.components).forEach(function (c) {
    if (isObj(c) && typeof c.id === 'string') byId[c.id] = c;
  });
  const defaults = {};
  HOME_COMPONENT_DEFAULT.forEach(function (c) { defaults[c.id] = c; });
  return HOME_EXTENSION_IDS.map(function (id) { return byId[id] || defaults[id]; }).filter(function (c) {
    return c && c.visible === true;
  });
}
function planHomeComponentRequestsFor(items) {
  /* Only visible components are requested. Hidden components are not fetched;
     job progress for tasks started in this page is tracked via /api/jobs/{id}. */
  const groups = [];
  const seen = {};
  for (const c of asArray(items)) {
    if (!isObj(c)) continue;
    const meta = componentMetaFor(c.id);
    if (!meta) continue;
    const params = componentQueryParams(c, meta);
    const key = JSON.stringify([params.range_days || 0, params.top_n || 0, params.source || '', params.view_id || '']);
    let g = seen[key];
    if (!g) { g = { params: params, ids: [] }; seen[key] = g; groups.push(g); }
    if (g.ids.indexOf(c.id) === -1) g.ids.push(c.id);
  }
  return groups;
}
function planHomeComponentRequests() {
  return planHomeComponentRequestsFor(homeVisibleComponents());
}
function componentGroupUrl(g) {
  const params = new URLSearchParams();
  params.set('components', g.ids.join(','));
  Object.keys(g.params).forEach(function (k) { params.set(k, String(g.params[k])); });
  return '/api/stats?' + params.toString();
}
function mergeComponentResponse(merged, res) {
  if (!isObj(res)) return;
  if (str(res.version)) merged.version = str(res.version);
  if (numOrNull(res.generated_ns) !== null) merged.generated_ns = numOrNull(res.generated_ns);
  if (typeof res.scanned === 'boolean') merged.scanned = res.scanned;
  if (isObj(res.components)) {
    for (const [id, payload] of Object.entries(res.components)) merged.components[id] = payload;
  }
}
function emptyComponentMerge() {
  return { version: '', generated_ns: 0, scanned: null, components: {} };
}
async function fetchHomeComponents(signal) {
  const groups = planHomeComponentRequests();
  if (!groups.length) return emptyComponentMerge();
  const results = await Promise.all(groups.map(function (g) {
    return api('GET', componentGroupUrl(g), signal ? { signal: signal } : undefined);
  }));
  const merged = emptyComponentMerge();
  for (const res of results) mergeComponentResponse(merged, res);
  return merged;
}
async function fetchDesignExtensions(signal) {
  const items = homeExtensionItems();
  if (!items.length) return { components: {}, failed: [] };
  const groups = planHomeComponentRequestsFor(items);
  const settled = await Promise.allSettled(groups.map(function (g) {
    return api('GET', componentGroupUrl(g), signal ? { signal: signal } : undefined);
  }));
  const merged = emptyComponentMerge();
  const failed = [];
  let abortErr = null;
  for (let i = 0; i < settled.length; i++) {
    const r = settled[i];
    if (r.status === 'fulfilled') {
      mergeComponentResponse(merged, r.value);
    } else {
      if (r.reason && r.reason.name === 'AbortError') {
        if (!abortErr) abortErr = r.reason;
      }
      for (const id of groups[i].ids) if (failed.indexOf(id) === -1) failed.push(id);
    }
  }
  if (abortErr) throw abortErr;
  return { components: merged.components, failed: failed };
}
async function fetchDesignHomeData(signal) {
  const coreReq = api('GET', '/api/stats', signal ? { signal: signal } : undefined);
  const extReq = fetchDesignExtensions(signal).then(
    function (ext) { return ext; },
    function (err) {
      return {
        components: {}, failed: homeExtensionItems().map(function (c) { return c.id; }),
        error: err, aborted: !!(err && err.name === 'AbortError')
      };
    }
  );
  const stats = await coreReq;
  const extensions = await extReq;
  if (extensions && extensions.aborted) throw extensions.error;
  return { stats: stats, extensions: extensions };
}
function componentWorker(merged) {
  const sys = merged && isObj(merged.components) && isObj(merged.components.system_status) ? merged.components.system_status : null;
  return sys && isObj(sys.worker) ? sys.worker : null;
}
function componentHomeShouldPoll(merged) {
  const worker = componentWorker(merged);
  return !!(worker && worker.running === true) || homeJobRunning();
}

function decorateHomeComponent(panel, c, meta) {
  panel.classList.add('home-component');
  panel.setAttribute('data-component', c.id);
  const span = Math.max(1, Math.min(3, Number(c.span) || 1));
  panel.classList.add('span-' + span);
  const h2 = panel.querySelector('.panel-head h2');
  if (h2) h2.textContent = componentTitleOf(c, meta);
  return panel;
}
function homeComponentPanel(c, meta, eyebrow, hint) {
  const panel = h('article', { class: 'panel home-component', 'data-component': c.id });
  panel.appendChild(panelHead(eyebrow || (meta && meta.kind) || 'Component', componentTitleOf(c, meta), hint || (meta && meta.description) || '', null));
  return panel;
}
function homeEmpty(panel, text) {
  panel.appendChild(inlineEmpty(text));
  return panel;
}
function coverageLine(label, have, total, pct) {
  const wrap = h('div', { class: 'home-metric' });
  wrap.appendChild(h('span', { class: 'home-metric-label', text: label }));
  const usable = pct !== null && total !== null && total > 0;
  const bar = h('div', { class: 'bar', role: 'img', 'aria-label': label + '覆盖率 ' + (usable ? fmtPct(pct) : '未知') });
  if (usable) {
    const fill = h('i'); fill.style.width = Math.max(0, Math.min(100, pct)) + '%'; bar.appendChild(fill);
  }
  wrap.appendChild(bar);
  const val = h('span', { class: 'home-metric-value' });
  val.appendChild(document.createTextNode(usable ? fmtPct(pct) : '—'));
  val.appendChild(h('span', { class: 'home-metric-count', text: fmtInt(have) + ' / ' + fmtInt(total) }));
  wrap.appendChild(val);
  return wrap;
}
function compKpi(c, meta, payload) {
  const panel = h('article', { class: 'panel home-component home-kpi-hero', 'data-component': 'kpi' });
  panel.appendChild(h('div', { class: 'home-kpi-head' },
    h('span', { class: 'eyebrow', text: 'KPI' }),
    state.profile || state.themeSource === 'local' ? h('span', { class: 'home-kpi-profile', text: profileDisplayName() }) : null));
  const title = h('h2', { text: componentTitleOf(c, meta) });
  panel.appendChild(title);
  if (!isObj(payload)) { panel.appendChild(h('p', { class: 'home-kpi-unscanned', text: '服务端未返回 KPI 数据。' })); return decorateHomeComponent(panel, c, meta); }
  const scanned = payload.scanned === true;
  const track = numOrNull(payload.track_count);
  const album = numOrNull(payload.album_count);
  const scannedChip = scanned ? roundChip('已扫描', 'ok', 'check') : roundChip('尚未扫描', 'warn');
  panel.appendChild(h('div', { class: 'home-kpi-main' },
    h('div', { class: 'home-kpi-big' },
      h('span', { class: 'home-kpi-number', text: track === null ? '—' : fmtInt(track) }),
      h('span', { class: 'home-kpi-unit', text: '首曲目' })),
    h('div', { class: 'home-kpi-side' },
      h('div', { class: 'home-kpi-albums', text: album === null ? '专辑数 —' : '本地归并 ' + fmtInt(album) + ' 张专辑' }),
      h('div', { class: 'home-kpi-chips' }, scannedChip))));
  if (!scanned) panel.appendChild(h('p', { class: 'home-kpi-unscanned', text: '服务端 scanned=false：尚未扫描。覆盖率和趋势在服务端有真实数据前不会显示替代值；可在系统动作中入队扫描。' }));
  panel.appendChild(h('p', { class: 'home-kpi-note', text: '曲目/专辑数来自服务端 kpi 组件；页面不重算。' }));
  return decorateHomeComponent(panel, c, meta);
}
function compTagCoverage(c, meta, payload) {
  const panel = buildFieldPanel({ tag: isObj(payload) ? payload : null });
  return decorateHomeComponent(panel, c, meta);
}
function compCoverage(kind, c, meta, payload) {
  const panel = homeComponentPanel(c, meta, 'Coverage', '逐项来自服务端；无数据时不补 0');
  if (!isObj(payload)) return homeEmpty(panel, '服务端未返回' + (kind === 'cover' ? '封面' : '歌词') + '覆盖数据。');
  if (kind === 'cover') {
    panel.appendChild(coverageLine('曲目', numOrNull(payload.tracks_have), numOrNull(payload.tracks_total), numOrNull(payload.tracks_percent)));
    panel.appendChild(coverageLine('专辑', numOrNull(payload.albums_have), numOrNull(payload.albums_total), numOrNull(payload.albums_percent)));
    const comp = h('div', { class: 'home-chip-row' });
    if (numOrNull(payload.embedded_tracks) !== null) comp.appendChild(h('span', { class: 'chip', text: '内嵌曲目 ' + fmtInt(payload.embedded_tracks) }));
    if (numOrNull(payload.external_tracks) !== null) comp.appendChild(h('span', { class: 'chip', text: '外部曲目 ' + fmtInt(payload.external_tracks) }));
    panel.appendChild(comp);
  } else {
    panel.appendChild(coverageLine('曲目', numOrNull(payload.have), numOrNull(payload.total), numOrNull(payload.percent)));
    const comp = h('div', { class: 'home-chip-row' });
    if (numOrNull(payload.embedded) !== null) comp.appendChild(h('span', { class: 'chip', text: '内嵌 ' + fmtInt(payload.embedded) }));
    if (numOrNull(payload.external) !== null) comp.appendChild(h('span', { class: 'chip', text: '外部 ' + fmtInt(payload.external) }));
    if (numOrNull(payload.plain_only) !== null) comp.appendChild(h('span', { class: 'chip is-warn', text: '仅纯文本 ' + fmtInt(payload.plain_only) }));
    panel.appendChild(comp);
  }
  return decorateHomeComponent(panel, c, meta);
}
function compTrend(c, meta, payload) {
  if (!isObj(payload)) return decorateHomeComponent(homeComponentPanel(c, meta, 'Trend', '每日快照 · 左轴覆盖率 / 右轴每日刮削条数'), c, meta);
  const panel = buildTrendPanel({ trendSvg: str(payload.trend_svg), hasTrends: payload.has_trends === true }, { rangeDays: numOrNull(payload.range_days) || 30 });
  return decorateHomeComponent(panel, c, meta);
}
function compSources(c, meta, payload) {
  const panel = buildSourcesPanel({ sources: isObj(payload) ? payload : null });
  return decorateHomeComponent(panel, c, meta);
}
function compRecentRuns(c, meta, payload) {
  const panel = buildRecentRunsPanel({ runs: Array.isArray(payload) ? payload : null });
  return decorateHomeComponent(panel, c, meta);
}
function compVerification(c, meta, payload) {
  const panel = homeComponentPanel(c, meta, 'Verification', 'verified / rolled_back / restore_failed；失败计数显眼显示');
  if (!isObj(payload)) return homeEmpty(panel, '服务端未返回验证事件计数。');
  const grid = h('div', { class: 'home-stat-grid' });
  const rows = [['verified', '已验证', 'ok'], ['rolled_back', '已回滚', 'danger'], ['restore_failed', '恢复失败', 'danger']];
  for (const row of rows) {
    const n = numOrNull(payload[row[0]]);
    grid.appendChild(h('div', { class: 'home-stat' + (n !== null && n > 0 && row[2] === 'danger' ? ' is-danger' : '') },
      h('span', { text: row[1] }),
      h('strong', { text: n === null ? '—' : fmtInt(n) })));
  }
  panel.appendChild(grid);
  return decorateHomeComponent(panel, c, meta);
}
function compWrites(c, meta, payload) {
  const panel = homeComponentPanel(c, meta, 'Writes', '今日 / 近 7 天；写入、失败与验证失败分开');
  if (!isObj(payload)) return homeEmpty(panel, '服务端未返回写入统计。');
  function block(label, obj) {
    const d = isObj(obj) ? obj : null;
    const wrap = h('div', { class: 'home-writes-block' });
    wrap.appendChild(h('h3', { text: label }));
    if (!d) { wrap.appendChild(inlineEmpty('服务端未返回' + label + '统计。')); return wrap; }
    const grid = h('div', { class: 'home-stat-grid three' });
    [['written', '写入'], ['failed', '失败'], ['verify_failed', '验证失败']].forEach(function (x) {
      const n = numOrNull(d[x[0]]);
      grid.appendChild(h('div', { class: 'home-stat' + ((x[0] !== 'written') && n !== null && n > 0 ? ' is-danger' : '') },
        h('span', { text: x[1] }), h('strong', { text: n === null ? '—' : fmtInt(n) })));
    });
    wrap.appendChild(grid);
    return wrap;
  }
  panel.appendChild(block('今日', payload.today));
  panel.appendChild(block('近 7 天', payload.last_7_days));
  return decorateHomeComponent(panel, c, meta);
}
function compReview(c, meta, payload) {
  const panel = homeComponentPanel(c, meta, 'Review', 'needs_review 队列；no_match 与 error 分开计数');
  if (!isObj(payload)) return homeEmpty(panel, '服务端未返回待审核队列数据。');
  const st = isObj(payload.states) ? payload.states : null;
  if (st) {
    const row = h('div', { class: 'home-chip-row' });
    [['needs_review', '待审核', 'warn'], ['no_match', '无匹配', 'warn'], ['error', '错误', 'danger']].forEach(function (x) {
      const n = numOrNull(st[x[0]]);
      if (n !== null) row.appendChild(h('span', { class: 'chip' + (n > 0 && x[2] === 'danger' ? ' is-danger' : n > 0 ? ' is-warn' : ''), text: x[1] + ' ' + fmtInt(n) }));
    });
    panel.appendChild(row);
  }
  const items = Array.isArray(payload.items) ? payload.items : [];
  if (!items.length) { panel.appendChild(inlineEmpty('当前没有待审核曲目。')); return decorateHomeComponent(panel, c, meta); }
  const list = h('div', { class: 'home-review-list' });
  for (const item of items) {
    if (!isObj(item)) continue;
    const id = numOrNull(item.id);
    const row = h('a', { class: 'home-review-row', href: id === null ? '/library?filter=needs_review' : '/track/' + encodeURIComponent(id) + '?from=review', 'data-link': true });
    row.appendChild(h('span', { class: 'home-review-title', text: str(item.title) || fileName(str(item.rel_path)) || '未命名曲目' }));
    row.appendChild(h('span', { class: 'home-review-sub', text: [str(item.artist), str(item.rel_path)].filter(Boolean).join(' · ') || '—' }));
    row.appendChild(svgIcon('arrow', 'icon icon-sm'));
    list.appendChild(row);
  }
  panel.appendChild(list);
  const ids = new Set(items.map(function (x) { return isObj(x) ? String(x.id) : ''; }));
  const more = h('a', { class: 'text-link', href: '/library?filter=needs_review', 'data-link': true, style: { marginTop: '10px' }, 'data-focus-key': 'home-review-more' }, '查看审核队列', svgIcon('arrow', 'icon icon-sm'));
  panel.appendChild(h('div', { class: 'btn-row', style: { marginTop: '10px' } }, more));
  return decorateHomeComponent(panel, c, meta);
}
function mapSystemActionUrl(url) {
  const u = str(url);
  if (u === '/review') return '/library?filter=needs_review';
  if (u.charAt(0) === '/' && u.charAt(1) !== '/') return u;
  return '';
}
function compActions(c, meta, payload) {
  const panel = homeComponentPanel(c, meta, 'Actions', '系统动作只来自服务端注册表；不提供脚本型动作');
  if (!isObj(payload) || !Array.isArray(payload.items)) return homeEmpty(panel, '服务端未返回系统动作列表。');
  if (!payload.items.length) return homeEmpty(panel, '服务端未注册系统动作。');
  const row = h('div', { class: 'btn-row home-action-row' });
  const busy = homeJobRunning();
  for (const item of payload.items) {
    if (!isObj(item) || !str(item.id)) continue;
    const id = str(item.id);
    const label = str(item.label) || id;
    if (id === 'scan' || id === 'scrape') {
      const btn = h('button', { class: id === 'scrape' ? 'btn-primary btn-sm' : 'btn-ghost btn-sm', type: 'button', disabled: busy || (id === 'scrape' && !isWritable()) }, label);
      btn.addEventListener('click', function () { startHomeJob(id, btn); });
      row.appendChild(btn);
    } else {
      const href = mapSystemActionUrl(item.url);
      if (href) row.appendChild(h('a', { class: 'btn-ghost btn-sm', href: href, 'data-link': true }, label));
      else row.appendChild(h('span', { class: 'muted', text: label + '（服务端未提供可用路径）' }));
    }
  }
  panel.appendChild(row);
  if (str(navigator && navigator.userAgent) && false) { /* no-op: actions are always system-owned */ }
  const policy = state.noticeInfo ? backupPolicyText(state.noticeInfo) : '';
  if (policy) panel.appendChild(h('p', { class: 'home-action-note', text: '写入流程固定：先备份、写后回读验证、验证失败自动恢复；当前备份策略：' + policy + '。' }));
  else panel.appendChild(h('p', { class: 'home-action-note', text: '写入流程固定：先备份、写后回读验证、验证失败自动恢复。入队不等于写入成功。' }));
  return decorateHomeComponent(panel, c, meta);
}
function compMissingCoverDirs(c, meta, payload) {
  const panel = homeComponentPanel(c, meta, 'Missing covers', '目录来自服务端 missing_cover_dirs 组件');
  const items = Array.isArray(payload) ? payload : [];
  if (!items.length) return homeEmpty(panel, '服务端返回 0 个缺封面目录。');
  const list = h('div', { class: 'home-dir-list' });
  for (const item of items) {
    if (!isObj(item)) continue;
    const root = numOrNull(item.root_id);
    const dir = str(item.dir);
    const count = numOrNull(item.count);
    const href = libraryHref({ root: root === null ? '' : String(root), dir: dir, filter: 'missing_cover' });
    const row = h('a', { class: 'home-dir-row', href: href, 'data-link': true });
    row.appendChild(h('span', { class: 'home-dir-name', text: '根 #' + (root === null ? '—' : root) + ' · ' + (dir || '（根目录）') }));
    row.appendChild(h('span', { class: 'chip is-warn', text: fmtInt(count) + ' 首缺封面' }));
    row.appendChild(svgIcon('arrow', 'icon icon-sm'));
    list.appendChild(row);
  }
  panel.appendChild(list);
  return decorateHomeComponent(panel, c, meta);
}
function compDiskCache(c, meta, payload) {
  const panel = homeComponentPanel(c, meta, 'Disk', '字节数来自服务端；不换算百分比');
  if (!isObj(payload)) return homeEmpty(panel, '服务端未返回磁盘/缓存统计。');
  const metaGrid = h('div', { class: 'meta-grid' });
  kv(metaGrid, '缓存体积', numOrNull(payload.cache_bytes) === null ? '—' : fmtBytes(payload.cache_bytes));
  kv(metaGrid, '数据库体积', numOrNull(payload.database_bytes) === null ? '—' : fmtBytes(payload.database_bytes));
  kv(metaGrid, '磁盘可用', numOrNull(payload.disk_free_bytes) === null ? '—' : fmtBytes(payload.disk_free_bytes));
  kv(metaGrid, '磁盘总量', numOrNull(payload.disk_total_bytes) === null ? '—' : fmtBytes(payload.disk_total_bytes));
  panel.appendChild(metaGrid);
  return decorateHomeComponent(panel, c, meta);
}
function compSavedViewCounts(c, meta, payload) {
  const panel = homeComponentPanel(c, meta, 'Views', '来自 active profile 的保存视图；只读计数');
  if (!isObj(payload)) return homeEmpty(panel, '服务端未返回保存视图计数。');
  const total = numOrNull(payload.total);
  const pinned = numOrNull(payload.pinned);
  const row = h('div', { class: 'home-chip-row' },
    h('span', { class: 'chip', text: '全部 ' + (total === null ? '—' : fmtInt(total)) }),
    h('span', { class: 'chip', text: '钉选 ' + (pinned === null ? '—' : fmtInt(pinned)) }));
  panel.appendChild(row);
  const items = Array.isArray(payload.items) ? payload.items : [];
  if (!items.length) { panel.appendChild(inlineEmpty('当前没有匹配的保存视图。')); return decorateHomeComponent(panel, c, meta); }
  const list = h('div', { class: 'home-link-list' });
  for (const item of items) {
    if (!isObj(item)) continue;
    const id = str(item.id);
    list.appendChild(h('a', { class: 'home-link-row', href: '/library/view/' + encodeURIComponent(id), 'data-link': true },
      h('span', { text: str(item.name) || id }),
      item.pinned === true ? h('span', { class: 'chip', text: '钉选' }) : null,
      svgIcon('arrow', 'icon icon-sm')));
  }
  panel.appendChild(list);
  return decorateHomeComponent(panel, c, meta);
}
function compQuickActions(c, meta, payload) {
  const panel = homeComponentPanel(c, meta, 'Quick actions', '只显示当前 profile 中 pinned=true 的保存视图');
  if (!isObj(payload) || !Array.isArray(payload.items)) return homeEmpty(panel, '服务端未返回钉选视图。');
  if (!payload.items.length) return homeEmpty(panel, '当前 profile 没有钉选的保存视图。');
  const row = h('div', { class: 'btn-row' });
  for (const item of payload.items) {
    if (!isObj(item)) continue;
    const id = str(item.id);
    const href = id ? '/library/view/' + encodeURIComponent(id) : mapSystemActionUrl(item.url);
    if (href) row.appendChild(h('a', { class: 'btn-ghost btn-sm', href: href, 'data-link': true }, str(item.name) || id));
  }
  if (!row.childNodes.length) return homeEmpty(panel, '当前没有可用的钉选视图入口。');
  panel.appendChild(row);
  return decorateHomeComponent(panel, c, meta);
}
function compSystemStatus(c, meta, payload) {
  const panel = homeComponentPanel(c, meta, 'System', '版本、worker、扫描与来源数量来自 system_status 组件');
  if (!isObj(payload)) return homeEmpty(panel, '服务端未返回系统状态。');
  const worker = isObj(payload.worker) ? payload.worker : null;
  let workerLabel = '—';
  let workerTone = 'muted';
  if (worker) {
    if (worker.available === false) { workerLabel = '不可用'; workerTone = 'warn'; }
    else if (worker.running === true) { workerLabel = '运行中' + (numOrNull(worker.running_jobs) ? ' · ' + fmtInt(worker.running_jobs) + ' 个任务' : ''); workerTone = 'ok'; }
    else if (str(worker.last_error)) { workerLabel = '上次失败'; workerTone = 'danger'; }
    else { workerLabel = '空闲'; workerTone = 'muted'; }
  }
  const grid = h('div', { class: 'meta-grid' });
  kv(grid, '版本', versionText(payload.version) || '—');
  kv(grid, 'Worker', statusInline(workerLabel, workerTone === 'muted' ? 'muted' : workerTone));
  kv(grid, '扫描状态', payload.scanned === true ? roundChip('已扫描', 'ok') : roundChip('尚未扫描', 'warn'));
  kv(grid, '曲目 / 专辑', (numOrNull(payload.track_count) === null ? '—' : fmtInt(payload.track_count)) + ' / ' + (numOrNull(payload.album_count) === null ? '—' : fmtInt(payload.album_count)));
  kv(grid, '启用来源', (numOrNull(payload.sources_enabled) === null ? '—' : fmtInt(payload.sources_enabled)) + ' / ' + (numOrNull(payload.sources_total) === null ? '—' : fmtInt(payload.sources_total)));
  kv(grid, '最近任务', numOrNull(payload.last_run_ns) === null ? '—' : timeEl(payload.last_run_ns));
  panel.appendChild(grid);
  if (worker && str(worker.last_error)) panel.appendChild(h('p', { class: 'source-error', text: 'Worker 最近错误：' + worker.last_error }));
  return decorateHomeComponent(panel, c, meta);
}
function buildHomeComponent(c) {
  const meta = componentMetaFor(c.id);
  const payload = state.homeComponents && isObj(state.homeComponents) ? state.homeComponents[c.id] : undefined;
  if (!meta) return decorateHomeComponent(homeEmpty(homeComponentPanel(c, { title: c.id, kind: 'component', supports: [] }, 'Component', '服务端注册表未返回此组件的元数据'), '服务端注册了组件但前端没有对应渲染器。'), c, { title: c.id });
  switch (c.id) {
    case 'kpi': return compKpi(c, meta, payload);
    case 'tag_coverage': return compTagCoverage(c, meta, payload);
    case 'cover': return compCoverage('cover', c, meta, payload);
    case 'lyrics': return compCoverage('lyrics', c, meta, payload);
    case 'trend': return compTrend(c, meta, payload);
    case 'sources': return compSources(c, meta, payload);
    case 'verification': return compVerification(c, meta, payload);
    case 'writes': return compWrites(c, meta, payload);
    case 'recent_runs': return compRecentRuns(c, meta, payload);
    case 'review': return compReview(c, meta, payload);
    case 'actions': return compActions(c, meta, payload);
    case 'missing_cover_dirs': return compMissingCoverDirs(c, meta, payload);
    case 'disk_cache': return compDiskCache(c, meta, payload);
    case 'saved_view_counts': return compSavedViewCounts(c, meta, payload);
    case 'quick_actions': return compQuickActions(c, meta, payload);
    case 'system_status': return compSystemStatus(c, meta, payload);
    default: return decorateHomeComponent(homeEmpty(homeComponentPanel(c, meta, 'Component'), '前端未实现该组件。'), c, meta);
  }
}
function buildComponentHome(merged) {
  state.homeComponents = merged && isObj(merged.components) ? merged.components : {};
  const root = h('div', { id: 'homeRoot' });
  const profile = state.profile;
  const editBtn = internalLink('/preferences?tab=home', '编辑首页布局', { class: 'btn-ghost btn-sm', 'data-focus-key': 'home-edit-layout', title: '在个性化中编辑组件显示、顺序、跨列与参数' }, 'wrench');
  const lead = h('span');
  lead.appendChild(document.createTextNode('按当前配置档编排：'));
  lead.appendChild(h('strong', { text: profile ? profileDisplayName() : '（无配置档）' }));
  lead.appendChild(document.createTextNode(' · 组件来自服务端注册表，只影响呈现，不改变数据口径、权限、源规则或写入策略。'));
  root.appendChild(pageHead({ eyebrow: 'Home', title: '首页', lead: lead, actions: editBtn }));
  const statusInfo = homeJobStatusInfo();
  const statusEl = h('p', {
    id: 'homeJobStatus', class: 'home-job-status' + (statusInfo.tone === 'danger' ? ' is-danger' : statusInfo.tone === 'ok' ? ' is-ok' : ''),
    role: 'status', 'aria-live': 'polite', hidden: !statusInfo.text
  }, statusInfo.text);
  root.appendChild(statusEl);
  const visible = homeVisibleComponents();
  if (!visible.length) {
    const empty = emptyBlock('首页组件已全部隐藏', '当前配置档的首页组件都设为隐藏，因此没有组件数据请求。可以在“个性化 → 首页布局”中重新开启。',
      h('a', { class: 'btn-ghost btn-sm', href: '/preferences?tab=home', 'data-link': true, 'data-focus-key': 'home-empty-edit' }, '编辑首页布局'));
    empty.classList.add('section-gap');
    root.appendChild(empty);
    return root;
  }
  const grid = h('div', { class: 'home-grid section-gap' });
  for (const c of visible) grid.appendChild(buildHomeComponent(c));
  root.appendChild(grid);
  if (merged && merged.scanned === false) {
    root.appendChild(h('p', { class: 'soft-note home-scanned-note' },
      svgIcon('warning', 'icon'),
      h('span', { text: '服务端 scanned=false：曲库尚未扫描。组件仍只显示服务端真实返回的数据；未返回的字段显示空态或破折号，不填 0、不画假图。' })));
  }
  return root;
}


function stopHomeWallTimer() {
  if (state.homeWallTimer !== null) {
    clearInterval(state.homeWallTimer);
    state.homeWallTimer = null;
  }
  state.homeWallBusy = false;
}
function scheduleHomeWallRefresh() {
  stopHomeWallTimer();
  if (!state.route || state.route.name !== 'home') return;
  const seconds = state.profile && state.profile.data && state.profile.data.home ? Number(state.profile.data.home.refresh_seconds) : 0;
  if (seconds !== 30 && seconds !== 60) return;
  state.homeWallTimer = setInterval(function () {
    if (document.hidden) return;
    if (state.pollTimer !== null) return; // active-job polling already refreshes sooner
    if (state.homeWallBusy) return;
    state.homeWallBusy = true;
    Promise.resolve().then(function () { return pollHomeOnce(); }).catch(function () { /* pollHomeOnce reports its own errors */ }).finally(function () { state.homeWallBusy = false; });
  }, seconds * 1000);
}
async function refreshHomeComponents(opts) {
  opts = opts || {};
  let merged;
  try {
    merged = await fetchHomeComponents(opts.signal);
  } catch (err) {
    if (err && err.name === 'AbortError') throw err;
    throw err;
  }
  if (opts.seq && opts.seq !== state.renderSeq) return false;
  await syncHomeJob(opts.signal);
  if (state.routeKey !== (opts.key || state.routeKey)) return false;
  if (!state.session || !state.session.authenticated) return false;
  if (!state.route || state.route.name !== 'home') return false;
  replaceContentPreservingFocus(dom.routeView, buildComponentHome(merged));
  if (componentHomeShouldPoll(merged)) {
    if (state.pollTimer === null) setPolling(pollHomeOnce);
  } else {
    stopPolling();
  }
  return true;
}
async function pollHomeComponentsOnce() {
  const key = state.routeKey;
  let merged;
  try {
    merged = await fetchHomeComponents();
  } catch (err) {
    if (err && err.name === 'AbortError') return;
    if (handleFailure(err)) return;
    if (state.routeKey !== key) return;
    toast('实时刷新失败：' + (err && err.message ? err.message : String(err)), 'error');
    stopPolling();
    return;
  }
  if (state.routeKey !== key || !state.session || !state.session.authenticated) return;
  await syncHomeJob();
  if (state.routeKey !== key || !state.session || !state.session.authenticated) return;
  if (!state.route || state.route.name !== 'home') return;
  replaceContentPreservingFocus(dom.routeView, buildComponentHome(merged));
  if (!componentHomeShouldPoll(merged)) stopPolling();
}
async function renderComponentHome(route, ctx, content) {
  const componentsReq = fetchHomeComponents(ctx.signal);
  const noticeReq = state.noticeInfo ? Promise.resolve(state.noticeInfo)
    : api('GET', '/api/notice', { signal: ctx.signal }).then(normalizeNotice);
  const results = await Promise.allSettled([componentsReq, noticeReq]);
  if (ctx.seq !== state.renderSeq) return;
  const compRes = results[0];
  const noticeRes = results[1];
  if (compRes.status === 'rejected') {
    const err = compRes.reason;
    if (err && err.name === 'AbortError') return;
    if (handleFailure(err)) return;
    content.replaceChildren(errorBlock(err, function () { renderRoute({ nav: false }); }));
    return;
  }
  if (noticeRes.status === 'fulfilled') {
    state.noticeInfo = noticeRes.value;
  } else {
    const err = noticeRes.reason;
    if (err instanceof ApiError && err.status === 401) { onUnauthorized(err.message); return; }
    if (err && err.name === 'AbortError') return;
  }
  await syncHomeJob(ctx.signal);
  if (ctx.seq !== state.renderSeq) return;
  replaceContentPreservingFocus(content, buildComponentHome(compRes.value));
  if (componentHomeShouldPoll(compRes.value)) setPolling(pollHomeOnce); else stopPolling();
  scheduleHomeWallRefresh();
}

async function refreshHomeFromServer(opts) {
  opts = opts || {};
  if (homeComponentMode()) return refreshHomeComponents(opts);
  let data;
  try {
    data = await fetchDesignHomeData(opts.signal);
  } catch (err) {
    if (err && err.name === 'AbortError') throw err;
    throw err;
  }
  if (opts.seq && opts.seq !== state.renderSeq) return false;
  await syncHomeJob(opts.signal);
  if (state.routeKey !== (opts.key || state.routeKey)) return false;
  if (!state.session || !state.session.authenticated) return false;
  if (!state.route || state.route.name !== 'home') return false;
  replaceContentPreservingFocus(dom.routeView, buildHome(data.stats, { extensions: data.extensions }));
  if (homeShouldPoll(data.stats)) {
    if (state.pollTimer === null) setPolling(pollHomeOnce);
  } else {
    stopPolling();
  }
  return true;
}

async function pollHomeOnce() {
  if (homeComponentMode()) { await pollHomeComponentsOnce(); return; }
  const key = state.routeKey;
  let data;
  try {
    data = await fetchDesignHomeData();
  } catch (err) {
    if (err && err.name === 'AbortError') return;
    if (handleFailure(err)) return;
    if (state.routeKey !== key) return;
    toast('实时刷新失败：' + (err && err.message ? err.message : String(err)), 'error');
    stopPolling();
    return;
  }
  if (state.routeKey !== key || !state.session || !state.session.authenticated) return;
  await syncHomeJob();
  if (state.routeKey !== key || !state.session || !state.session.authenticated) return;
  if (!state.route || state.route.name !== 'home') return;
  replaceContentPreservingFocus(dom.routeView, buildHome(data.stats, { extensions: data.extensions }));
  if (!homeShouldPoll(data.stats)) stopPolling();
}

async function startHomeJob(kind, btn) {
  if (homeJobRunning()) {
    showHomeJobStatus('已有任务进行中；请等待当前任务结束。', 'info');
    return;
  }
  if (kind === 'scrape' && !isWritable()) {
    showHomeJobStatus('只读模式：不能入队写入任务。', 'danger');
    return;
  }
  const wasDisabled = btn ? btn.disabled : false;
  if (btn) { btn.disabled = true; btn.setAttribute('aria-busy', 'true'); }
  showHomeJobStatus('正在入队…', 'info');
  let entry = null;
  try {
    const resp = await api('POST', '/api/jobs', { body: { kind } });
    entry = parseEnqueueResponse(resp);
    if (entry.id === null) {
      throw new ApiError('服务端已接受请求，但响应中没有任务编号，无法跟踪状态。', { status: 0, code: 'missing_job_id' });
    }
  } catch (err) {
    if (err && err.name === 'AbortError') return;
    if (handleFailure(err)) return;
    showHomeJobStatus((kind === 'scan' ? '入队扫描失败：' : '入队刮削失败：') + (err && err.message ? err.message : String(err)), 'danger');
    if (btn && btn.isConnected) { btn.disabled = wasDisabled; btn.removeAttribute('aria-busy'); }
    return;
  }
  state.homeJob = {
    id: entry.id, kind, state: entry.state, workerStarted: entry.workerStarted,
    lastError: entry.lastError, result: entry.result, createdAt: Date.now(), pollError: ''
  };
  try {
    await refreshHomeFromServer();
  } catch (err) {
    if (err && err.name === 'AbortError') return;
    if (handleFailure(err)) return;
    showHomeJobStatus('任务已入队（job #' + entry.id + '，state=' + entry.state + '），但刷新统计失败：' +
      (err && err.message ? err.message : String(err)), 'danger');
    if (homeJobRunning() && state.pollTimer === null) setPolling(pollHomeOnce);
  } finally {
    if (btn && btn.isConnected) { btn.disabled = wasDisabled; btn.removeAttribute('aria-busy'); }
  }
}

async function renderHome(route, ctx, content) {
  if (homeComponentMode()) { await renderComponentHome(route, ctx, content); return; }
  const statsReq = fetchDesignHomeData(ctx.signal);
  const noticeReq = state.noticeInfo ? Promise.resolve(state.noticeInfo)
    : api('GET', '/api/notice', { signal: ctx.signal }).then(normalizeNotice);
  const results = await Promise.allSettled([statsReq, noticeReq]);
  if (ctx.seq !== state.renderSeq) return;
  const statsRes = results[0];
  const noticeRes = results[1];
  if (statsRes.status === 'rejected') {
    const err = statsRes.reason;
    if (err && err.name === 'AbortError') return;
    if (handleFailure(err)) return;
    content.replaceChildren(errorBlock(err, function () { renderRoute({ nav: false }); }));
    return;
  }
  if (noticeRes.status === 'fulfilled') {
    state.noticeInfo = noticeRes.value;
  } else {
    const err = noticeRes.reason;
    if (err instanceof ApiError && err.status === 401) { onUnauthorized(err.message); return; }
    if (err && err.name === 'AbortError') return;
    /* The notice policy is optional on the home page; keep rendering the real stats. */
  }
  await syncHomeJob(ctx.signal);
  if (ctx.seq !== state.renderSeq) return;
  replaceContentPreservingFocus(content, buildHome(statsRes.value.stats, { extensions: statsRes.value.extensions }));
  if (homeShouldPoll(statsRes.value.stats)) setPolling(pollHomeOnce); else stopPolling();
  scheduleHomeWallRefresh();
}

/* ---------------------------------------------------------------- library */

function mediaStateChip(v) {
  const s = str(v);
  if (!s) return h('span', { class: 'muted', text: '—' });
  const map = { external: '外部', embedded: '内嵌', missing: '缺失', both: '外部+内嵌', sidecar: '外部', plain_only: '仅纯文本' };
  const label = map[s] || s;
  if (s === 'missing') return h('span', { class: 'chip is-warn', title: s, text: label });
  return h('span', { class: 'chip', title: s, text: label });
}
function trackStateChip(state, reason) {
  const s = str(state);
  let tone = 'muted';
  if (s === 'error') tone = 'danger';
  else if (s === 'needs_review' || s === 'queued') tone = 'warn';
  else if (s === 'matched_auto') tone = 'ok';
  const chip = roundChip(stateLabel(s), tone);
  if (reason) chip.title = reason;
  return chip;
}
/* ------------------------------------------------------------------ library */

const LIB_COLUMN_LABELS = {
  title: '标题', artist: '艺人', album: '专辑', year: '年份', format: '格式',
  duration: '时长', size: '大小', mtime: '修改时间', cover: '封面', lyrics: '歌词',
  state: '状态', rel_path: '文件'
};
const LIB_SORT_LABELS = {
  rel_path: '路径', title: '标题', artist: '艺人', album: '专辑', year: '年份',
  mtime: '修改时间', size: '大小', duration_ms: '时长', format: '格式', state: '状态'
};
function libraryAllowedColumns() {
  const reg = state.profiles.registry;
  const cols = reg && Array.isArray(reg.view_columns) && reg.view_columns.length ? reg.view_columns : PROFILE_VIEW_COLUMNS;
  return cols.filter(function (c) { return typeof c === 'string' && LIB_COLUMN_LABELS[c]; });
}
function libraryAllowedSorts() {
  const reg = state.profiles.registry;
  const sorts = reg && Array.isArray(reg.view_sort) && reg.view_sort.length ? reg.view_sort : PROFILE_VIEW_SORTS;
  return sorts.filter(function (s) { return typeof s === 'string' && LIB_SORT_LABELS[s]; });
}
function libraryAllowedFilters() {
  const reg = state.profiles.registry;
  const fs = reg && Array.isArray(reg.view_filters) && reg.view_filters.length ? reg.view_filters : PROFILE_FILTERS;
  return fs.filter(function (f) { return typeof f === 'string'; });
}
function libraryDefaultSpec() {
  return {
    root: 0, dir: '', filter: 'all', q: '', sort: 'rel_path', order: 'asc', page_size: 100,
    columns: DEFAULT_VIEW_COLUMNS.slice(), layout: 'list', cover_size: 'sm',
    density: 'comfortable', page: 1
  };
}
function librarySpecFromView(view) {
  const v = normalizeView(view);
  return {
    root: v.root, dir: v.dir, filter: v.filter, q: v.q, sort: v.sort, order: v.order,
    page_size: v.page_size, columns: v.columns.slice(), layout: v.layout,
    cover_size: v.cover_size, density: v.density, page: 1
  };
}
function librarySpecFromQuery(q) {
  const s = libraryDefaultSpec();
  if (q.has('root')) {
    const n = parseInt(q.get('root') || '', 10);
    if (Number.isFinite(n) && n > 0) s.root = n;
  }
  if (q.has('dir')) s.dir = q.get('dir') || '';
  if (q.has('filter')) s.filter = q.get('filter') || 'all';
  if (q.has('q')) s.q = q.get('q') || '';
  if (q.has('sort')) s.sort = q.get('sort') || 'rel_path';
  if (q.has('order')) s.order = q.get('order') === 'desc' ? 'desc' : 'asc';
  if (q.has('page_size')) {
    const n = parseInt(q.get('page_size') || '', 10);
    if (Number.isFinite(n) && n > 0) s.page_size = n;
  }
  if (q.has('layout')) s.layout = q.get('layout') === 'grid' ? 'grid' : 'list';
  if (q.has('cover_size')) {
    const v = q.get('cover_size');
    s.cover_size = (v === 'sm' || v === 'md' || v === 'lg') ? v : 'sm';
  }
  if (q.has('density')) s.density = q.get('density') === 'compact' ? 'compact' : 'comfortable';
  if (q.has('columns')) {
    s.columns = (q.get('columns') || '').split(',').map(function (x) { return x.trim(); }).filter(function (x) { return x && LIB_COLUMN_LABELS[x]; });
  }
  if (q.has('page')) {
    const p = parseInt(q.get('page') || '', 10);
    if (Number.isFinite(p) && p > 0) s.page = p;
  }
  return s;
}
function librarySpecHref(spec, page) {
  const s = spec || libraryDefaultSpec();
  const q = new URLSearchParams();
  q.set('view', 'none');
  if (Number(s.root) > 0) q.set('root', String(s.root));
  if (s.dir) q.set('dir', s.dir);
  if (s.filter && s.filter !== 'all') q.set('filter', s.filter);
  if (s.q) q.set('q', s.q);
  if (s.sort && s.sort !== 'rel_path') q.set('sort', s.sort);
  if (s.order && s.order !== 'asc') q.set('order', s.order);
  if (Number(s.page_size) && Number(s.page_size) !== 100) q.set('page_size', String(s.page_size));
  if (s.layout && s.layout !== 'list') q.set('layout', s.layout);
  if (s.cover_size && s.cover_size !== 'sm') q.set('cover_size', s.cover_size);
  if (s.density && s.density !== 'comfortable') q.set('density', s.density);
  if (Array.isArray(s.columns)) {
    const def = JSON.stringify(DEFAULT_VIEW_COLUMNS);
    const cur = JSON.stringify(s.columns);
    if (!s.columns.length) q.set('columns', '');
    else if (cur !== def) q.set('columns', s.columns.join(','));
  }
  const p = page !== undefined ? page : (s.page || 1);
  if (p && Number(p) > 1) q.set('page', String(p));
  return '/library?' + q.toString();
}
function libraryViewHref(id, page) {
  const base = '/library/view/' + encodeURIComponent(String(id));
  return page && Number(page) > 1 ? base + '?page=' + encodeURIComponent(String(page)) : base;
}
function libraryHref(opts) {
  const s = libraryDefaultSpec();
  s.root = Number(opts && opts.root) || 0;
  s.dir = str(opts && opts.dir);
  s.filter = str(opts && opts.filter) || 'all';
  s.q = str(opts && opts.q);
  s.page = numOrNull(opts && opts.page) || 1;
  return librarySpecHref(s, s.page);
}
function libraryLastKey() {
  if (!state.profile || state.profile.id === null || state.profile.id === undefined) return '';
  return 'lyra.library.last.' + state.profile.id;
}
function readLibraryLast() {
  const key = libraryLastKey();
  if (!key) return '';
  try {
    const raw = window.localStorage.getItem(key);
    if (!raw) return '';
    let v = raw;
    try { const p = JSON.parse(raw); if (p && typeof p.path === 'string') v = p.path; } catch (err) { /* raw path */ }
    if (typeof v !== 'string' || v.charAt(0) !== '/') return '';
    if (v === '/library' || v.indexOf('/library?') === 0 || v.indexOf('/library/view/') === 0) return v;
  } catch (err) { /* storage unavailable */ }
  return '';
}
function storeLibraryLast(path) {
  if (!path || path === '/library') return;
  if (!state.profile || state.themeSource !== 'server') return;
  const home = state.profile.data && state.profile.data.library;
  if (!home || home.remember_last !== true) return;
  const key = libraryLastKey();
  if (!key) return;
  try { window.localStorage.setItem(key, JSON.stringify({ path: path, at: Date.now() })); } catch (err) { /* ignore */ }
}
function clearLibraryLast() {
  const key = libraryLastKey();
  if (!key) return;
  try { window.localStorage.removeItem(key); } catch (err) { /* ignore */ }
}
function libraryProfileViews() {
  return state.profile && state.profile.data && Array.isArray(state.profile.data.views) ? state.profile.data.views.filter(isObj) : [];
}
function findLibraryView(id) {
  return libraryProfileViews().find(function (v) { return String(v.id) === String(id); }) || null;
}
function libraryExplicitQuery(q) {
  return ['root', 'dir', 'filter', 'q', 'sort', 'order', 'page_size', 'layout', 'cover_size', 'density', 'columns', 'page', 'view'].some(function (k) { return q.has(k); });
}
function rootOptionLabel(root) {
  const id = root && root.id !== undefined && root.id !== null ? '根 #' + root.id : '根（无 id）';
  const path = root ? str(root.path) : '';
  return id + (path ? ' · ' + path : '') + (root && root.enabled === false ? '（未启用）' : '');
}
function immediateChildDirs(dirs, dir) {
  const prefix = dir ? (dir.charAt(dir.length - 1) === '/' ? dir : dir + '/') : '';
  const seen = {};
  const out = [];
  for (const d of asArray(dirs)) {
    if (typeof d !== 'string' || !d) continue;
    if (prefix && d.indexOf(prefix) !== 0) continue;
    const rest = d.slice(prefix.length);
    if (!rest) continue;
    const first = rest.split('/')[0];
    if (!first) continue;
    const full = prefix + first;
    if (!seen[full]) { seen[full] = true; out.push({ full: full, name: first }); }
  }
  out.sort(function (a, b) { return a.name.localeCompare(b.name, 'zh-CN'); });
  return out;
}
function libraryBreadcrumbs(spec) {
  const root = Number(spec.root) || 0;
  const dir = str(spec.dir);
  const crumbs = h('ol', { class: 'crumbs' });
  const rootText = root ? '根 #' + root : '全部根目录';
  const withDir = function (nextDir) {
    return librarySpecHref(Object.assign({}, spec, { dir: nextDir, page: 1 }), 1);
  };
  if (!dir) {
    crumbs.appendChild(h('li', null, h('span', { 'aria-current': 'page', class: 'crumb-root', text: rootText })));
  } else {
    crumbs.appendChild(h('li', null, h('a', { href: withDir(''), 'data-link': true, 'data-focus-key': 'crumb-root', text: rootText })));
    const segs = dir.split('/').filter(Boolean);
    let acc = '';
    for (let i = 0; i < segs.length; i++) {
      acc = acc ? acc + '/' + segs[i] : segs[i];
      const last = i === segs.length - 1;
      const li = h('li');
      if (last) li.appendChild(h('span', { 'aria-current': 'page', text: segs[i] }));
      else li.appendChild(h('a', { href: withDir(acc), 'data-link': true, 'data-focus-key': 'crumb-' + i }, segs[i]));
      crumbs.appendChild(li);
    }
  }
  return h('nav', { class: 'crumbs-wrap', 'aria-label': '当前目录' }, crumbs);
}
function librarySortLabel(sort) { return LIB_SORT_LABELS[sort] || sort || '—'; }
function libraryFilterLabel(filter) {
  let label = filter || 'all';
  for (const entry of TRACK_FILTERS) if (entry[0] === filter) label = entry[1];
  return label;
}
function libraryCoverUrl(item) {
  const direct = safeApiMediaUrl(item && (item.cover_url || item.thumb_url));
  if (direct) return direct;
  const id = numOrNull(item && item.id);
  if (id === null) return '';
  if (str(item && item.cover_state) === 'missing') return '';
  return '/api/tracks/' + encodeURIComponent(String(id)) + '/cover';
}
function libraryCoverPlaceholder() {
  return h('span', { class: 'lib-grid-cover-placeholder', 'aria-hidden': 'true' }, svgIcon('file', 'icon icon-lg'));
}
function libraryTrackHref(id, spec) {
  const href = '/track/' + encodeURIComponent(String(id));
  // The review queue is the only entry point that may offer the red reject action.
  return str(spec && spec.filter) === 'needs_review' ? href + '?from=review' : href;
}

function libraryTable(items, spec, selection) {
  const table = h('table', { class: 'data track-table' });
  const cols = Array.isArray(spec.columns) ? spec.columns.filter(function (c) { return LIB_COLUMN_LABELS[c]; }) : [];
  const head = h('tr', null);
  if (selection) head.appendChild(h('th', { scope: 'col', class: 'lib-select-col', text: '选' }));
  for (const col of cols) head.appendChild(h('th', { scope: 'col', class: col === 'duration' || col === 'size' ? 'num' : null, text: LIB_COLUMN_LABELS[col] }));
  head.appendChild(h('th', { scope: 'col', text: '操作' }));
  table.appendChild(h('thead', null, head));
  const tbody = h('tbody');
  for (const item of items) {
    if (!isObj(item)) continue;
    const id = numOrNull(item.id);
    const href = id === null ? '' : libraryTrackHref(id, spec);
    const rel = str(item.rel_path);
    const tr = h('tr', null);
    if (selection && id !== null) {
      const pick = h('input', { type: 'checkbox', 'aria-label': '选择曲目 ' + (str(item.title) || fileName(rel) || id) });
      selection.bind(id, pick);
      tr.appendChild(h('td', { class: 'lib-select-col' }, pick));
    }
    for (const col of cols) {
      if (col === 'rel_path') {
        const td = h('td');
        const wrap = h('div', { class: 'track-file' });
        wrap.appendChild(svgIcon('file', 'icon'));
        const box = h('div', { class: 'track-name' });
        if (href) box.appendChild(h('a', { href: href, 'data-link': true, 'data-focus-key': 'track-file-' + id, title: rel || null, text: fileName(rel) }));
        else box.appendChild(h('span', { text: fileName(rel) }));
        if (rel) box.appendChild(h('div', { class: 'track-rel', text: rel }));
        wrap.appendChild(box);
        td.appendChild(wrap);
        tr.appendChild(td);
      } else if (col === 'title') {
        const td = h('td', { class: 'track-title-cell' });
        if (str(item.title)) {
          if (href) td.appendChild(h('a', { href: href, 'data-link': true, 'data-focus-key': 'track-title-' + id, title: item.title, text: item.title }));
          else td.appendChild(document.createTextNode(item.title));
        } else td.appendChild(h('span', { class: 'muted', text: '—' }));
        tr.appendChild(td);
      } else if (col === 'artist') {
        const artists = Array.isArray(item.artists) ? item.artists.filter(function (x) { return typeof x === 'string' && x; }) : [];
        tr.appendChild(h('td', { class: 'wrap-cell', text: artists.length ? artists.join(' / ') : '—' }));
      } else if (col === 'album') {
        tr.appendChild(h('td', { class: 'wrap-cell', text: str(item.album) || '—' }));
      } else if (col === 'year') {
        tr.appendChild(h('td', { text: str(item.year) || '—' }));
      } else if (col === 'format') {
        tr.appendChild(h('td', { text: str(item.format) || '—' }));
      } else if (col === 'duration') {
        tr.appendChild(h('td', { class: 'num', text: fmtDurationMs(numOrNull(item.duration_ms)) }));
      } else if (col === 'size') {
        tr.appendChild(h('td', { class: 'num', title: numOrNull(item.size) !== null ? fmtInt(item.size) + ' 字节' : null, text: fmtBytes(numOrNull(item.size)) }));
      } else if (col === 'mtime') {
        tr.appendChild(h('td', null, fullTime(numOrNull(item.mtime_ns))));
      } else if (col === 'cover') {
        tr.appendChild(h('td', null, mediaStateChip(str(item.cover_state))));
      } else if (col === 'lyrics') {
        tr.appendChild(h('td', null, mediaStateChip(str(item.lyrics_state))));
      } else if (col === 'state') {
        tr.appendChild(h('td', null, trackStateChip(item.state, str(item.state_reason))));
      }
    }
    tr.appendChild(h('td', null, href
      ? h('a', { class: 'text-link', href: href, 'data-link': true, 'data-focus-key': 'track-detail-' + id }, '详情', svgIcon('arrow', 'icon icon-sm'))
      : h('span', { class: 'muted', text: '—' })));
    tbody.appendChild(tr);
  }
  table.appendChild(tbody);
  /* modest minimum width based on the selected columns, never a guessed cover path */
  table.style.minWidth = Math.max(360, Math.min(1300, 80 + cols.length * 110)) + 'px';
  return table;
}
function libraryGrid(items, spec, selection) {
  const cols = Array.isArray(spec.columns) ? spec.columns : [];
  const grid = h('div', { class: 'lib-grid cover-' + (spec.cover_size || 'sm') + ' density-' + (spec.density || 'comfortable') });
  for (const item of items) {
    if (!isObj(item)) continue;
    const id = numOrNull(item.id);
    const href = id === null ? '' : libraryTrackHref(id, spec);
    const rel = str(item.rel_path);
    const card = h('article', { class: 'lib-grid-card' });
    const coverLink = href ? h('a', { class: 'lib-grid-cover', href: href, 'data-link': true, 'aria-label': '查看曲目 ' + (str(item.title) || fileName(rel)), title: str(item.title) || fileName(rel) }) : h('div', { class: 'lib-grid-cover' });
    const coverUrl = libraryCoverUrl(item);
    if (coverUrl) {
      const img = h('img', { src: coverUrl, alt: '曲目封面', loading: 'lazy', decoding: 'async' });
      img.addEventListener('error', function () { replaceChildrenSafe(coverLink, document.createTextNode('')); coverLink.appendChild(libraryCoverPlaceholder()); });
      coverLink.appendChild(img);
    } else {
      coverLink.appendChild(libraryCoverPlaceholder());
    }
    card.appendChild(coverLink);
    if (selection && id !== null) {
      const pick = h('input', { type: 'checkbox', class: 'lib-grid-select', 'aria-label': '选择曲目 ' + (str(item.title) || fileName(rel) || id) });
      selection.bind(id, pick);
      card.appendChild(pick);
    }
    const body = h('div', { class: 'lib-grid-body' });
    const title = href ? h('a', { class: 'lib-grid-title', href: href, 'data-link': true, 'data-focus-key': 'lib-grid-title-' + id, title: str(item.title) || rel || null }, str(item.title) || fileName(rel) || '未命名曲目') : h('span', { class: 'lib-grid-title', text: fileName(rel) || '未命名曲目' });
    body.appendChild(title);
    if (cols.indexOf('rel_path') !== -1 && rel) body.appendChild(h('div', { class: 'lib-grid-path', text: rel }));
    const meta = h('div', { class: 'lib-grid-meta' });
    const artists = Array.isArray(item.artists) ? item.artists.filter(function (x) { return typeof x === 'string' && x; }).join(' / ') : '';
    const bits = [];
    if (cols.indexOf('artist') !== -1 && artists) bits.push(artists);
    if (cols.indexOf('album') !== -1 && str(item.album)) bits.push(str(item.album));
    if (cols.indexOf('year') !== -1 && str(item.year)) bits.push(str(item.year));
    if (cols.indexOf('format') !== -1 && str(item.format)) bits.push(str(item.format));
    if (cols.indexOf('duration') !== -1) bits.push(fmtDurationMs(numOrNull(item.duration_ms)));
    if (cols.indexOf('size') !== -1) bits.push(fmtBytes(numOrNull(item.size)));
    if (cols.indexOf('mtime') !== -1) bits.push(fullTime(numOrNull(item.mtime_ns)));
    if (bits.length) meta.appendChild(h('span', { class: 'lib-grid-meta-text', text: bits.join(' · ') }));
    if (cols.indexOf('cover') !== -1) meta.appendChild(mediaStateChip(str(item.cover_state)));
    if (cols.indexOf('lyrics') !== -1) meta.appendChild(mediaStateChip(str(item.lyrics_state)));
    if (cols.indexOf('state') !== -1) meta.appendChild(trackStateChip(item.state, str(item.state_reason)));
    if (meta.childNodes.length) body.appendChild(meta);
    body.appendChild(h('div', { class: 'lib-grid-actions' },
      href ? h('a', { class: 'text-link', href: href, 'data-link': true, 'data-focus-key': 'lib-grid-detail-' + id }, '详情', svgIcon('arrow', 'icon icon-sm')) : h('span', { class: 'muted', text: '—' })));
    card.appendChild(body);
    grid.appendChild(card);
  }
  return grid;
}
function libraryEmpty(probableEmptyCatalog, hasFilters, root, dir) {
  let title = '当前目录没有曲目';
  let text = '这个目录下没有入库的音频文件。';
  if (probableEmptyCatalog) {
    title = '尚未扫描曲库';
    text = '服务端返回 scanned=false，曲库中还没有入库曲目。先在首页运行扫描，再回来浏览。';
  } else if (hasFilters) {
    title = '没有符合条件的曲目';
    text = '当前筛选/搜索/视图条件下没有结果。可以清除筛选或切换视图。';
  } else if (root || dir) {
    title = '当前目录没有曲目';
    text = '这个目录下没有入库的音频文件；可返回上级目录，或切换根目录。';
  }
  const extra = h('div', { class: 'btn-row' });
  if (hasFilters) extra.appendChild(h('a', { class: 'btn-ghost btn-sm', href: '/library?view=none', 'data-link': true, 'data-focus-key': 'lib-clear-filters' }, '清除筛选'));
  if (probableEmptyCatalog) extra.appendChild(internalLink('/', '去首页扫描', { class: 'btn-ghost btn-sm' }, 'arrow'));
  const empty = emptyBlock(title, text, extra);
  empty.classList.add('section-gap');
  return empty;
}
function buildLibraryViewBar(spec, viewId, viewName) {
  const frag = document.createDocumentFragment();
  const views = libraryProfileViews();
  const available = state.profile && state.themeSource === 'server';
  const bar = h('div', { class: 'lib-viewbar' });
  if (available) {
    const left = h('div', { class: 'lib-view-left' });
    left.appendChild(h('span', { class: 'form-label', text: '保存视图' }));
    const sel = h('select', { class: 'input', id: 'libViewSelect', 'aria-label': '选择保存视图' });
    if (!viewId) sel.appendChild(h('option', { value: '__custom__', selected: true, text: '自定义浏览（未保存）' }));
    sel.appendChild(h('option', { value: '__none__', selected: false, text: '全部曲目（不套用视图）' }));
    for (const v of views) {
      sel.appendChild(h('option', { value: String(v.id), selected: viewId !== null && String(v.id) === String(viewId), text: (v.pinned === true ? '★ ' : '') + (str(v.name) || str(v.id)) }));
    }
    sel.addEventListener('change', function () {
      if (sel.value === '__none__') navigate('/library?view=none');
      else if (sel.value && sel.value !== '__custom__') navigate(libraryViewHref(sel.value));
    });
    left.appendChild(sel);
    if (viewName) left.appendChild(h('span', { class: 'chip', text: '当前视图：' + viewName }));
    bar.appendChild(left);
    const actions = h('div', { class: 'lib-view-actions' });
    const saveDetails = h('details', { class: 'lib-saveview' });
    actions.appendChild(saveDetails);
    bar.appendChild(actions);
    frag.appendChild(bar);
    const pinned = views.filter(function (v) { return isObj(v) && v.pinned === true; });
    if (pinned.length) {
      const pinRow = h('div', { class: 'lib-pinned' }, h('span', { class: 'pref-note', text: '钉选：' }));
      for (const v of pinned) pinRow.appendChild(h('a', { class: 'chip', href: libraryViewHref(v.id), 'data-link': true }, '★ ' + (str(v.name) || str(v.id))));
      frag.appendChild(pinRow);
    }
    buildLibrarySaveViewForm(saveDetails, spec, viewId);
    return frag;
  }
  bar.appendChild(h('span', { class: 'muted', text: '保存视图需要服务端配置档；当前为库浏览模式。' }));
  frag.appendChild(bar);
  return frag;
}
function buildLibrarySaveViewForm(details, spec, viewId) {
  clearNode(details);
  details.appendChild(h('summary', { class: 'btn-ghost btn-sm', 'data-focus-key': 'lib-save-view-btn' }, '保存当前为视图'));
  const form = h('form', { class: 'lib-saveview-form', id: 'libSaveViewForm', novalidate: true });
  form.appendChild(h('p', { class: 'pref-note', text: '保存当前已应用的筛选、排序、页大小、列、布局、封面尺寸与密度；先应用“视图设置”再保存。不保存 page 页码。' }));
  const label = h('label', { class: 'form-label', for: 'libSaveViewName', text: '视图名称' });
  const name = h('input', { class: 'input', id: 'libSaveViewName', type: 'text', maxlength: '80', placeholder: '例如 缺封面 · 最近修改', required: true });
  const pin = h('input', { type: 'checkbox', id: 'libSaveViewPin' });
  const def = h('input', { type: 'checkbox', id: 'libSaveViewDefault' });
  if (viewId) {
    const cur = findLibraryView(viewId);
    if (cur && cur.pinned === true) pin.checked = true;
  }
  const err = h('p', { class: 'form-error', id: 'libSaveViewError', role: 'alert', hidden: true });
  const actions = h('div', { class: 'form-actions' });
  const save = h('button', { class: 'btn-primary btn-sm', type: 'submit' }, '保存为视图');
  actions.appendChild(save);
  actions.appendChild(h('label', { class: 'inline-check', for: 'libSaveViewPin' }, pin, h('span', { text: '钉选到首页' })));
  actions.appendChild(h('label', { class: 'inline-check', for: 'libSaveViewDefault' }, def, h('span', { text: '设为默认视图' })));
  form.appendChild(label); form.appendChild(name); form.appendChild(err); form.appendChild(actions);
  form.addEventListener('submit', async function (ev) {
    ev.preventDefault();
    clearPrefError(err);
    const viewName = name.value.trim();
    if (!viewName) { showPrefError(err, new Error('请输入视图名称。')); return; }
    if (!state.profile || state.themeSource !== 'server') { showPrefError(err, new Error('保存视图需要服务端配置档。')); return; }
    if (state.themeDraftDirty || state.homeDraftDirty) { toast('当前有未保存的偏好草稿；请先保存或放弃。', 'error'); return; }
    const views = libraryProfileViews();
    if (views.length >= 50) { showPrefError(err, new Error('最多允许 50 个视图。')); return; }
    const id = makeSavedViewId(views);
    const newView = {
      id: id, name: viewName, root: Number(spec.root) || 0, dir: str(spec.dir), filter: str(spec.filter) || 'all', q: str(spec.q),
      sort: str(spec.sort) || 'rel_path', order: spec.order === 'desc' ? 'desc' : 'asc', page_size: Number(spec.page_size) || 100,
      columns: Array.isArray(spec.columns) ? spec.columns.slice() : DEFAULT_VIEW_COLUMNS.slice(), layout: spec.layout === 'grid' ? 'grid' : 'list',
      cover_size: (spec.cover_size === 'md' || spec.cover_size === 'lg') ? spec.cover_size : 'sm', density: spec.density === 'compact' ? 'compact' : 'comfortable', pinned: pin.checked
    };
    const data = deepClone(state.profile.data);
    data.views.push(newView);
    if (def.checked) data.library.default_view_id = id;
    setButtonBusy(save, true, '正在保存…');
    try {
      const updated = await saveProfileData(state.profile.id, data);
      replaceProfileInState(updated);
      state.ui = normalizeTheme(updated.data.theme);
      state.themeBaseline = normalizeTheme(updated.data.theme);
      syncUiControls();
      toast('视图已保存。', 'ok');
      navigate(libraryViewHref(id));
    } catch (er) { if (!handleFailure(er)) showPrefError(err, er); if (save.isConnected) setButtonBusy(save, false); }
  });
  details.appendChild(form);
}
function makeSavedViewId(views) {
  for (let i = 0; i < 20; i++) {
    const id = 'v' + Date.now().toString(36) + Math.random().toString(36).slice(2, 6);
    if (!views.some(function (v) { return String(v.id) === id; })) return id;
  }
  return 'v' + Date.now().toString(36) + 'x';
}
function buildLibrarySettings(spec) {
  const details = h('details', { class: 'lib-settings', id: 'libSettings' });
  details.appendChild(h('summary', { text: '视图设置（排序 / 分页 / 列 / 布局 / 封面尺寸 / 密度）' }));
  const allowedSorts = libraryAllowedSorts();
  const allowedColumns = libraryAllowedColumns();
  const form = h('form', { class: 'lib-settings-form', id: 'libSettingsForm', novalidate: true });
  const grid = h('div', { class: 'lib-settings-grid' });
  const sortField = h('div', { class: 'form-field' });
  sortField.appendChild(h('label', { class: 'form-label', for: 'libSort', text: '排序' }));
  const sortSel = h('select', { class: 'input', id: 'libSort', name: 'sort' });
  let sortFound = false;
  for (const s of allowedSorts) {
    if (s === spec.sort) sortFound = true;
    sortSel.appendChild(h('option', { value: s, selected: s === spec.sort, text: LIB_SORT_LABELS[s] || s }));
  }
  if (!sortFound) sortSel.appendChild(h('option', { value: spec.sort, selected: true, text: '未知排序：' + spec.sort }));
  sortField.appendChild(sortSel); grid.appendChild(sortField);
  const orderField = h('div', { class: 'form-field' });
  orderField.appendChild(h('label', { class: 'form-label', for: 'libOrder', text: '顺序' }));
  const orderSel = h('select', { class: 'input', id: 'libOrder', name: 'order' });
  [['asc', '升序'], ['desc', '降序']].forEach(function (o) { orderSel.appendChild(h('option', { value: o[0], selected: spec.order === o[0], text: o[1] })); });
  orderField.appendChild(orderSel); grid.appendChild(orderField);
  const pageField = h('div', { class: 'form-field' });
  pageField.appendChild(h('label', { class: 'form-label', for: 'libPageSize', text: '每页条数' }));
  const pageSel = h('select', { class: 'input', id: 'libPageSize', name: 'page_size' });
  const sizes = [25, 50, 100, 200];
  if (sizes.indexOf(Number(spec.page_size)) === -1 && Number(spec.page_size) > 0) sizes.push(Number(spec.page_size));
  sizes.sort(function (a, b) { return a - b; });
  for (const sz of sizes) pageSel.appendChild(h('option', { value: String(sz), selected: Number(spec.page_size) === sz, text: String(sz) + ' 条' }));
  pageField.appendChild(pageSel); grid.appendChild(pageField);
  const layoutField = h('div', { class: 'form-field' });
  layoutField.appendChild(h('label', { class: 'form-label', for: 'libLayout', text: '布局' }));
  const layoutSel = h('select', { class: 'input', id: 'libLayout', name: 'layout' });
  [['list', '列表'], ['grid', '网格']].forEach(function (o) { layoutSel.appendChild(h('option', { value: o[0], selected: spec.layout === o[0], text: o[1] })); });
  layoutField.appendChild(layoutSel); grid.appendChild(layoutField);
  const coverField = h('div', { class: 'form-field' });
  coverField.appendChild(h('label', { class: 'form-label', for: 'libCoverSize', text: '网格封面尺寸' }));
  const coverSel = h('select', { class: 'input', id: 'libCoverSize', name: 'cover_size' });
  [['sm', '小'], ['md', '中'], ['lg', '大']].forEach(function (o) { coverSel.appendChild(h('option', { value: o[0], selected: spec.cover_size === o[0], text: o[1] })); });
  coverField.appendChild(coverSel); grid.appendChild(coverField);
  const densityField = h('div', { class: 'form-field' });
  densityField.appendChild(h('label', { class: 'form-label', for: 'libDensity', text: '列表密度' }));
  const densitySel = h('select', { class: 'input', id: 'libDensity', name: 'density' });
  [['comfortable', '舒适'], ['compact', '紧凑']].forEach(function (o) { densitySel.appendChild(h('option', { value: o[0], selected: spec.density === o[0], text: o[1] })); });
  densityField.appendChild(densitySel); grid.appendChild(densityField);
  form.appendChild(grid);
  form.appendChild(h('h3', { class: 'section-sub', text: '显示列与顺序（勾选并上移/下移；应用后才生效）' }));
  const colList = h('ul', { class: 'lib-col-list', id: 'libColumnList', 'aria-label': '显示列与顺序' });
  const selected = new Set(Array.isArray(spec.columns) ? spec.columns : []);
  const ordered = allowedColumns.filter(function (c) { return selected.has(c); });
  for (const c of allowedColumns) if (!selected.has(c)) ordered.push(c);
  for (const c of ordered) {
    const row = h('li', { class: 'lib-col-row', 'data-col': c });
    const drag = h('span', { class: 'home-drag-handle', draggable: 'true', 'aria-hidden': 'true', title: '拖拽排序' }, svgIcon('grip', 'icon icon-sm'));
    const cb = h('input', { type: 'checkbox', checked: selected.has(c), 'aria-label': '显示 ' + LIB_COLUMN_LABELS[c] });
    const label = h('label', { class: 'inline-check' }, cb, h('span', { text: LIB_COLUMN_LABELS[c] }));
    const up = h('button', { class: 'icon-btn icon-btn-sm', type: 'button', 'aria-label': '上移列 ' + LIB_COLUMN_LABELS[c] }, svgIcon('up', 'icon icon-sm'));
    const down = h('button', { class: 'icon-btn icon-btn-sm', type: 'button', 'aria-label': '下移列 ' + LIB_COLUMN_LABELS[c] }, svgIcon('down', 'icon icon-sm'));
    function refresh() {
      const items = Array.from(colList.children);
      items.forEach(function (li, i) {
        const b1 = li.querySelector('[aria-label^="上移列"]');
        const b2 = li.querySelector('[aria-label^="下移列"]');
        if (b1) b1.disabled = i === 0;
        if (b2) b2.disabled = i === items.length - 1;
      });
    }
    up.addEventListener('click', function () { if (row.previousElementSibling) { colList.insertBefore(row, row.previousElementSibling); refresh(); up.focus(); } });
    down.addEventListener('click', function () { if (row.nextElementSibling) { colList.insertBefore(row.nextElementSibling, row); refresh(); down.focus(); } });
    drag.addEventListener('dragstart', function (ev) { ev.dataTransfer.effectAllowed = 'move'; ev.dataTransfer.setData('text/plain', c); row.classList.add('is-dragging'); });
    drag.addEventListener('dragend', function () { row.classList.remove('is-dragging'); });
    row.addEventListener('dragover', function (ev) { ev.preventDefault(); });
    row.addEventListener('drop', function (ev) { ev.preventDefault(); const dragCol = ev.dataTransfer && ev.dataTransfer.getData('text/plain'); if (!dragCol) return; const src = Array.from(colList.children).find(function (li) { return li.getAttribute('data-col') === dragCol; }); if (src && src !== row) colList.insertBefore(src, row); refresh(); });
    row.appendChild(drag); row.appendChild(label); row.appendChild(h('span', { class: 'grow' })); row.appendChild(up); row.appendChild(down);
    colList.appendChild(row);
  }
  form.appendChild(colList);
  refreshLibColumnButtons(colList);
  const actions = h('div', { class: 'form-actions' });
  const apply = h('button', { class: 'btn-primary btn-sm', type: 'submit', 'data-focus-key': 'lib-settings-apply' }, '应用视图设置');
  actions.appendChild(apply);
  form.appendChild(actions);
  form.addEventListener('submit', function (ev) {
    ev.preventDefault();
    const next = Object.assign({}, spec, {
      sort: sortSel.value,
      order: orderSel.value === 'desc' ? 'desc' : 'asc',
      page_size: Number(pageSel.value) || 100,
      layout: layoutSel.value === 'grid' ? 'grid' : 'list',
      cover_size: ['sm', 'md', 'lg'].indexOf(coverSel.value) !== -1 ? coverSel.value : 'sm',
      density: densitySel.value === 'compact' ? 'compact' : 'comfortable',
      columns: readLibColumnOrder(colList),
      page: 1
    });
    navigate(librarySpecHref(next, 1));
  });
  details.appendChild(form);
  return details;
}
function refreshLibColumnButtons(colList) {
  const items = Array.from(colList.children);
  items.forEach(function (li, i) {
    const b1 = li.querySelector('[aria-label^="上移列"]');
    const b2 = li.querySelector('[aria-label^="下移列"]');
    if (b1) b1.disabled = i === 0;
    if (b2) b2.disabled = i === items.length - 1;
  });
}
function readLibColumnOrder(colList) {
  const out = [];
  for (const li of Array.from(colList.children)) {
    const cb = li.querySelector('input[type="checkbox"]');
    if (cb && cb.checked) out.push(li.getAttribute('data-col'));
  }
  return out;
}
function buildLibraryPage(opts) {
  const data = isObj(opts.data) ? opts.data : {};
  const items = asArray(data.items).filter(isObj);
  const roots = asArray(data.roots).filter(isObj);
  const dirs = asArray(data.dirs).filter(function (d) { return typeof d === 'string'; });
  const spec = opts.spec;
  const root = Number(spec.root) || 0;
  const dir = str(spec.dir);
  const filterValue = str(spec.filter) || 'all';
  const search = str(spec.q);
  const page = numOrNull(data.page) || spec.page || 1;
  const pageSize = numOrNull(data.page_size) || spec.page_size || 100;
  const total = numOrNull(data.total);
  const totalPages = numOrNull(data.total_pages);
  const scanned = data.scanned !== false;
  const rootPath = (function () { for (const r of roots) if (String(r.id) === String(root)) return str(r.path); return ''; })();
  const hasFilters = filterValue !== 'all' || search !== '';
  const likelyEmptyCatalog = data.scanned === false && root === 0 && !dir && !hasFilters;
  const frag = document.createDocumentFragment();
  frag.appendChild(pageHead({
    eyebrow: 'Library', title: '曲库',
    lead: '按配置根目录逐级浏览；只显示根内相对路径。筛选/排序/分页走服务端；封面/歌词状态来自服务端字段，列表接口未返回缩略图 URL 时不加载或猜测封面路径。'
  }));
  frag.appendChild(buildLibraryViewBar(spec, opts.viewId, opts.viewName));
  frag.appendChild(buildLibraryFilterForm(spec, roots, root, dir, filterValue, search));
  frag.appendChild(buildLibrarySettings(spec));
  frag.appendChild(h('div', { class: 'section-gap' }, libraryBreadcrumbs(spec)));
  const childDirs = immediateChildDirs(dirs, dir);
  if (childDirs.length) {
    const dirBlock = h('div', { class: 'dir-block' });
    dirBlock.appendChild(h('h2', { class: 'dir-head', text: '子目录（' + fmtInt(childDirs.length) + '）' }));
    const list = h('div', { class: 'dir-list' });
    for (const child of childDirs) {
      list.appendChild(h('a', { class: 'dir-item', href: librarySpecHref(Object.assign({}, spec, { dir: child.full, page: 1 }), 1), 'data-link': true, title: child.full }, svgIcon('folder', 'icon'), h('span', { text: child.name })));
    }
    dirBlock.appendChild(list); frag.appendChild(dirBlock);
  }
  const meta = h('div', { class: 'lib-meta' });
  meta.appendChild(h('span', null,
    '第 ', h('strong', { text: fmtInt(page) }), ' 页',
    totalPages !== null ? [' / 共 ', h('strong', { text: fmtInt(totalPages) }), ' 页'] : null,
    total !== null ? [' · 共 ', h('strong', { text: fmtInt(total) }), ' 条'] : null,
    ' · 每页 ', h('strong', { text: fmtInt(pageSize) }), ' 条'));
  if (filterValue !== 'all') meta.appendChild(h('span', { class: 'chip', text: '筛选：' + libraryFilterLabel(filterValue) }));
  if (search) meta.appendChild(h('span', { class: 'chip', text: '搜索：' + search }));
  meta.appendChild(h('span', { class: 'chip', text: '排序：' + librarySortLabel(spec.sort) + ' · ' + (spec.order === 'desc' ? '降序' : '升序') }));
  if (likelyEmptyCatalog) meta.appendChild(h('span', { class: 'delta is-warn', text: '尚未扫描' }));
  if (opts.viewName) meta.appendChild(h('span', { class: 'chip', text: '视图：' + opts.viewName }));
  if (spec.layout === 'grid') meta.appendChild(h('span', { class: 'chip', text: '网格 · 封面 ' + spec.cover_size }));
  frag.appendChild(meta);
  if (items.length) frag.appendChild(h('p', { class: 'scroll-hint', text: spec.layout === 'grid' ? '窄屏下网格自动单列；点击封面或标题进入详情。' : '窄屏可左右滑动曲目表查看全部列；点击文件名可直接进入详情。' }));
  const selectedIds = new Set();
  const selectionBoxes = new Map();
  const itemIds = items.map(function (it) { return numOrNull(it && it.id); }).filter(function (id) { return id !== null; }).map(String);
  const selection = {
    bind: function (id, box) {
      const key = String(id);
      selectionBoxes.set(key, box);
      box.checked = selectedIds.has(key);
      box.addEventListener('change', function () {
        if (box.checked) selectedIds.add(key); else selectedIds.delete(key);
        updateBulkBar();
      });
    },
    setAll: function (on) {
      for (const key of itemIds) {
        if (on) selectedIds.add(key); else selectedIds.delete(key);
        const box = selectionBoxes.get(key);
        if (box) box.checked = on;
      }
      updateBulkBar();
    },
    clear: function () { this.setAll(false); }
  };
  let bulkCount = null;
  let bulkReject = null;
  let bulkSelectAll = null;
  let bulkClear = null;
  let bulkStatus = null;
  function updateBulkBar() {
    if (!bulkCount) return;
    const n = selectedIds.size;
    bulkCount.textContent = '已选 ' + fmtInt(n) + ' / ' + fmtInt(itemIds.length) + ' 首';
    bulkSelectAll.textContent = n > 0 && n === itemIds.length ? '取消全选' : '全选本页';
    bulkClear.disabled = n === 0;
    bulkReject.disabled = n === 0 || !isWritable();
    bulkStatus.textContent = n ? '驳回后停止后续自动刮削；不撤销已写入字段。' : '勾选曲目后可批量驳回。';
  }
  async function waitForBatchJob(jobId) {
    for (let i = 0; i < 120; i++) {
      const job = await api('GET', '/api/jobs/' + encodeURIComponent(String(jobId)));
      if (job && job.state === 'done') return job;
      if (job && (job.state === 'failed' || job.state === 'canceled')) {
        throw new Error(str(job.last_error) || '批量驳回任务 ' + (job.state || '失败'));
      }
      await new Promise(function (resolve) { setTimeout(resolve, 250); });
    }
    throw new Error('批量驳回任务尚未完成，请稍后在任务页确认。');
  }
  async function rejectSelectedTracks() {
    if (!selectedIds.size) return;
    if (!isWritable()) { announce('只读模式不能驳回曲目。'); return; }
    const ids = Array.from(selectedIds).map(Number).filter(function (id) { return id > 0; });
    if (!ids.length) return;
    if (!window.confirm('驳回选中的 ' + ids.length + ' 首曲目？后续自动刮削会跳过它们；已写入字段不自动撤销。')) return;
    setButtonBusy(bulkReject, true, '正在入队…');
    try {
      const resp = await api('POST', '/api/tracks/reject', { body: { track_ids: ids, reason: '' } });
      const queued = parseEnqueueResponse(resp);
      if (queued.id === null) throw new ApiError('服务端未返回批量驳回任务编号。', { status: 0, code: 'missing_job_id' });
      if (queued.workerStarted === false) {
        announce('批量驳回已入队，但 worker 未自动启动；请在任务页查看。');
        return;
      }
      const job = await waitForBatchJob(queued.id);
      const result = isObj(job.result) ? job.result : {};
      const count = numOrNull(result.rejected) !== null ? numOrNull(result.rejected) : ids.length;
      announce('已驳回 ' + fmtInt(count) + ' 首；后续自动刮削已停止。');
      await renderRoute({ nav: false });
    } catch (err) {
      if (err && err.name === 'AbortError') return;
      if (handleFailure(err)) return;
      announce(err && err.message ? err.message : '批量驳回失败。');
    } finally {
      if (bulkReject && bulkReject.isConnected) setButtonBusy(bulkReject, false);
    }
  }
  if (items.length) {
    const bulk = h('div', { class: 'bulk-bar' });
    bulkCount = h('span', { class: 'bulk-count' });
    bulkSelectAll = h('button', { class: 'btn-ghost btn-sm', type: 'button' }, '全选本页');
    bulkSelectAll.addEventListener('click', function () {
      selection.setAll(selectedIds.size !== itemIds.length);
    });
    bulkClear = h('button', { class: 'btn-ghost btn-sm', type: 'button' }, '清除选择');
    bulkClear.addEventListener('click', function () { selection.clear(); });
    bulkReject = h('button', { class: 'btn-ghost btn-reject btn-sm', type: 'button', 'data-focus-key': 'batch-reject' }, '批量驳回');
    bulkReject.addEventListener('click', rejectSelectedTracks);
    bulkStatus = h('span', { class: 'bulk-status' });
    bulk.appendChild(bulkCount); bulk.appendChild(bulkSelectAll); bulk.appendChild(bulkClear); bulk.appendChild(bulkReject); bulk.appendChild(bulkStatus);
    frag.appendChild(bulk);
    updateBulkBar();
  }
  if (!items.length) {
    frag.appendChild(libraryEmpty(likelyEmptyCatalog, hasFilters, root, dir));
  } else {
    const panel = h('div', { class: 'panel', style: { marginTop: '14px' }, 'data-list-layout': spec.layout, 'data-list-density': spec.density },
      spec.layout === 'grid' ? libraryGrid(items, spec, selection) : h('div', { class: 'table-scroll' }, libraryTable(items, spec, selection)));
    frag.appendChild(panel);
  }
  const pager = h('div', { class: 'pager' });
  pager.appendChild(h('div', { class: 'pager-info', text: opts.viewName ? '当前视图保存了筛选与布局；修改设置后成为未保存的自定义浏览。' : '相对路径只来自当前配置根；点击目录或曲目继续浏览。' }));
  const pagerActions = h('div', { class: 'pager-actions' });
  const prevEnabled = page > 1;
  const nextEnabled = totalPages !== null ? page < totalPages : (items.length > 0 && items.length >= pageSize);
  function pageHref(p) {
    if (opts.viewId) return libraryViewHref(opts.viewId, p);
    return librarySpecHref(Object.assign({}, spec, { page: p }), p);
  }
  if (prevEnabled) pagerActions.appendChild(h('a', { class: 'btn-ghost btn-sm', href: pageHref(page - 1), 'data-link': true, 'data-focus-key': 'lib-prev' }, '上一页'));
  else pagerActions.appendChild(h('span', { class: 'btn-ghost btn-sm', 'aria-disabled': 'true' }, '上一页'));
  if (nextEnabled) pagerActions.appendChild(h('a', { class: 'btn-ghost btn-sm', href: pageHref(page + 1), 'data-link': true, 'data-focus-key': 'lib-next' }, '下一页'));
  else pagerActions.appendChild(h('span', { class: 'btn-ghost btn-sm', 'aria-disabled': 'true' }, '下一页'));
  pager.appendChild(pagerActions); frag.appendChild(pager);
  if (data.scanned === false) frag.appendChild(h('p', { class: 'pref-note', text: '服务端 scanned=false：尚未扫描。本页不伪造数值；可回到首页运行扫描。' }));
  return frag;
}
function buildLibraryFilterForm(spec, roots, root, dir, filterValue, search) {
  const form = h('form', { class: 'lib-toolbar', id: 'libFilterForm', role: 'search', 'aria-label': '曲库过滤与搜索' });
  const filters = h('div', { class: 'lib-filters' });
  const qField = h('div', { class: 'form-field' });
  qField.appendChild(h('label', { class: 'form-label', for: 'libQ', text: '搜索' }));
  const searchInput = h('input', { class: 'input', id: 'libQ', name: 'q', type: 'search', value: search, placeholder: '标题 / 艺人 / 路径', autocomplete: 'off', spellcheck: 'false' });
  qField.appendChild(searchInput); filters.appendChild(qField);
  const rootField = h('div', { class: 'form-field' });
  rootField.appendChild(h('label', { class: 'form-label', for: 'libRoot', text: '根目录' }));
  const rootSelect = h('select', { class: 'input', id: 'libRoot', name: 'root' });
  rootSelect.appendChild(h('option', { value: '', selected: !root, text: roots.length ? '全部启用根目录' : '全部启用根目录（服务端未返回列表）' }));
  let rootFound = !root;
  for (const r of roots) {
    if (r && (r.id === undefined || r.id === null)) continue;
    const val = String(r.id);
    if (Number(val) === root) rootFound = true;
    rootSelect.appendChild(h('option', { value: val, selected: Number(val) === root, text: rootOptionLabel(r) }));
  }
  if (root && !rootFound) rootSelect.appendChild(h('option', { value: String(root), selected: true, text: '根 #' + root + '（当前请求值，服务端未在 roots 中返回）' }));
  rootField.appendChild(rootSelect); filters.appendChild(rootField);
  const filterField = h('div', { class: 'form-field' });
  filterField.appendChild(h('label', { class: 'form-label', for: 'libFilter', text: '筛选' }));
  const filterSelect = h('select', { class: 'input', id: 'libFilter', name: 'filter' });
  let filterFound = false;
  for (const entry of TRACK_FILTERS) {
    if (entry[0] === filterValue) filterFound = true;
    filterSelect.appendChild(h('option', { value: entry[0], selected: entry[0] === filterValue, text: entry[1] }));
  }
  if (!filterFound) filterSelect.appendChild(h('option', { value: filterValue, selected: true, text: '未知过滤：' + filterValue }));
  filterField.appendChild(filterSelect); filters.appendChild(filterField);
  const actionsField = h('div', { class: 'form-actions' });
  actionsField.appendChild(h('button', { class: 'btn-cta', type: 'submit', 'data-focus-key': 'lib-apply' }, '应用'));
  actionsField.appendChild(h('a', { class: 'btn-ghost', href: '/library?view=none', 'data-link': true, 'data-focus-key': 'lib-reset' }, '重置'));
  filters.appendChild(actionsField); form.appendChild(filters);
  form.addEventListener('submit', function (ev) {
    ev.preventDefault();
    const nextRoot = rootSelect.value === '' ? 0 : Number(rootSelect.value);
    const next = Object.assign({}, spec, {
      root: Number.isFinite(nextRoot) ? nextRoot : 0,
      dir: Number.isFinite(nextRoot) && nextRoot === root ? dir : '',
      filter: filterSelect.value,
      q: searchInput.value.trim(),
      page: 1
    });
    navigate(librarySpecHref(next, 1));
  });
  return form;
}
function libraryViewMissing(content, viewId) {
  const frag = document.createDocumentFragment();
  frag.appendChild(pageHead({ back: { href: '/library?view=none', label: '返回曲库' }, eyebrow: 'Library view', title: '保存视图不存在', lead: '视图 #' + viewId + ' 不在当前配置档的保存视图中。本页没有猜测替代视图。' }));
  frag.appendChild(emptyBlock('找不到这个保存视图', '它可能已被删除、改名，或当前配置档没有这个视图。可以打开全部曲目，或在个性化 → 保存视图中管理视图。', h('div', { class: 'btn-row' },
    h('a', { class: 'btn-ghost btn-sm', href: '/library?view=none', 'data-link': true, 'data-focus-key': 'missing-view-all' }, '全部曲目'),
    h('a', { class: 'btn-ghost btn-sm', href: '/preferences?tab=views', 'data-link': true, 'data-focus-key': 'missing-view-manage' }, '管理保存视图'))));
  return frag;
}
async function renderLibrary(route, ctx, content) {
  const q = route.query;
  if (!state.profile || state.themeSource !== 'server') {
    if (route.viewId) { content.replaceChildren(libraryViewMissing(content, route.viewId)); return; }
  }
  if (route.viewId) {
    const view = findLibraryView(route.viewId);
    if (!view) {
      const last = readLibraryLast();
      if (last && last.indexOf('/library/view/' + route.viewId) === 0) clearLibraryLast();
      content.replaceChildren(libraryViewMissing(content, route.viewId));
      return;
    }
    const spec = librarySpecFromView(view);
    const page = parseInt(q.get('page') || '', 10);
    if (Number.isFinite(page) && page > 0) spec.page = page;
    await loadLibraryData(route, ctx, content, spec, view.id, view.name, q);
    return;
  }
  const alias = q.get('view') || '';
  if (alias && alias !== 'none') {
    const page = parseInt(q.get('page') || '', 10);
    const target = libraryViewHref(alias, Number.isFinite(page) && page > 0 ? page : 1);
    history.replaceState({}, '', target);
    await renderRoute({ nav: false });
    return;
  }
  if (!state.profile || state.themeSource !== 'server') {
    await loadLibraryData(route, ctx, content, librarySpecFromQuery(q), '', '', q);
    return;
  }
  if (!libraryExplicitQuery(q)) {
    if (state.routeKey === route.key) {
      const last = readLibraryLast();
      const current = location.pathname + location.search;
      if (last && last !== current) {
        history.replaceState({}, '', last);
        await renderRoute({ nav: false });
        return;
      }
      const defId = state.profile.data.library ? str(state.profile.data.library.default_view_id) : '';
      if (defId) {
        const target = libraryViewHref(defId, 1);
        if (target !== current) {
          history.replaceState({}, '', target);
          await renderRoute({ nav: false });
          return;
        }
      }
    }
  }
  await loadLibraryData(route, ctx, content, librarySpecFromQuery(q), '', '', q);
}
async function loadLibraryData(route, ctx, content, spec, viewId, viewName, q) {
  const params = new URLSearchParams();
  params.set('page', String(spec.page || 1));
  params.set('page_size', String(spec.page_size || 100));
  if (Number(spec.root) > 0) params.set('root', String(spec.root));
  if (spec.dir) params.set('dir', spec.dir);
  if (spec.filter && spec.filter !== 'all') params.set('filter', spec.filter);
  if (spec.q) params.set('q', spec.q);
  if (spec.sort) params.set('sort', spec.sort);
  if (spec.order) params.set('order', spec.order);
  let data;
  try {
    data = await api('GET', '/api/tracks?' + params.toString(), { signal: ctx.signal });
  } catch (err) {
    if (err && err.name === 'AbortError') return;
    if (ctx.seq !== state.renderSeq) return;
    if (handleFailure(err)) return;
    content.replaceChildren(errorBlock(err, function () { renderRoute({ nav: false }); }));
    return;
  }
  if (ctx.seq !== state.renderSeq) return;
  state.library = { spec: spec, viewId: viewId, viewName: viewName, data: data };
  content.replaceChildren(buildLibraryPage({ spec: spec, viewId: viewId, viewName: viewName, data: data }));
  if (state.profile && state.profile.data.library && state.profile.data.library.remember_last === true) {
    const current = location.pathname + location.search;
    if (current !== '/library' && current.indexOf('/library') === 0) storeLibraryLast(current);
  }
}
/* ------------------------------------------------------------------ track */

function ensureTrackRuntime(id) {
  if (!state.track || String(state.track.id) !== String(id)) {
    state.track = { id: String(id), data: null, job: null, status: null, forms: null };
  }
  return state.track;
}
function trackJobRunning(rt) {
  return !!(rt && rt.job && rt.job.workerStarted !== false && jobIsActive(rt.job));
}
function snapshotHistoryIds(rt) {
  const out = [];
  const history = asArray(rt.data && rt.data.history);
  for (const h of history) {
    if (isObj(h) && h.id !== undefined && h.id !== null) out.push(String(h.id));
  }
  return out;
}
function historySortedDesc(data) {
  const arr = asArray(data && data.history).filter(isObj).slice();
  arr.sort(function (a, b) {
    const an = numOrNull(a.applied_ns) || 0;
    const bn = numOrNull(b.applied_ns) || 0;
    if (bn !== an) return bn - an;
    return (numOrNull(b.id) || 0) - (numOrNull(a.id) || 0);
  });
  return arr;
}
function latestVerifyModel(data) {
  const hist = historySortedDesc(data);
  for (const h of hist) {
    const raw = str(h.verify_state);
    if (!raw) continue;
    const info = verifyStateInfo(raw);
    return {
      tone: info.tone,
      title: '最近一次写入验证：' + info.label,
      body: '决策 #' + (h.id !== undefined && h.id !== null ? h.id : '?') + ' · verify_state=' + raw + (str(h.verify_detail) ? ' · ' + h.verify_detail : ''),
      detail: '动作 ' + (str(h.action) || '—') + (str(h.field) ? ' · 字段 ' + h.field : '') + ' · 时间 ' + fmtDateTime(numOrNull(h.applied_ns))
    };
  }
  return null;
}
function trackJobInProgressModel(job) {
  if (!job) return null;
  const id = job.id !== undefined && job.id !== null ? '#' + job.id : '(无编号)';
  const base = '任务 ' + id + ' · state=' + (job.state || '—') + '。';
  if (job.workerStarted === false) {
    return {
      tone: 'warn',
      title: '已入队（worker 未自动启动）',
      body: base + ' worker 未自动启动，任务停在队列，需要 `nomess work` 或 cron 执行；本页不轮询，当前不算成功。',
      detail: job.pollError || ''
    };
  }
  if (job.state === 'queued') {
    return { tone: 'info', title: '已入队', body: base + ' 等待 worker 开始；入队不等于写入成功。', detail: job.pollError || '' };
  }
  if (job.state === 'running') {
    let title = '写入中';
    if (job.kind === 'reject' || job.kind === 'track_reject') title = '处理中';
    else if (job.kind === 'undo') title = '撤销中';
    else if (job.kind === 'candidates') title = '检索候选中';
    else if (job.kind === 'scrape') title = '本曲刮削中';
    return { tone: 'info', title, body: base + ' worker 正在处理；尚未确认结果。', detail: job.pollError || '' };
  }
  if (job.state === 'verifying') {
    let title = '写入并验证中';
    if (job.kind === 'reject' || job.kind === 'track_reject') title = '处理中';
    else if (job.kind === 'undo') title = '撤销验证中';
    else if (job.kind === 'candidates') title = '候选检索处理中';
    return { tone: 'info', title, body: base + ' 正在回读验证；验证通过前不显示成功。', detail: job.pollError || '' };
  }
  return null;
}
function currentTrackStatus(rt) {
  if (!rt) return null;
  if (rt.job && jobIsActive(rt.job)) return trackJobInProgressModel(rt.job);
  if (rt.status) return rt.status;
  return latestVerifyModel(rt.data);
}
function applyWriteStatusModel(el, model) {
  if (!el) return;
  if (!model) {
    el.hidden = true;
    return;
  }
  el.hidden = false;
  const tone = model.tone || '';
  el.className = 'write-status' + (tone ? ' tone-' + tone : '');
  el.setAttribute('role', tone === 'danger' ? 'alert' : 'status');
  el.setAttribute('aria-live', tone === 'danger' ? 'assertive' : 'polite');
  clearNode(el);
  const icon = tone === 'ok' ? 'check' : (tone === 'danger' || tone === 'warn') ? 'warning' : 'clock';
  el.appendChild(h('p', { class: 'write-status-title' }, svgIcon(icon, 'icon icon-sm'), h('span', { text: model.title || '' })));
  if (model.body) el.appendChild(h('p', { class: 'write-status-body', text: model.body }));
  if (model.detail) el.appendChild(h('p', { class: 'write-status-detail', text: model.detail }));
}
function setTrackStatusDisplay(rt) {
  const wrap = document.getElementById('trackStatusWrap');
  const el = document.getElementById('trackWriteStatus');
  if (!wrap || !el) return;
  const model = currentTrackStatus(rt);
  if (!model) {
    wrap.hidden = true;
    return;
  }
  wrap.hidden = false;
  applyWriteStatusModel(el, model);
}
function trackTagMap(tags) {
  const map = Object.create(null);
  for (const t of asArray(tags)) {
    if (!isObj(t) || typeof t.field !== 'string' || !t.field) continue;
    if (!map[t.field]) map[t.field] = [];
    map[t.field].push({
      value: typeof t.value === 'string' ? t.value : (t.value === null || t.value === undefined ? '' : String(t.value)),
      source: str(t.source),
      updated_ns: numOrNull(t.updated_ns) || 0
    });
  }
  return map;
}
function stringTagValues(map, fields) {
  const out = [];
  for (const f of fields) {
    const list = map[f] || [];
    for (const t of list) out.push(t.value);
  }
  return out;
}
function normalizeArtistText(value) {
  return String(value === null || value === undefined ? '' : value)
    .split(/\r?\n/)
    .map(function (s) { return s.trim(); })
    .filter(Boolean)
    .join('\n');
}
function tagSourceLabel(src) {
  const s = str(src);
  const map = { embedded: '内嵌标签', manual: '手工', web: '手工', provider: '自动源', auto: '自动源', sidecar: 'sidecar' };
  return map[s] || (s || '—');
}
function candidateLocalValues(tagMap, field) {
  const fields = (field === 'artists' || field === 'artist') ? ['artist', 'artists'] : [field];
  return stringTagValues(tagMap, fields);
}
function formatGenericValue(v) {
  if (v === null || v === undefined) return '—';
  if (Array.isArray(v)) return v.map(formatGenericValue).join(' / ');
  if (typeof v === 'object') {
    try { return JSON.stringify(v); } catch (err) { return '[对象]'; }
  }
  if (typeof v === 'string') return v === '' ? '（空）' : v;
  return String(v);
}
function orderedCandidateKeys(fields) {
  const known = ['title', 'artists', 'artist', 'album', 'album_artist', 'year', 'genre', 'track_number', 'disc_number'];
  const keys = Object.keys(fields || {});
  const out = [];
  for (const k of known) if (keys.indexOf(k) !== -1) out.push(k);
  for (const k of keys) if (out.indexOf(k) === -1) out.push(k);
  return out;
}
function candidateTagFieldKeys(fields) {
  const allowed = ['title', 'artists', 'artist', 'album', 'album_artist', 'year', 'genre', 'track_number', 'disc_number'];
  return orderedCandidateKeys(fields).filter(function (k) { return allowed.indexOf(k) !== -1; });
}

function coverPlaceholder(text) {
  return h('div', { class: 'cover-placeholder' }, svgIcon('image', 'icon icon-lg'), h('span', { text: text || '无可用封面' }));
}

/* ------------------------------------------------------------------ track view */

function buildTrackStatusWrap(rt) {
  const model = currentTrackStatus(rt);
  const statusEl = h('div', { id: 'trackWriteStatus', class: 'write-status', hidden: true });
  applyWriteStatusModel(statusEl, model);
  return h('div', { id: 'trackStatusWrap', class: 'section-gap', hidden: !model }, statusEl);
}

function buildTagPanel(rt, data, tagMap) {
  const panel = h('article', { class: 'panel' });
  panel.appendChild(panelHead('Tags', '标签', '当前值、来源与最近修改；编辑只提交改动字段，由 worker 写入并回读验证', null));

  const tags = asArray(data.tags).filter(isObj);
  if (!tags.length) {
    panel.appendChild(inlineEmpty('该曲目暂无标签值。'));
  } else {
    const table = h('table', { class: 'data tag-table' });
    table.appendChild(h('thead', null, h('tr', null,
      h('th', { scope: 'col', text: '字段' }),
      h('th', { scope: 'col', text: '值' }),
      h('th', { scope: 'col', text: '来源' }),
      h('th', { scope: 'col', text: '最后修改' }))));
    const tbody = h('tbody');
    for (const t of tags) {
      const value = typeof t.value === 'string' ? t.value : String(t.value === null || t.value === undefined ? '' : t.value);
      tbody.appendChild(h('tr', null,
        h('td', { text: tagFieldLabel(t.field) }),
        h('td', null, h('span', { class: 'value-chip', text: value === '' ? '（空）' : value })),
        h('td', { text: tagSourceLabel(t.source) }),
        h('td', null, fullTime(numOrNull(t.updated_ns)))));
    }
    table.appendChild(tbody);
    panel.appendChild(h('div', { class: 'table-scroll' }, table));
  }

  panel.appendChild(h('h3', { class: 'section-sub', text: '编辑标签' }));
  const form = h('form', { class: 'tag-form', id: 'tagForm', novalidate: true, 'aria-label': '编辑标签并写入' });
  const grid = h('div', { class: 'form-grid' });
  rt.forms = { tag: {}, lyrics: str(isObj(data.lyrics) ? data.lyrics.text : '') };

  for (const f of EDIT_FIELDS) {
    const values = f.key === 'artists' ? stringTagValues(tagMap, ['artist', 'artists']) : stringTagValues(tagMap, f.tagFields);
    const fieldBox = h('div', { class: 'form-field' + (f.multiline ? ' is-wide' : '') });
    if (!f.multiline && values.length > 1) {
      fieldBox.classList.add('is-locked');
      fieldBox.appendChild(h('span', { class: 'form-label', text: f.label }));
      const chips = h('div', { class: 'tag-values' });
      for (const v of values) chips.appendChild(h('span', { class: 'value-chip', text: v === '' ? '（空）' : v }));
      fieldBox.appendChild(chips);
      fieldBox.appendChild(h('p', { class: 'field-note', text: '当前字段有多个值；M1 标签编辑接口只接受单值，此字段暂不在此修改，避免覆盖其他值。' }));
      grid.appendChild(fieldBox);
      continue;
    }
    const inputId = 'tag-' + f.key;
    fieldBox.appendChild(h('label', { class: 'form-label', for: inputId, text: f.multiline ? '艺人（每行一个）' : f.label }));
    let input;
    if (f.multiline) {
      const initialText = normalizeArtistText(values.join('\n'));
      input = h('textarea', {
        class: 'input', id: inputId, rows: '2', disabled: !isWritable(),
        'data-tag-field': f.key, spellcheck: 'false'
      }, initialText);
      rt.forms.tag[f.key] = { type: 'artists', initial: initialText };
      fieldBox.appendChild(input);
      fieldBox.appendChild(h('p', { class: 'field-note', text: '每行一个艺人，保存时提交数组；留空会提交空字符串。' }));
    } else {
      const initial = values.length ? values[0] : '';
      input = h('input', {
        class: 'input', id: inputId, type: 'text', value: initial, disabled: !isWritable(),
        'data-tag-field': f.key, autocomplete: 'off', spellcheck: 'false'
      });
      rt.forms.tag[f.key] = { type: 'scalar', initial };
      fieldBox.appendChild(input);
    }
    grid.appendChild(fieldBox);
  }
  form.appendChild(grid);

  const errorBox = h('p', { class: 'form-error', id: 'tagError', role: 'alert', hidden: true });
  form.appendChild(errorBox);
  const actions = h('div', { class: 'form-actions' });
  const trackMeta = isObj(rt.data.track) ? rt.data.track : {};
  const trackAlreadyRejected = trackMeta.auto_suppressed === true || str(trackMeta.state) === 'blacklisted' || str(trackMeta.state_reason) === 'candidate_rejected' || str(trackMeta.state_reason) === 'track_rejected';
  const fromReview = !!(state.route && state.route.name === 'track' && state.route.query && state.route.query.get('from') === 'review');
  const showReject = fromReview && !trackAlreadyRejected;
  const rejectTrackBtn = h('button', {
    class: 'btn-ghost btn-reject', type: 'button', 'data-focus-key': 'tag-reject',
    disabled: !isWritable() || trackAlreadyRejected || trackJobRunning(rt),
    title: trackAlreadyRejected ? '该曲已驳回，自动刮削已停止' : '驳回当前自动刮削结果并停止后续自动刮削；已写入字段需另行撤销'
  }, trackAlreadyRejected ? '已驳回' : '驳回');
  rejectTrackBtn.addEventListener('click', function () {
    if (!isWritable()) {
      setInlineError(errorBox, '只读模式：服务端报告 writable=false，不能驳回曲目。');
      return;
    }
    if (trackJobRunning(rt)) {
      setInlineError(errorBox, '已有写入或审核任务进行中；请等它结束或刷新状态后再驳回。');
      return;
    }
    clearInlineError(errorBox);
    const baselineIds = snapshotHistoryIds(rt);
    setButtonBusy(rejectTrackBtn, true, '正在入队…');
    beginTrackAction(
      rt,
      '/api/tracks/' + encodeURIComponent(rt.id) + '/reject',
      { body: { reason: '' } },
      { kind: 'track_reject', candidateId: null },
      baselineIds
    ).then(function () {
      announce('曲目驳回已入队，等待 worker 停止后续自动刮削。');
    }).catch(function (err) {
      if (err && err.name === 'AbortError') return;
      if (handleFailure(err)) return;
      showInlineError(errorBox, err, rt);
    }).finally(function () {
      if (rejectTrackBtn.isConnected) setButtonBusy(rejectTrackBtn, false);
    });
  });
  if (showReject) actions.appendChild(rejectTrackBtn);
  const saveBtn = h('button', {
    class: 'btn-primary', type: 'submit', 'data-focus-key': 'tag-save',
    disabled: !isWritable(),
    title: isWritable() ? '保存并写入（提交改动字段）' : '服务端报告只读，不能写入'
  }, '保存并写入');
  actions.appendChild(saveBtn);
  actions.appendChild(h('span', { class: 'field-note', text: '保存即入队；页面不直接写文件。服务端会校验 file_sig，过期返回 409 file_changed。' }));
  form.appendChild(actions);

  async function submitTag(allowExternal) {
    if (!isWritable()) {
      setInlineError(errorBox, '只读模式：服务端报告 writable=false，不能保存标签。');
      return;
    }
    if (trackJobRunning(rt)) {
      setInlineError(errorBox, '已有写入任务进行中；请等它结束或刷新状态后再保存。');
      return;
    }
    clearInlineError(errorBox);
    const fields = {};
    for (const [key, entry] of Object.entries(rt.forms.tag)) {
      const input = document.getElementById('tag-' + key);
      if (!input) continue;
      if (entry.type === 'artists') {
        const curNorm = normalizeArtistText(input.value);
        if (curNorm !== entry.initial) {
          const lines = curNorm ? curNorm.split('\n') : [];
          fields.artists = lines.length ? lines : '';
        }
      } else if (input.value !== entry.initial) {
        fields[key] = input.value;
      }
    }
    if (!Object.keys(fields).length) {
      setInlineError(errorBox, '没有可保存的修改。');
      return;
    }
    const track = isObj(rt.data.track) ? rt.data.track : {};
    if (!str(track.file_sig)) {
      setInlineError(errorBox, '服务端未返回 file_sig，无法提交写入。请重新载入曲目。');
      return;
    }
    const baselineIds = snapshotHistoryIds(rt);
    const body = { file_sig: track.file_sig, fields };
    if (allowExternal) body.allow_external_change = true;
    setButtonBusy(saveBtn, true, '正在入队…');
    try {
      await beginTrackAction(
        rt,
        '/api/tracks/' + encodeURIComponent(rt.id) + '/edit',
        { body },
        { kind: 'edit', candidateId: null },
        baselineIds
      );
      for (const [key, entry] of Object.entries(rt.forms.tag)) {
        const input = document.getElementById('tag-' + key);
        if (!input) continue;
        entry.initial = entry.type === 'artists' ? normalizeArtistText(input.value) : input.value;
      }
      announce('标签保存已入队，等待 worker 写入与验证。');
    } catch (err) {
      if (err && err.name === 'AbortError') return;
      if (!allowExternal && isFileChangedError(err)) {
        if (window.confirm('文件已被外部修改。是否确认继续写入（会覆盖外部对当前字段的修改）？')) {
          return submitTag(true);
        }
      }
      if (handleFailure(err)) return;
      showInlineError(errorBox, err, rt);
    } finally {
      if (saveBtn.isConnected) setButtonBusy(saveBtn, false);
    }
  }
  form.addEventListener('submit', function (ev) {
    ev.preventDefault();
    submitTag(false);
  });
  panel.appendChild(form);
  return panel;
}

function buildLyricsPanel(rt, data, prefs) {
  const pref = prefs || trackPrefsForPage();
  const lyrics = isObj(data.lyrics) ? data.lyrics : {};
  const panel = h('article', { class: 'panel lyrics-panel' });
  panel.appendChild(panelHead('Lyrics', '歌词', '显示当前实际生效来源与时间轴状态；自动刮削优先嵌入音频标签；手动“保存”嵌入，“另存”写同名 .lrc', null));
  const meta = h('div', { class: 'lyrics-meta' });
  if (lyrics.state) meta.appendChild(h('span', { class: 'chip', text: 'state=' + lyrics.state }));
  if (lyrics.effective) meta.appendChild(h('span', { class: 'chip', text: '生效=' + lyrics.effective }));
  if (typeof lyrics.has_timeline === 'boolean') meta.appendChild(h('span', { class: 'chip' + (lyrics.has_timeline ? '' : ' is-warn'), text: lyrics.has_timeline ? '含时间轴' : '无时间轴' }));
  if (typeof lyrics.embedded === 'boolean') meta.appendChild(h('span', { class: 'chip', text: '内嵌：' + (lyrics.embedded ? '有' : '无') }));
  if (typeof lyrics.external === 'boolean') meta.appendChild(h('span', { class: 'chip', text: '外部 .lrc：' + (lyrics.external ? '有' : '无') }));
  panel.appendChild(meta);
  if (str(lyrics.note)) panel.appendChild(h('p', { class: 'subhead-note', text: lyrics.note }));

  const form = h('form', { id: 'lyricsForm', novalidate: true });
  const label = h('label', { class: 'form-label', for: 'lyricsText', text: 'LRC 文本（含时间轴）' });
  form.appendChild(label);
  const initialText = typeof lyrics.text === 'string' ? lyrics.text : '';
  const textarea = h('textarea', {
    class: 'input', id: 'lyricsText', rows: pref.lyrics_size === 'sm' ? '6' : (pref.lyrics_size === 'lg' ? '18' : '12'), spellcheck: 'false',
    'aria-describedby': 'lyricsHelp', readonly: !isWritable()
  }, initialText);
  form.appendChild(textarea);
  form.appendChild(h('p', { class: 'field-note', id: 'lyricsHelp', text: '只接受 UTF-8、非空且至少一行时间轴的 LRC；纯文本会被服务端拒绝（lyrics_no_timeline），不会存成假 LRC。保存前请确认格式。' }));
  const errorBox = h('p', { class: 'form-error', id: 'lyricsError', role: 'alert', hidden: true });
  form.appendChild(errorBox);
  const actions = h('div', { class: 'form-actions' });
  const saveBtn = h('button', {
    class: 'btn-primary', type: 'submit', 'data-focus-key': 'lyrics-save',
    disabled: !isWritable(),
    title: isWritable() ? '保存到音频内部标签（嵌入歌词）' : '服务端报告只读，不能写入'
  }, '保存');
  const saveAsBtn = h('button', {
    class: 'btn-ghost', type: 'button', 'data-focus-key': 'lyrics-save-as',
    disabled: !isWritable(),
    title: isWritable() ? '另存为同名 .lrc 外部文件' : '服务端报告只读，不能写入'
  }, '另存');
  actions.appendChild(saveBtn);
  actions.appendChild(saveAsBtn);
  actions.appendChild(h('span', { class: 'field-note', text: '保存 = 嵌入音频标签；另存 = 写同名 .lrc。均需等待 worker 写入与验证。' }));
  form.appendChild(actions);

  rt.forms.lyrics = initialText;
  async function submitLyrics(target, btn, allowExternal) {
    if (!isWritable()) { setInlineError(errorBox, '只读模式：服务端报告 writable=false，不能保存歌词。'); return; }
    if (trackJobRunning(rt)) { setInlineError(errorBox, '已有写入任务进行中；请等它结束后再保存。'); return; }
    clearInlineError(errorBox);
    const track = isObj(rt.data.track) ? rt.data.track : {};
    if (!str(track.file_sig)) { setInlineError(errorBox, '服务端未返回 file_sig，无法提交写入。请重新载入曲目。'); return; }
    const lrc = textarea.value;
    const baselineIds = snapshotHistoryIds(rt);
    const body = { file_sig: track.file_sig, lrc, target };
    if (allowExternal) body.allow_external_change = true;
    setButtonBusy(btn, true, '正在入队…');
    try {
      await beginTrackAction(
        rt,
        '/api/tracks/' + encodeURIComponent(rt.id) + '/lyrics',
        { body },
        { kind: 'lyrics', candidateId: null },
        baselineIds
      );
      rt.forms.lyrics = textarea.value;
      announce(target === 'embedded' ? '歌词保存已入队，将嵌入音频标签。' : '歌词另存已入队，将写入同名 .lrc。');
    } catch (err) {
      if (err && err.name === 'AbortError') return;
      if (!allowExternal && isFileChangedError(err)) {
        if (window.confirm('文件已被外部修改。是否确认继续写入（会覆盖外部对当前文件的修改）？')) {
          return submitLyrics(target, btn, true);
        }
      }
      if (handleFailure(err)) return;
      showInlineError(errorBox, err, rt);
    } finally {
      if (btn.isConnected) setButtonBusy(btn, false);
    }
  }
  form.addEventListener('submit', function (ev) {
    ev.preventDefault();
    submitLyrics('embedded', saveBtn, false);
  });
  saveAsBtn.addEventListener('click', function () { submitLyrics('sidecar', saveAsBtn, false); });
  panel.appendChild(form);
  return panel;
}

function buildCoverPanel(rt, data, prefs) {
  const pref = prefs || trackPrefsForPage();
  const cover = isObj(data.cover) ? data.cover : {};
  const panel = h('article', { class: 'panel' });
  panel.appendChild(panelHead('Cover', '封面', '外部 cover.* 优先于内嵌；自动刮削优先嵌入音频标签；手动“保存”嵌入，“另存”写专辑目录 cover.*', null));
  const frame = h('div', { class: 'cover-frame cover-size-' + pref.cover_size });
  const safeUrl = safeApiMediaUrl(cover.url);
  if (safeUrl && cover.state !== 'missing') {
    const img = h('img', { src: safeUrl, alt: '曲目封面', decoding: 'async' });
    img.addEventListener('error', function () {
      clearNode(frame);
      frame.appendChild(coverPlaceholder('封面读取失败或无封面'));
    });
    frame.appendChild(img);
  } else {
    frame.appendChild(coverPlaceholder(cover.state === 'missing' ? '服务端报告没有封面' : '无可用封面'));
  }
  panel.appendChild(frame);

  const meta = h('div', { class: 'lyrics-meta', style: { marginTop: '10px' } });
  if (cover.state) meta.appendChild(h('span', { class: 'chip', text: 'state=' + cover.state }));
  if (cover.effective) meta.appendChild(h('span', { class: 'chip', text: '生效=' + cover.effective }));
  if (typeof cover.embedded === 'boolean') meta.appendChild(h('span', { class: 'chip', text: '内嵌：' + (cover.embedded ? '有' : '无') }));
  if (typeof cover.external === 'boolean') meta.appendChild(h('span', { class: 'chip', text: '外部 cover.*：' + (cover.external ? '有' : '无') }));
  panel.appendChild(meta);
  if (str(cover.note)) panel.appendChild(h('p', { class: 'cover-note', text: cover.note }));
  panel.appendChild(h('p', { class: 'cover-note', text: '预览只通过带会话的 /api/tracks/{id}/cover 接口读取；不暴露绝对路径。' }));

  const form = h('form', { id: 'coverForm', novalidate: true });
  form.appendChild(h('label', { class: 'form-label', for: 'coverFile', text: '上传 / 替换封面' }));
  const fileInput = h('input', {
    class: 'input', id: 'coverFile', name: 'cover', type: 'file',
    accept: 'image/jpeg,image/png,image/webp', disabled: !isWritable()
  });
  form.appendChild(fileInput);
  form.appendChild(h('p', { class: 'field-note', text: '仅 JPEG / PNG / WebP，最大 10 MB。服务端检查魔数；SVG/HTML 会被拒绝。上传先存数据目录，写入曲库由 worker 完成并验证。' }));
  const errorBox = h('p', { class: 'form-error', id: 'coverError', role: 'alert', hidden: true });
  form.appendChild(errorBox);
  const actions = h('div', { class: 'form-actions' });
  const saveBtn = h('button', {
    class: 'btn-primary', type: 'submit', 'data-focus-key': 'cover-save',
    disabled: !isWritable(),
    title: isWritable() ? '上传并保存到音频内部标签（嵌入封面）' : '服务端报告只读，不能写入'
  }, '保存');
  const saveAsBtn = h('button', {
    class: 'btn-ghost', type: 'button', 'data-focus-key': 'cover-save-as',
    disabled: !isWritable(),
    title: isWritable() ? '上传并另存为专辑目录 cover.* 外部文件' : '服务端报告只读，不能写入'
  }, '另存');
  actions.appendChild(saveBtn);
  actions.appendChild(saveAsBtn);
  actions.appendChild(h('span', { class: 'field-note', text: '保存 = 嵌入音频标签；另存 = 写专辑目录 cover.*。均需等待 worker 写入与验证。' }));
  form.appendChild(actions);

  async function submitCover(target, btn, allowExternal) {
    if (!isWritable()) { setInlineError(errorBox, '只读模式：服务端报告 writable=false，不能写入封面。'); return; }
    if (trackJobRunning(rt)) { setInlineError(errorBox, '已有写入任务进行中；请等它结束后再上传。'); return; }
    clearInlineError(errorBox);
    const file = fileInput.files && fileInput.files[0];
    if (!file) { setInlineError(errorBox, '请先选择封面文件。'); return; }
    if (file.size > 10 * 1024 * 1024) { setInlineError(errorBox, '文件超过 10 MB，服务端上限为 10 MB。'); return; }
    if (file.type && ['image/jpeg', 'image/png', 'image/webp'].indexOf(file.type) === -1) {
      setInlineError(errorBox, '仅支持 JPEG / PNG / WebP；当前文件类型：' + file.type + '。');
      return;
    }
    const track = isObj(rt.data.track) ? rt.data.track : {};
    const formData = new FormData();
    formData.append('cover', file, file.name);
    if (str(track.file_sig)) formData.append('file_sig', track.file_sig);
    formData.append('target', target);
    if (allowExternal) formData.append('allow_external_change', 'true');
    const baselineIds = snapshotHistoryIds(rt);
    setButtonBusy(btn, true, '正在上传…');
    try {
      await beginTrackAction(
        rt,
        '/api/tracks/' + encodeURIComponent(rt.id) + '/cover',
        { form: formData },
        { kind: 'cover', candidateId: null },
        baselineIds
      );
      fileInput.value = '';
      announce(target === 'embedded' ? '封面保存已入队，将嵌入音频标签。' : '封面另存已入队，将写入专辑目录 cover.*。');
    } catch (err) {
      if (err && err.name === 'AbortError') return;
      if (!allowExternal && isFileChangedError(err)) {
        if (window.confirm('文件已被外部修改。是否确认继续写入（会覆盖外部对当前文件的修改）？')) {
          return submitCover(target, btn, true);
        }
      }
      if (handleFailure(err)) return;
      showInlineError(errorBox, err, rt);
    } finally {
      if (btn.isConnected) setButtonBusy(btn, false);
    }
  }
  form.addEventListener('submit', function (ev) {
    ev.preventDefault();
    submitCover('embedded', saveBtn, false);
  });
  saveAsBtn.addEventListener('click', function () { submitCover('sidecar', saveAsBtn, false); });
  panel.appendChild(form);
  return panel;
}

/* ------------------------- track panels: candidates, history, file info */

function setInlineError(el, message, extraNode) {
  if (!el) return;
  clearNode(el);
  el.hidden = false;
  el.appendChild(document.createTextNode(String(message || '')));
  if (extraNode) {
    el.appendChild(document.createTextNode(' '));
    el.appendChild(extraNode);
  }
}
function clearInlineError(el) {
  if (!el) return;
  clearNode(el);
  el.hidden = true;
}
function showInlineError(el, err, rt) {
  const msg = err && err.message ? err.message : String(err);
  let extra = null;
  if (err instanceof ApiError && err.code === 'file_changed' && rt) {
    extra = h('button', { class: 'btn-ghost btn-sm', type: 'button' }, '重新载入曲目');
    extra.addEventListener('click', function () { reloadTrack(rt, null); });
  }
  setInlineError(el, msg, extra);
}
function setCandidateStatus(el, text, tone) {
  if (!el) return;
  el.hidden = !text;
  el.textContent = text || '';
  el.className = 'candidate-status' + (tone === 'danger' ? ' is-danger' : tone === 'ok' ? ' is-ok' : '');
}
function actionLabel(action) {
  const map = { tag: '标签', lyrics: '歌词', cover: '封面', undo: '撤销' };
  return map[action] || (action ? String(action) : '—');
}

function candidateCoverUrl(fields) {
  if (!isObj(fields)) return '';
  let raw = fields.cover_url;
  if (Array.isArray(raw)) raw = raw[0];
  return safeExternalUrl(typeof raw === 'string' ? raw : '');
}
function candidateCoverFigure(url, label) {
  const fig = h('figure', { class: 'candidate-cover' });
  if (url) {
    const img = h('img', {
      src: url, alt: label + '缩略图', loading: 'lazy', decoding: 'async',
      referrerpolicy: 'no-referrer'
    });
    img.addEventListener('error', function () {
      img.replaceWith(h('span', { class: 'candidate-cover-missing', text: '加载失败' }));
    });
    fig.appendChild(img);
  } else {
    fig.appendChild(h('span', { class: 'candidate-cover-missing', text: '无封面' }));
  }
  fig.appendChild(h('figcaption', { text: label }));
  return fig;
}

function buildCandidateCard(rt, candidate, tagMap, ordinal, sourceOrdinal) {
  const writable = isWritable();
  const fields = isObj(candidate.fields) ? candidate.fields : {};
  const kind = str(candidate.kind);
  const fieldKeys = kind === 'tags' ? candidateTagFieldKeys(fields) : [];
  const hardGates = candidate.hard_gates === true;
  const cid = candidate.id;
  const cidMissing = cid === undefined || cid === null;
  const cardId = cidMissing ? 'ord' + ordinal : String(cid);

  const card = h('div', { class: 'candidate', 'data-candidate-id': cidMissing ? null : String(cid) });
  const titleBox = h('div');
  const providerName = str(candidate.provider);
  const titleText = providerName && sourceOrdinal
    ? '候选 ' + providerName + '#' + sourceOrdinal
    : '候选 #' + (cidMissing ? '?' : cid);
  const title = h('h3', {
    class: 'candidate-title',
    title: cidMissing ? null : '数据库候选 ID ' + cid
  }, titleText);
  if (str(candidate.kind)) title.appendChild(h('span', { class: 'chip', text: candidate.kind }));
  titleBox.appendChild(title);

  const meta = h('div', { class: 'candidate-meta' });
  const score = numOrNull(candidate.score);
  if (score !== null) meta.appendChild(h('span', null, '分数 ', h('strong', { text: String(score) })));
  if (candidate.hard_gates === true) meta.appendChild(roundChip('硬门槛通过', 'ok', 'check'));
  else if (candidate.hard_gates === false) meta.appendChild(roundChip('硬门槛未通过', 'warn'));
  if (numOrNull(candidate.created_ns) !== null) meta.appendChild(h('span', null, '创建 ', fullTime(numOrNull(candidate.created_ns))));
  if (str(candidate.rule_sha)) meta.appendChild(h('span', null, '规则 ', hashChip(candidate.rule_sha)));
  if (str(candidate.provider_id)) meta.appendChild(h('span', { text: '平台 ID ' + candidate.provider_id }));
  const extUrl = safeExternalUrl(candidate.provider_url);
  if (extUrl) {
    meta.appendChild(h('a', { class: 'text-link', href: extUrl, target: '_blank', rel: 'noopener noreferrer' },
      '查看来源', svgIcon('external', 'icon icon-sm')));
  }
  titleBox.appendChild(meta);

  const details = isObj(candidate.details) ? candidate.details : {};
  if (kind === 'tags' && isObj(details.score_parts)) {
    const parts = h('div', { class: 'candidate-meta', style: { marginTop: '6px' } });
    let count = 0;
    for (const [k, v] of Object.entries(details.score_parts)) {
      if (count >= 12) break;
      parts.appendChild(h('span', null, k + ' ', h('strong', { text: formatGenericValue(v) })));
      count++;
    }
    if (count) titleBox.appendChild(parts);
  }
  if (candidate.rejected === true) title.appendChild(h('span', { class: 'chip is-warn', text: '已拒绝' }));
  const reasons = asArray(candidate.reasons).filter(function (r) { return typeof r === 'string' && r; });
  if (!reasons.length) {
    const detailReasons = asArray(details.reasons).filter(function (r) { return typeof r === 'string' && r; });
    if (detailReasons.length) {
      const list = h('ul', { class: 'candidate-reasons' });
      for (const r of detailReasons) list.appendChild(h('li', { text: r }));
      titleBox.appendChild(list);
    }
  } else {
    const list = h('ul', { class: 'candidate-reasons' });
    for (const r of reasons) list.appendChild(h('li', { text: r }));
    titleBox.appendChild(list);
  }
  if (candidate.rejected === true) {
    titleBox.appendChild(h('p', {
      class: 'subhead-note', style: { marginTop: '8px' },
      text: '此候选此前已被拒绝' + (str(candidate.reject_reason) ? '：' + candidate.reject_reason : '') + '。拒绝后该曲不再进入自动刮削；仍可手动检索或按需人工接受，worker 会重新校验硬门槛。'
    }));
  }
  if (candidate.hard_gates === false) {
    titleBox.appendChild(h('p', { class: 'subhead-note', style: { marginTop: '8px' }, text: kind === 'tags' ? '硬门槛未通过：不能“全部接受”；逐字段接受仍会由 worker 在应用前重新校验。' : '硬门槛未通过；接受该候选仍会由 worker 在应用前重新校验。' }));
  }
  card.appendChild(titleBox);

  const coverInfo = isObj(rt.data) && isObj(rt.data.cover) ? rt.data.cover : {};
  const localCover = coverInfo.state === 'missing' ? '' : safeApiMediaUrl(str(coverInfo.url));
  const candidateCover = candidateCoverUrl(fields);
  if (kind === 'cover' && (localCover || candidateCover)) {
    card.appendChild(h('div', { class: 'candidate-covers' },
      candidateCoverFigure(localCover, '本地封面'),
      candidateCoverFigure(candidateCover, '候选封面')));
  }

  if (kind === 'lyrics') {
    const preview = isObj(details.preview) ? details.preview : null;
    if (preview && typeof preview.lrc === 'string' && preview.lrc.trim()) {
      card.appendChild(h('pre', { class: 'candidate-lyrics-preview', text: preview.lrc }));
      if (preview.timeline !== true) {
        card.appendChild(h('p', { class: 'subhead-note', text: '当前歌词没有时间轴，不能作为 LRC 写入。' }));
      }
    } else if (preview && preview.error) {
      card.appendChild(h('p', { class: 'subhead-note', text: '歌词预览失败：' + str(preview.error) }));
    } else {
      card.appendChild(h('p', { class: 'subhead-note', text: '尚未取回歌词正文；点“刮削歌词”后显示。' }));
    }
  }

  const checkboxes = [];
  if (fieldKeys.length) {
    const table = h('table', { class: 'diff-table' });
    table.appendChild(h('thead', null, h('tr', null,
      h('th', { scope: 'col', text: '字段' }),
      h('th', { scope: 'col', text: '本地值' }),
      h('th', { scope: 'col', text: '候选值' }),
      h('th', { scope: 'col', class: 'accept-col', text: '接受' }))));
    const tbody = h('tbody');
    fieldKeys.forEach(function (key, index) {
      const localValues = candidateLocalValues(tagMap, key);
      const localText = localValues.length ? localValues.join(' / ') : '—';
      const candidateText = formatGenericValue(fields[key]);
      const fieldLabel = tagFieldLabel(key);
      const cbId = 'cand-' + cardId + '-' + index;
      const cb = h('input', {
        type: 'checkbox', class: 'accept-check', id: cbId,
        'data-candidate-field': key, 'aria-label': '接受字段 ' + fieldLabel
      });
      checkboxes.push({ field: key, input: cb });
      tbody.appendChild(h('tr', null,
        h('td', { class: 'diff-field', text: fieldLabel }),
        h('td', { class: 'diff-old', text: localText }),
        h('td', { class: 'diff-new', text: candidateText }),
        h('td', { class: 'accept-col' }, cb)));
    });
    table.appendChild(tbody);
    card.appendChild(h('div', { class: 'diff-scroll' }, table));
  } else if (kind === 'tags') {
    card.appendChild(h('p', { class: 'empty-inline', text: '该候选未包含可比较字段；只能拒绝。' }));
  }

  const actions = h('div', { class: 'candidate-actions' });
  let acceptSelectedBtn = null;
  let acceptAllBtn = null;
  if (fieldKeys.length) {
    acceptSelectedBtn = h('button', {
      class: 'btn-primary btn-sm', type: 'button', disabled: true,
      'data-focus-key': 'cand-accept-selected-' + cardId,
      title: writable ? '接受所选字段' : '服务端报告只读，不能提交候选'
    }, '接受所选');
    acceptAllBtn = h('button', {
      class: 'btn-ghost btn-sm', type: 'button',
      'data-focus-key': 'cand-accept-all-' + cardId,
      disabled: !writable || !hardGates || cidMissing,
      title: !hardGates ? '硬门槛未通过，不能全部接受' : (writable ? '接受候选全部字段' : '服务端报告只读，不能提交候选')
    }, '全部接受');
    actions.appendChild(acceptSelectedBtn);
    actions.appendChild(acceptAllBtn);
  }
  let acceptMediaBtn = null;
  let acceptMediaAsBtn = null;
  if (kind === 'cover' || kind === 'lyrics') {
    acceptMediaBtn = h('button', {
      class: 'btn-primary btn-sm', type: 'button',
      'data-focus-key': 'cand-accept-media-' + cardId,
      disabled: !writable || cidMissing,
      title: writable ? '保存该' + (kind === 'cover' ? '封面' : '歌词') + '候选到音频内部标签' : '服务端报告只读，不能提交候选'
    }, '保存');
    acceptMediaBtn.addEventListener('click', function () { doAccept([kind], acceptMediaBtn, 'embedded'); });
    acceptMediaAsBtn = h('button', {
      class: 'btn-ghost btn-sm', type: 'button',
      'data-focus-key': 'cand-accept-media-as-' + cardId,
      disabled: !writable || cidMissing,
      title: writable ? '另存该' + (kind === 'cover' ? '封面' : '歌词') + '候选为外部文件' : '服务端报告只读，不能提交候选'
    }, '另存');
    acceptMediaAsBtn.addEventListener('click', function () { doAccept([kind], acceptMediaAsBtn, 'sidecar'); });
    actions.appendChild(acceptMediaBtn);
    actions.appendChild(acceptMediaAsBtn);
  }
  const reasonInput = h('input', {
    class: 'input reject-reason', type: 'text', placeholder: '拒绝原因（可选）',
    'aria-label': '拒绝原因（可选）'
  });
  const alreadyRejected = candidate.rejected === true;
  const rejectBtn = h('button', {
    class: 'btn-ghost btn-sm', type: 'button',
    'data-focus-key': 'cand-reject-' + cardId,
    disabled: !writable || cidMissing || alreadyRejected,
    title: alreadyRejected ? '此候选已拒绝，无需重复拒绝' : (writable ? '拒绝该候选（不写音频）' : '服务端报告只读，不能提交候选')
  }, alreadyRejected ? '已拒绝' : '拒绝');
  actions.appendChild(reasonInput);
  actions.appendChild(rejectBtn);
  card.appendChild(actions);

  const statusEl = h('p', { class: 'candidate-status', role: 'status', hidden: true });
  card.appendChild(statusEl);
  if (cidMissing) { setCandidateStatus(statusEl, '候选缺少 id，无法提交接受或拒绝。', 'danger'); }

  function syncButtons() {
    const selectedCount = checkboxes.filter(function (c) { return c.input.checked; }).length;
    if (acceptSelectedBtn) {
      acceptSelectedBtn.disabled = !writable || cidMissing || selectedCount === 0;
      acceptSelectedBtn.textContent = selectedCount ? '接受所选（' + selectedCount + '）' : '接受所选';
    }
    if (acceptAllBtn) acceptAllBtn.disabled = !writable || cidMissing || !hardGates || fieldKeys.length === 0;
    if (acceptMediaBtn) acceptMediaBtn.disabled = !writable || cidMissing;
    if (acceptMediaAsBtn) acceptMediaAsBtn.disabled = !writable || cidMissing;
    rejectBtn.disabled = !writable || cidMissing || alreadyRejected;
  }
  checkboxes.forEach(function (c) { c.input.addEventListener('change', syncButtons); });
  syncButtons();

  function guardStatus() {
    if (cidMissing) { setCandidateStatus(statusEl, '候选缺少 id，无法提交。', 'danger'); return false; }
    if (!writable) { setCandidateStatus(statusEl, '只读模式：服务端报告 writable=false，不能提交候选。', 'danger'); return false; }
    if (trackJobRunning(rt)) { setCandidateStatus(statusEl, '已有写入任务进行中；请等待当前任务结束。', 'danger'); return false; }
    return true;
  }

  async function doAccept(list, sourceBtn, target) {
    if (!guardStatus()) return;
    if (!list.length) { setCandidateStatus(statusEl, '请先选择要接受的字段。', 'danger'); return; }
    const baselineIds = snapshotHistoryIds(rt);
    if (sourceBtn) { sourceBtn.disabled = true; sourceBtn.setAttribute('aria-busy', 'true'); }
    setCandidateStatus(statusEl, '正在入队…', '');
    try {
      const payload = { candidate_id: cid, accept: list };
      if (target) payload.target = target;
      const job = await beginTrackAction(
        rt,
        '/api/tracks/' + encodeURIComponent(rt.id) + '/decision',
        { body: payload },
        { kind: 'accept', candidateId: cid },
        baselineIds
      );
      for (const c of checkboxes) c.input.checked = false;
      reasonInput.value = '';
      setCandidateStatus(statusEl, '已入队（job #' + job.id + '，state=' + job.state + '）' +
        (job.workerStarted === false ? '；worker 未自动启动' : '') + '。等待 worker 写入与验证，页面顶部显示结果。', '');
      announce('候选接受已入队，等待验证。');
    } catch (err) {
      if (err && err.name === 'AbortError') return;
      if (handleFailure(err)) return;
      setCandidateStatus(statusEl, err && err.message ? err.message : String(err), 'danger');
    } finally {
      if (sourceBtn) sourceBtn.removeAttribute('aria-busy');
      syncButtons();
    }
  }
  async function doReject() {
    if (!guardStatus()) return;
    const baselineIds = snapshotHistoryIds(rt);
    rejectBtn.disabled = true;
    rejectBtn.setAttribute('aria-busy', 'true');
    setCandidateStatus(statusEl, '正在入队…', '');
    try {
      const payload = { candidate_id: cid, reject: true };
      const why = reasonInput.value.trim();
      if (why) payload.reason = why;
      const job = await beginTrackAction(
        rt,
        '/api/tracks/' + encodeURIComponent(rt.id) + '/decision',
        { body: payload },
        { kind: 'reject', candidateId: cid },
        baselineIds
      );
      for (const c of checkboxes) c.input.checked = false;
      reasonInput.value = '';
      setCandidateStatus(statusEl, '已入队（拒绝，job #' + job.id + '，state=' + job.state + '）' +
        (job.workerStarted === false ? '；worker 未自动启动' : '') + '。此操作不写音频文件。', '');
      announce('候选拒绝已入队。');
    } catch (err) {
      if (err && err.name === 'AbortError') return;
      if (handleFailure(err)) return;
      setCandidateStatus(statusEl, err && err.message ? err.message : String(err), 'danger');
    } finally {
      rejectBtn.removeAttribute('aria-busy');
      syncButtons();
    }
  }

  if (acceptSelectedBtn) {
    acceptSelectedBtn.addEventListener('click', function () {
      const selected = checkboxes.filter(function (c) { return c.input.checked; }).map(function (c) { return c.field; });
      doAccept(selected, acceptSelectedBtn);
    });
  }
  if (acceptAllBtn) {
    acceptAllBtn.addEventListener('click', function () {
      if (!hardGates) { setCandidateStatus(statusEl, '硬门槛未通过，不能全部接受。', 'danger'); return; }
      doAccept(fieldKeys.slice(), acceptAllBtn);
    });
  }
  rejectBtn.addEventListener('click', doReject);
  return card;
}

function candidateDisplayOrder(cands, ordinals) {
  const first = new Map();
  cands.forEach(function (candidate, index) {
    const key = str(candidate.kind) + '\u001f' + str(candidate.provider);
    if (!first.has(key)) first.set(key, index);
  });
  return cands.slice().sort(function (a, b) {
    const ka = str(a.kind) + '\u001f' + str(a.provider);
    const kb = str(b.kind) + '\u001f' + str(b.provider);
    if (ka !== kb) return first.get(ka) - first.get(kb);
    return (ordinals.get(a) || 0) - (ordinals.get(b) || 0);
  });
}

function candidateGroupOrdinals(cands) {
  const groups = new Map();
  cands.forEach(function (candidate, index) {
    const key = str(candidate.kind) + '\u001f' + str(candidate.provider);
    if (!groups.has(key)) groups.set(key, []);
    groups.get(key).push({ candidate: candidate, index: index });
  });
  const out = new Map();
  groups.forEach(function (items) {
    items.sort(function (a, b) {
      const sa = numOrNull(a.candidate.score);
      const sb = numOrNull(b.candidate.score);
      if (sa !== null && sb !== null && sa !== sb) return sb - sa;
      if (sa !== null && sb === null) return -1;
      if (sa === null && sb !== null) return 1;
      return a.index - b.index;
    });
    items.forEach(function (item, rank) { out.set(item.candidate, rank + 1); });
  });
  return out;
}

function candidateDisplaySelection(cands) {
  const total = cands.length;
  const perGroup = total > 20 ? 3 : 5;
  const groups = new Map();
  cands.forEach(function (candidate, index) {
    const key = str(candidate.kind) + '\u001f' + str(candidate.provider);
    if (!groups.has(key)) groups.set(key, []);
    groups.get(key).push({ candidate: candidate, index: index });
  });
  const keep = new Set();
  groups.forEach(function (items) {
    items.sort(function (a, b) {
      const sa = numOrNull(a.candidate.score);
      const sb = numOrNull(b.candidate.score);
      if (sa !== null && sb !== null && sa !== sb) return sb - sa;
      if (sa !== null && sb === null) return -1;
      if (sa === null && sb !== null) return 1;
      return a.index - b.index;
    });
    for (let i = 0; i < Math.min(perGroup, items.length); i++) keep.add(items[i].index);
  });
  const shown = cands.filter(function (_, index) { return keep.has(index); });
  return { shown: shown, total: total, perGroup: perGroup, truncated: shown.length < total };
}

function candidateKindLabel(kind) {
  return { tags: '标签', cover: '封面', lyrics: '歌词' }[kind] || kind;
}

function buildCandidateSearchRow(rt, missingKinds) {
  if (!missingKinds.length) return null;
  const row = h('div', { class: 'candidate-search-row' });
  row.appendChild(h('p', { class: 'subhead-note' },
    '这些字段当前没有候选，可手动检索；只生成候选，不写音频或已有字段。'));
  const actions = h('div', { class: 'candidate-actions' });
  missingKinds.forEach(function (kind) {
    const label = candidateKindLabel(kind);
    const btn = h('button', {
      class: 'btn-ghost btn-sm', type: 'button',
      'data-focus-key': 'candidate-search-' + kind,
      title: '只检索' + label + '候选；不写音频或已有字段'
    }, svgIcon('search', 'icon icon-sm'), '检索' + label + '候选');
    btn.addEventListener('click', function () { startCandidateSearch(rt, kind, btn); });
    actions.appendChild(btn);
  });
  row.appendChild(actions);
  return row;
}

async function startCandidateSearch(rt, field, btn) {
  if (trackJobRunning(rt)) { toast('已有任务进行中；请等它结束。', 'error'); return; }
  setButtonBusy(btn, true, '正在入队…');
  try {
    const job = await beginTrackAction(
      rt,
      '/api/tracks/' + encodeURIComponent(rt.id) + '/candidates',
      { body: { field: field } },
      { kind: 'candidates', field: field, candidateId: null }
    );
    announce('已入队' + candidateKindLabel(field) + '候选检索（job #' + job.id + '）。');
  } catch (err) {
    if (err && err.name === 'AbortError') return;
    if (handleFailure(err)) return;
    toast('候选检索入队失败：' + (err && err.message ? err.message : String(err)), 'error');
  } finally {
    if (btn.isConnected) {
      setButtonBusy(btn, false);
      btn.disabled = trackJobRunning(rt);
    }
  }
}

function buildCandidatePanel(rt, data, tagMap, kind) {
  const label = candidateKindLabel(kind);
  const allCands = asArray(data.candidates).filter(isObj);
  const cands = allCands.filter(function (c) { return str(c.kind) === kind; });
  const cap = candidateDisplaySelection(cands);
  const ordinals = candidateGroupOrdinals(cands);
  const countChip = h('span', { class: 'chip' });
  const scrapeBtn = h('button', {
    class: 'btn-ghost btn-sm', type: 'button',
    'data-focus-key': 'candidate-scrape-' + kind,
    disabled: trackJobRunning(rt),
    title: '只刮削' + label + '候选，不自动写入；生成后由用户选择'
  }, svgIcon('search', 'icon icon-sm'), '刮削' + label);
  scrapeBtn.addEventListener('click', function () { startCandidateSearch(rt, kind, scrapeBtn); });
  const panel = h('article', { class: 'panel' });
  panel.appendChild(panelHead('Candidates', label + '候选',
    '手动刮削' + label + '候选；用户接受/拒绝后才写入',
    h('div', { class: 'candidate-panel-side' }, countChip, scrapeBtn)));
  const limitNote = h('p', { class: 'subhead-note' });
  const list = h('div', { class: 'candidate-list' });
  const toggle = h('button', { class: 'btn-ghost btn-sm', type: 'button' });
  let showAll = false;
  function render() {
    const base = showAll ? cands : cap.shown;
    const shown = candidateDisplayOrder(base, ordinals);
    countChip.textContent = '显示 ' + shown.length + ' / 共 ' + cap.total;
    limitNote.textContent = showAll
      ? '已展开全部' + label + '候选；窄屏可左右滑动 diff 表。'
      : '本字段每来源最多显示前 ' + cap.perGroup + ' 条' +
        (cap.total > 20 ? '（本字段候选超过 20 条）' : '') +
        '；数据库仍保留全部候选。窄屏可左右滑动 diff 表。';
    const nodes = shown.map(function (candidate, idx) {
      return buildCandidateCard(rt, candidate, tagMap, idx, ordinals.get(candidate));
    });
    list.replaceChildren.apply(list, nodes);
    toggle.hidden = !cap.truncated;
    toggle.textContent = showAll ? '只看每组前 ' + cap.perGroup : '展开全部' + label + '候选（共 ' + cap.total + '）';
    toggle.setAttribute('aria-pressed', showAll ? 'true' : 'false');
  }
  panel.appendChild(limitNote);
  panel.appendChild(h('div', { class: 'candidate-actions' }, toggle));
  panel.appendChild(list);
  if (!cands.length) {
    panel.appendChild(inlineEmpty('暂无' + label + '候选。点击右上角「刮削' + label + '」生成。'));
  } else {
    toggle.addEventListener('click', function () { showAll = !showAll; render(); });
    render();
  }
  return panel;
}

async function undoDecision(rt, decisionId, btn) {
  if (!isWritable()) { toast('只读模式：不能撤销。', 'error'); return; }
  if (trackJobRunning(rt)) { toast('已有写入任务进行中；请等它结束。', 'error'); return; }
  const baselineIds = snapshotHistoryIds(rt);
  setButtonBusy(btn, true, '正在入队…');
  try {
    const job = await beginTrackAction(
      rt,
      '/api/tracks/' + encodeURIComponent(rt.id) + '/undo',
      { body: { decision_id: decisionId } },
      { kind: 'undo', candidateId: null, targetDecisionId: decisionId },
      baselineIds
    );
    announce('撤销已入队（job #' + job.id + '）。');
  } catch (err) {
    if (err && err.name === 'AbortError') return;
    if (handleFailure(err)) return;
    toast('撤销失败：' + (err && err.message ? err.message : String(err)), 'error');
  } finally {
    if (btn.isConnected) setButtonBusy(btn, false);
  }
}

function buildHistoryPanel(rt, data) {
  const panel = h('article', { class: 'panel' });
  panel.appendChild(panelHead('History', '历史与撤销',
    '旧值→新值、来源、规则 SHA、run 与 verify_state；仅 verified 且未撤销的决策可撤销', null));
  const hist = historySortedDesc(data);
  if (!hist.length) {
    panel.appendChild(inlineEmpty('暂无写入历史。'));
    return panel;
  }
  const table = h('table', { class: 'data history-table' });
  panel.appendChild(h('p', { class: 'scroll-hint', text: '窄屏可左右滑动历史表查看来源、验证与撤销列。' }));
  table.appendChild(h('thead', null, h('tr', null,
    h('th', { scope: 'col', text: '时间' }),
    h('th', { scope: 'col', text: '动作 / 字段' }),
    h('th', { scope: 'col', text: '变更（旧 → 新）' }),
    h('th', { scope: 'col', text: '来源 / 规则 / run' }),
    h('th', { scope: 'col', text: '验证' }),
    h('th', { scope: 'col', text: '撤销' }),
    h('th', { scope: 'col', text: '操作' }))));
  const tbody = h('tbody');
  for (const d of hist) {
    const actionCell = h('td');
    actionCell.appendChild(h('div', { class: 'diff-field', text: actionLabel(d.action) }));
    if (str(d.field)) actionCell.appendChild(h('div', { class: 'field-note', text: '字段：' + tagFieldLabel(d.field) }));
    const changeCell = h('td');
    const oldText = str(d.old_value) || '（空）';
    const newText = str(d.new_value) || '（空）';
    changeCell.appendChild(h('div', { class: 'old-new' },
      h('span', null, h('small', { text: '旧 ' }), h('span', { class: 'diff-old', text: oldText })),
      h('span', null, h('small', { text: '新 ' }), h('span', { class: 'new', text: newText }))));
    const sourceCell = h('td');
    sourceCell.appendChild(h('div', { text: str(d.provider) || '—' }));
    if (str(d.rule_sha)) sourceCell.appendChild(h('div', null, hashChip(d.rule_sha)));
    const bits = [];
    if (numOrNull(d.candidate_id) !== null && d.candidate_id !== 0) bits.push('候选 #' + d.candidate_id);
    if (numOrNull(d.run_id) !== null && d.run_id !== 0) bits.push('run #' + d.run_id);
    if (bits.length) sourceCell.appendChild(h('div', { class: 'field-note', text: bits.join(' · ') }));
    const chip = statusChipForVerify(d.verify_state);
    if (str(d.verify_detail)) chip.title = d.verify_detail;
    const undoState = str(d.undo_state);
    let undoCell;
    if (undoState === 'undone') undoCell = roundChip('已撤销', 'muted');
    else if (undoState === 'failed') undoCell = roundChip('撤销失败', 'danger');
    else if (undoState === '') undoCell = h('span', { class: 'muted', text: '未撤销' });
    else undoCell = h('span', { class: 'muted', text: undoState });

    const canUndo = d.verify_state === 'verified' && (undoState === '') && numOrNull(d.id) !== null;
    const opCell = h('td');
    if (canUndo) {
      const btn = h('button', {
        class: 'btn-ghost btn-sm', type: 'button', disabled: !isWritable(),
        title: isWritable() ? '撤销该决策（由 worker 恢复）' : '服务端报告只读，不能撤销'
      }, '撤销');
      btn.addEventListener('click', function () { undoDecision(rt, d.id, btn); });
      opCell.appendChild(btn);
    } else {
      opCell.appendChild(h('span', { class: 'muted', text: '—' }));
    }
    tbody.appendChild(h('tr', null,
      h('td', null, fullTime(numOrNull(d.applied_ns))),
      actionCell,
      changeCell,
      sourceCell,
      h('td', null, chip),
      h('td', null, undoCell),
      opCell));
  }
  table.appendChild(tbody);
  panel.appendChild(h('div', { class: 'table-scroll' }, table));
  panel.appendChild(h('p', { class: 'table-note' },
    svgIcon('shield', 'icon icon-sm'),
    h('span', { text: '只有 verify_state=verified 且 undo_state 为空的决策允许撤销；其余情况由服务端拒绝（409 undo_not_allowed）。备份额度过期时只能恢复标签值，任务会以 undo_unavailable 失败。' })));
  return panel;
}

function trackSectionLabel(id) { return TRACK_SECTION_LABELS[id] || id; }
function buildTrackCollapseToggle(panel, id, rt, prefs) {
  const collapsed = prefs.collapsed.indexOf(id) !== -1;
  let side = panel.querySelector('.panel-head .side');
  if (!side) {
    side = h('div', { class: 'side' });
    const head = panel.querySelector('.panel-head');
    if (head) head.appendChild(side); else panel.appendChild(side);
  }
  const label = trackSectionLabel(id);
  const btn = h('button', {
    class: 'icon-btn icon-btn-sm track-collapse-btn', type: 'button',
    'data-focus-key': 'track-collapse-' + id,
    'aria-expanded': collapsed ? 'false' : 'true',
    'aria-label': (collapsed ? '展开' : '折叠') + label,
    title: (collapsed ? '展开' : '折叠') + label
  }, svgIcon('chevron', 'icon icon-sm'));
  side.appendChild(btn);
  panel.classList.toggle('is-collapsed', collapsed);
  panel.classList.add('track-section');
  panel.setAttribute('data-track-section', id);
  btn.addEventListener('click', async function () {
    const willCollapse = !panel.classList.contains('is-collapsed');
    panel.classList.toggle('is-collapsed', willCollapse);
    btn.setAttribute('aria-expanded', willCollapse ? 'false' : 'true');
    btn.setAttribute('aria-label', (willCollapse ? '展开' : '折叠') + label);
    btn.title = (willCollapse ? '展开' : '折叠') + label;
    if (!state.profile || state.themeSource !== 'server') {
      announce('折叠状态仅当前页面有效：当前没有服务端配置档。');
      return;
    }
    const cur = trackPrefsForPage();
    const next = cur.collapsed.filter(function (x) { return x !== id; });
    if (willCollapse) next.push(id);
    btn.disabled = true;
    try {
      await saveTrackPrefsPatch({ collapsed: next });
      announce((willCollapse ? '已折叠 ' : '已展开 ') + label + '，偏好已保存。');
    } catch (err) {
      panel.classList.toggle('is-collapsed', !willCollapse);
      btn.setAttribute('aria-expanded', willCollapse ? 'true' : 'false');
      if (!handleFailure(err)) toast('保存折叠偏好失败：' + (err && err.message ? err.message : String(err)), 'error');
    } finally {
      if (btn.isConnected) btn.disabled = false;
    }
  });
  return btn;
}
function buildFilePanel(rt, data, prefs) {
  const pref = prefs || trackPrefsForPage();
  const track = isObj(data.track) ? data.track : {};
  const panel = h('article', { class: 'panel' });
  panel.appendChild(panelHead('File', '文件信息', '只读事实；写盘由 worker 执行，不改音频内容或路径', null));
  const meta = h('div', { class: 'meta-grid' });
  kv(meta, '相对路径', str(track.rel_path) || '—', 'mono');
  kv(meta, '格式', str(track.format) || '—');
  kv(meta, '时长', fmtDurationMs(numOrNull(track.duration_ms)));
  const sizeVal = numOrNull(track.size) !== null
    ? h('span', { title: fmtInt(track.size) + ' 字节', text: fmtBytes(track.size) })
    : '—';
  kv(meta, '大小', sizeVal);
  kv(meta, '修改时间', fullTime(numOrNull(track.mtime_ns)));
  kv(meta, '曲目状态', trackStateChip(track.state, str(track.state_reason)));
  if (str(track.state_reason)) kv(meta, '状态原因', track.state_reason);
  kv(meta, '封面状态', mediaStateChip(track.cover_state));
  kv(meta, '歌词状态', mediaStateChip(track.lyrics_state));
  panel.appendChild(meta);

  if (pref.advanced) {
    const advanced = h('div', { class: 'meta-grid advanced-fields' });
    kv(advanced, 'file_sig', h('span', { class: 'mono', text: str(track.file_sig) || '—' }), 'mono');
    const rootId = numOrNull(track.root_id);
    const albumId = numOrNull(track.album_id);
    kv(advanced, '根 / 专辑 ID', '根 #' + (rootId === null ? '—' : rootId) + ' · 专辑 #' + (albumId === null ? '—' : albumId));
    kv(advanced, 'inode', numOrNull(track.inode) === null ? '—' : String(track.inode), 'mono');
    kv(advanced, '首次入库', fullTime(numOrNull(track.first_seen_ns)));
    kv(advanced, '最近扫描', fullTime(numOrNull(track.last_seen_ns)));
    kv(advanced, 'mtime_ns', numOrNull(track.mtime_ns) === null ? '—' : String(track.mtime_ns), 'mono');
    kv(advanced, 'size（字节）', numOrNull(track.size) === null ? '—' : String(track.size), 'mono');
    panel.appendChild(h('h3', { class: 'section-sub', text: '高级字段' }));
    panel.appendChild(advanced);
    const ids = asArray(data.provider_ids).filter(isObj);
    const pidBox = h('div', { class: 'meta-item', style: { marginTop: '12px' } });
    pidBox.appendChild(h('span', { class: 'meta-label', text: '平台 ID' }));
    if (ids.length) {
      const row = h('div', { class: 'tag-values' });
      for (const p of ids) {
        row.appendChild(h('span', { class: 'chip mono', text: (str(p.provider) || '?') + ' ' + (str(p.entity) || '?') + '=' + (str(p.provider_id) || '—') }));
      }
      pidBox.appendChild(row);
    } else {
      pidBox.appendChild(h('div', { class: 'meta-value' }, '—'));
    }
    panel.appendChild(pidBox);
  }

  panel.appendChild(h('p', { class: 'subhead-note', style: { marginTop: '14px' } },
    '本页不提供重命名、移动、删除音频或音频二进制编辑；不修改 navidrome.db。对标签 / cover.* / .lrc 的更改需 Navidrome 自己扫描后才会在其界面生效。'));
  return panel;
}

/* ------------------------------ track view assembly, actions and polling */

function trackDisplayTitle(data) {
  const map = trackTagMap(data && data.tags);
  const titles = stringTagValues(map, ['title']).filter(Boolean);
  const track = isObj(data && data.track) ? data.track : {};
  return titles.length ? titles[0] : fileName(str(track.rel_path));
}

function buildTrackPage(rt, route) {
  const data = isObj(rt.data) ? rt.data : {};
  const track = isObj(data.track) ? data.track : {};
  const tagMap = trackTagMap(data.tags);
  const prefs = trackPrefsForPage();
  const frag = document.createDocumentFragment();
  const titleText = trackDisplayTitle(data);
  const realId = track.id !== undefined && track.id !== null ? track.id : rt.id;
  const lead = h('span', { class: 'row', style: { gap: '8px' } },
    h('span', { class: 'mono', text: str(track.rel_path) || '—' }),
    h('span', { class: 'muted', 'aria-hidden': 'true', text: '·' }),
    h('span', { text: '曲目 #' + realId }),
    trackStateChip(track.state, str(track.state_reason)));

  const reloadBtn = h('button', {
    class: 'btn-ghost btn-sm', type: 'button', 'data-focus-key': 'track-reload',
    title: '重新读取服务端数据；未保存的编辑会丢失'
  }, svgIcon('refresh', 'icon icon-sm'), '重新载入');
  reloadBtn.addEventListener('click', function () { reloadTrack(rt, reloadBtn); });
  const advBtn = h('button', {
    class: 'btn-ghost btn-sm', type: 'button', 'data-focus-key': 'track-advanced-toggle',
    'aria-pressed': prefs.advanced ? 'true' : 'false',
    disabled: !(state.profile && state.themeSource === 'server'),
    title: state.profile ? '高级字段显示偏好保存在当前配置档' : '需要服务端配置档才能保存高级字段偏好'
  }, prefs.advanced ? '高级字段：开' : '高级字段');
  advBtn.addEventListener('click', async function () {
    if (!state.profile || state.themeSource !== 'server') return;
    if (trackJobRunning(rt)) { toast('已有写入任务进行中；请等它结束再切换显示偏好。', 'error'); return; }
    if (trackFormsDirty(rt)) { toast('有未保存的编辑；请先保存或重新载入曲目，再切换高级字段。', 'error'); return; }
    advBtn.disabled = true;
    try {
      await saveTrackPrefsPatch({ advanced: !trackPrefsForPage().advanced });
      announce('高级字段显示偏好已保存。');
      await renderRoute({ nav: false });
    } catch (err) {
      if (advBtn.isConnected) advBtn.disabled = false;
      if (!handleFailure(err)) toast('保存曲目详情偏好失败：' + (err && err.message ? err.message : String(err)), 'error');
    }
  });

  frag.appendChild(pageHead({
    back: { href: (state.route && state.route.name === 'track' && state.route.query && state.route.query.get('from') === 'review') ? '/library?filter=needs_review' : '/library', label: '返回曲库' },
    eyebrow: 'Track #' + realId,
    title: titleText,
    lead: lead,
    actions: [advBtn, reloadBtn]
  }));
  frag.appendChild(buildTrackStatusWrap(rt));

  const grid = h('div', { class: 'detail-grid' });
  grid.setAttribute('data-editor-width', prefs.editor_width);
  const mainCol = h('div', { class: 'detail-col' });
  const sideCol = h('div', { class: 'detail-col' });
  const panels = {
    tags: buildTagPanel(rt, data, tagMap),
    lyrics: buildLyricsPanel(rt, data, prefs),
    tag_candidates: buildCandidatePanel(rt, data, tagMap, 'tags'),
    cover_candidates: buildCandidatePanel(rt, data, tagMap, 'cover'),
    lyrics_candidates: buildCandidatePanel(rt, data, tagMap, 'lyrics'),
    history: buildHistoryPanel(rt, data),
    cover: buildCoverPanel(rt, data, prefs),
    files: buildFilePanel(rt, data, prefs)
  };
  for (const id of prefs.order) {
    if (!panels[id]) continue;
    buildTrackCollapseToggle(panels[id], id, rt, prefs);
  }
  const mainOrder = prefs.order.filter(function (id) { return TRACK_MAIN_SECTIONS.indexOf(id) !== -1; });
  const sideOrder = prefs.order.filter(function (id) { return TRACK_SIDE_SECTIONS.indexOf(id) !== -1; });
  for (const id of mainOrder) if (panels[id]) mainCol.appendChild(panels[id]);
  for (const id of sideOrder) if (panels[id]) sideCol.appendChild(panels[id]);
  grid.appendChild(mainCol);
  grid.appendChild(sideCol);
  frag.appendChild(grid);
  return frag;
}

async function reloadTrack(rt, btn) {
  if (!state.session || !state.session.authenticated) return;
  const key = state.routeKey;
  if (btn) { btn.disabled = true; btn.setAttribute('aria-busy', 'true'); }
  try {
    const data = await api('GET', '/api/tracks/' + encodeURIComponent(rt.id));
    if (state.routeKey !== key || state.track !== rt) return;
    if (!isObj(data) || !isObj(data.track)) {
      throw new ApiError('服务端返回的曲目数据缺少 track。', { status: 0, code: 'bad_response' });
    }
    rt.data = data;
    rt.forms = null;
    replaceContentPreservingFocus(dom.routeView, buildTrackPage(rt, state.route));
    if (trackJobRunning(rt) && state.pollTimer === null) setPolling(pollTrackJob);
    announce('曲目数据已重新载入。');
  } catch (err) {
    if (err && err.name === 'AbortError') return;
    if (handleFailure(err)) return;
    toast('重新载入失败：' + (err && err.message ? err.message : String(err)), 'error');
  } finally {
    if (btn && btn.isConnected) { btn.disabled = false; btn.removeAttribute('aria-busy'); }
  }
}

async function beginTrackAction(rt, endpoint, payload, context, baselineIds) {
  const opts = {};
  if (payload && payload.form instanceof FormData) opts.form = payload.form;
  else opts.body = payload && payload.body !== undefined ? payload.body : {};
  const resp = await api('POST', endpoint, opts);
  const parsed = parseEnqueueResponse(resp);
  if (parsed.id === null) {
    throw new ApiError('服务端已接受请求，但响应中没有任务编号，无法跟踪状态。', { status: 0, code: 'missing_job_id' });
  }
  rt.job = Object.assign({}, context, {
    id: parsed.id,
    state: parsed.state,
    workerStarted: parsed.workerStarted,
    lastError: parsed.lastError,
    result: parsed.result,
    baselineIds: baselineIds || [],
    pollError: ''
  });
  rt.status = null;
  setTrackStatusDisplay(rt);
  if (jobIsActive(rt.job) && rt.job.workerStarted !== false) setPolling(pollTrackJob);
  else stopPolling();
  return rt.job;
}

function applyTrackJobData(job, data) {
  if (!job || !isObj(data)) return;
  if (typeof data.state === 'string' && data.state) job.state = data.state;
  if (typeof data.last_error === 'string') job.lastError = data.last_error;
  if (data.result !== undefined) job.result = data.result;
  job.pollError = '';
}

function correlateNewHistory(job, data) {
  const history = asArray(data && data.history).filter(isObj);
  const base = new Set(asArray(job.baselineIds).map(String));
  let entries = history.filter(function (h) {
    return h.id === undefined || h.id === null || !base.has(String(h.id));
  });
  let resultIds = [];
  if (isObj(job.result) && Array.isArray(job.result.decision_ids)) resultIds = job.result.decision_ids.map(String);
  const missing = [];
  if (resultIds.length) {
    const lookup = {};
    for (const h of entries) if (h.id !== undefined && h.id !== null) lookup[String(h.id)] = h;
    const picked = [];
    for (const id of resultIds) {
      if (lookup[id]) picked.push(lookup[id]);
      else missing.push(id);
    }
    entries = picked;
  } else if (job.kind === 'accept' && job.candidateId !== undefined && job.candidateId !== null) {
    const byCandidate = entries.filter(function (h) { return String(h.candidate_id) === String(job.candidateId); });
    if (byCandidate.length) entries = byCandidate;
  }
  return { entries, missing };
}
function historyVerifySummary(entries) {
  if (!entries.length) return '';
  const parts = [];
  for (const h of entries) {
    parts.push('决策 #' + (h.id !== undefined && h.id !== null ? h.id : '?') +
      ' verify_state=' + (str(h.verify_state) || '（空）') +
      (str(h.verify_detail) ? '（' + h.verify_detail + '）' : ''));
  }
  return parts.join('；');
}

function computeTrackOutcome(job, data, fetchErr) {
  const jobId = job.id !== undefined && job.id !== null ? '#' + job.id : '(无编号)';
  const state = str(job.state);
  const lastError = str(job.lastError);
  const fetchNote = fetchErr ? '读取曲目历史失败：' + (fetchErr.message || String(fetchErr)) : '';
  const baseDetail = '任务 ' + jobId + ' · state=' + (state || '—') +
    (fetchNote ? '；' + fetchNote : '');

  if (job.kind === 'candidates') {
    if (state === 'canceled') return { tone: 'warn', title: '候选检索已取消', body: '服务端报告任务已取消（canceled）。', detail: baseDetail };
    if (state === 'failed') return { tone: 'danger', title: '候选检索失败', body: lastError || '服务端未返回错误消息。', detail: baseDetail };
    if (state !== 'done') return { tone: 'warn', title: '候选检索状态未知', body: '任务状态：' + (state || '—') + '。', detail: baseDetail };
    if (!data) return { tone: 'warn', title: '候选检索已结束，但无法确认刷新', body: '读取曲目数据失败；候选列表可能尚未刷新。', detail: baseDetail };
    return { tone: 'ok', title: '候选检索完成', body: '仅检索候选并刷新列表，不写音频或已有字段。', detail: baseDetail };
  }

  if (job.kind === 'scrape') {
    const result = isObj(job.result) ? job.result : {};
    const attempted = numOrNull(result.attempted) || 0;
    const written = numOrNull(result.written) || 0;
    if (state === 'canceled') return { tone: 'warn', title: '本曲刮削已取消', body: '服务端报告任务已取消（canceled）。', detail: baseDetail };
    if (state === 'failed') return { tone: 'danger', title: '本曲刮削失败', body: lastError || '服务端未返回错误消息。', detail: baseDetail };
    if (state !== 'done') return { tone: 'warn', title: '本曲刮削状态未知', body: '任务状态：' + (state || '—') + '。', detail: baseDetail };
    return {
      tone: written > 0 ? 'ok' : 'info',
      title: '本曲刮削完成',
      body: '处理 ' + attempted + ' 首，写入 ' + written + ' 项；只处理当前曲目。',
      detail: baseDetail
    };
  }

  if (job.kind === 'track_reject') {
    if (state === 'canceled') return { tone: 'warn', title: '曲目驳回已取消', body: '服务端报告任务已取消（canceled）。', detail: baseDetail };
    if (state === 'failed') return { tone: 'danger', title: '曲目驳回失败', body: lastError || '服务端未返回错误消息。', detail: baseDetail };
    if (state === 'done') return { tone: 'ok', title: '曲目已驳回', body: '后续自动刮削已停止；已写入字段不会自动回滚，可在历史与撤销中处理。', detail: baseDetail };
    return { tone: 'warn', title: '曲目驳回状态未知', body: '任务状态：' + (state || '—') + '。', detail: baseDetail };
  }

  if (job.kind === 'reject') {
    if (state === 'canceled') return { tone: 'warn', title: '候选拒绝已取消', body: '服务端报告任务已取消（canceled）。', detail: baseDetail };
    if (state === 'failed') return { tone: 'danger', title: '候选拒绝失败', body: lastError || '服务端未返回错误消息。', detail: baseDetail };
    if (state === 'done') return { tone: 'ok', title: '候选已拒绝', body: '拒绝记录已提交（job ' + jobId + '）。此操作不写音频文件。', detail: baseDetail };
    return { tone: 'warn', title: '候选拒绝状态未知', body: '任务状态：' + (state || '—') + '。', detail: baseDetail };
  }

  if (job.kind === 'undo') {
    if (state === 'canceled') return { tone: 'warn', title: '撤销已取消', body: '服务端报告任务已取消（canceled）。', detail: baseDetail };
    if (state === 'failed') return { tone: 'danger', title: '撤销失败', body: lastError || '服务端未返回错误消息。', detail: baseDetail };
    if (state !== 'done') return { tone: 'warn', title: '撤销状态未知', body: '任务状态：' + (state || '—') + '。', detail: baseDetail };
    if (!data) return { tone: 'warn', title: '撤销任务已结束，但无法确认撤销结果', body: '读取曲目历史失败；不视为撤销成功。', detail: baseDetail };
    const target = asArray(data.history).filter(isObj).find(function (h) { return String(h.id) === String(job.targetDecisionId); });
    if (!target) {
      return { tone: 'warn', title: '撤销任务已结束，但未找到对应决策', body: '历史中没有 decision_id=' + job.targetDecisionId + ' 的记录；不视为撤销成功。', detail: baseDetail };
    }
    const us = str(target.undo_state);
    if (us === 'undone') return { tone: 'ok', title: '撤销完成', body: '历史决策 #' + target.id + ' 的 undo_state=undone；服务端已完成撤销。', detail: baseDetail };
    if (us === 'failed') return { tone: 'danger', title: '撤销失败', body: lastError || '服务端历史标记 undo_state=failed。', detail: baseDetail };
    return { tone: 'warn', title: '撤销任务已结束，但尚未看到撤销生效', body: '历史决策 #' + target.id + ' 的当前 undo_state=' + (us || '（空）') + '；不视为成功。', detail: baseDetail };
  }

  /* tag / lyrics / cover / accept write paths */
  if (state === 'canceled') return { tone: 'warn', title: '任务已取消', body: '服务端报告任务已取消（canceled）；未确认有写入。', detail: baseDetail };
  if (!data) {
    if (state === 'failed') return { tone: 'danger', title: '写入失败', body: lastError || '服务端未返回错误消息。', detail: baseDetail };
    return { tone: 'warn', title: '任务已结束，但无法确认写入验证结果', body: '读取曲目历史失败；按规则不显示为成功。', detail: baseDetail };
  }
  const corr = correlateNewHistory(job, data);
  const entries = corr.entries;
  const states = entries.map(function (h) { return str(h.verify_state); });
  const hasRestoreFailed = states.indexOf('restore_failed') !== -1;
  const hasRolledBack = states.indexOf('rolled_back') !== -1;
  const summary = historyVerifySummary(entries);
  const extra = [];
  if (summary) extra.push(summary);
  if (corr.missing.length) extra.push('历史缺少 result.decision_ids 中的决策：' + corr.missing.map(function (id) { return '#' + id; }).join(', '));
  const detail = (extra.length ? extra.join('；') + '；' : '') + baseDetail;
  if (hasRestoreFailed) {
    return { tone: 'danger', title: '恢复失败：验证失败且备份恢复也失败', body: '已保留备份与现场，请立即检查；此写入不算成功。', detail };
  }
  if (state === 'failed') {
    if (hasRolledBack) return { tone: 'danger', title: '写入失败，已恢复原文件', body: lastError || '验证失败且服务端未返回错误消息。', detail };
    return { tone: 'danger', title: '写入失败', body: lastError || '服务端未返回错误消息。', detail };
  }
  if (state !== 'done') return { tone: 'warn', title: '写入状态未知', body: '任务状态：' + (state || '—') + '。', detail };
  if (hasRolledBack) {
    return { tone: 'danger', title: '验证失败，已恢复原文件', body: '写入未通过回读验证，服务端已恢复备份；原文件回到写入前状态，此写入不算成功。', detail };
  }
  if (states.length && states.every(function (s) { return s === 'verified'; }) && corr.missing.length === 0) {
    return { tone: 'ok', title: '写入并验证通过', body: '服务端历史返回 verify_state=verified；写入成功。', detail };
  }
  if (entries.length) {
    return { tone: 'warn', title: '任务完成，但写入验证未全部通过', body: '历史中存在非 verified 或缺失的 verify_state；按规则不显示为成功。', detail };
  }
  return { tone: 'warn', title: '任务完成，但未找到对应的写入历史', body: '没有可用于确认 verify_state 的历史决策记录；不视为成功。', detail };
}

function trackFormsDirty(rt) {
  if (!rt || !rt.forms) return false;
  const root = dom.routeView;
  if (!root) return false;
  const tagInputs = $$('[data-tag-field]', root);
  for (const input of tagInputs) {
    const key = input.getAttribute('data-tag-field');
    const entry = rt.forms.tag ? rt.forms.tag[key] : null;
    if (!entry) continue;
    const current = entry.type === 'artists' ? normalizeArtistText(input.value) : input.value;
    if (current !== entry.initial) return true;
  }
  const lyricsEl = document.getElementById('lyricsText');
  if (lyricsEl && rt.forms.lyrics !== null && rt.forms.lyrics !== undefined && lyricsEl.value !== rt.forms.lyrics) return true;
  const coverEl = document.getElementById('coverFile');
  if (coverEl && coverEl.files && coverEl.files.length > 0) return true;
  if ($$('.accept-check', root).some(function (c) { return c.checked; })) return true;
  const reasons = $$('.reject-reason', root);
  for (const r of reasons) if (r.value.trim()) return true;
  return false;
}

async function finishTrackJob(rt) {
  stopPolling();
  const job = rt.job;
  if (!job) return;
  if (!state.session || !state.session.authenticated) return;
  if (!state.route || state.route.name !== 'track' || String(state.route.id) !== String(rt.id)) return;
  const key = state.routeKey;
  let data = null;
  let fetchErr = null;
  try {
    data = await api('GET', '/api/tracks/' + encodeURIComponent(rt.id));
  } catch (err) {
    if (err && err.name === 'AbortError') return;
    if (handleFailure(err)) return;
    fetchErr = err;
  }
  if (state.routeKey !== key || state.track !== rt) return;
  if (!state.session || !state.session.authenticated) return;
  const outcome = computeTrackOutcome(job, data, fetchErr);
  const dirty = trackFormsDirty(rt);
  rt.status = outcome;
  if (data && isObj(data.track)) {
    rt.data = data;
    if (!dirty) {
      rt.forms = null;
      replaceContentPreservingFocus(dom.routeView, buildTrackPage(rt, state.route));
    } else {
      outcome.detail = (outcome.detail ? outcome.detail + '；' : '') + '检测到未保存的编辑，未自动刷新页面数据；点击“重新载入”可查看最新数据（会丢弃未保存修改）。';
      setTrackStatusDisplay(rt);
    }
  } else {
    setTrackStatusDisplay(rt);
  }
  announce(outcome.title || '写入任务已结束');
}

async function pollTrackJob() {
  const rt = state.track;
  if (!rt || !rt.job) { stopPolling(); return; }
  if (!state.route || state.route.name !== 'track' || String(state.route.id) !== String(rt.id)) return;
  const key = state.routeKey;
  const job = rt.job;
  let data;
  try {
    data = await api('GET', '/api/jobs/' + encodeURIComponent(job.id));
  } catch (err) {
    if (err && err.name === 'AbortError') return;
    if (handleFailure(err)) return;
    if (state.routeKey !== key || state.track !== rt) return;
    if (err instanceof ApiError && err.status === 404) {
      job.state = 'failed';
      job.lastError = '任务已不存在（HTTP 404）：' + err.message;
      stopPolling();
      await finishTrackJob(rt);
      return;
    }
    job.pollError = '查询任务状态失败：' + (err && err.message ? err.message : String(err));
    setTrackStatusDisplay(rt);
    return;
  }
  if (state.routeKey !== key || state.track !== rt) return;
  if (!isObj(data)) return;
  applyTrackJobData(job, data);
  if (jobIsActive(job)) {
    setTrackStatusDisplay(rt);
    return;
  }
  stopPolling();
  await finishTrackJob(rt);
}

function trackErrorBlock(err) {
  const box = errorBlock(err, function () { renderRoute({ nav: false }); });
  box.appendChild(h('a', { class: 'btn-ghost btn-sm', href: '/library', 'data-link': true }, svgIcon('arrow', 'icon icon-sm'), '返回曲库'));
  return box;
}

function trackMissingCandidateKinds(data) {
  if (!isObj(data)) return [];
  const tags = trackTagMap(data.tags);
  const hasTitle = stringTagValues(tags, ['title']).some(function (v) { return String(v || '').trim() !== ''; });
  const hasArtist = stringTagValues(tags, ['artist']).some(function (v) { return String(v || '').trim() !== ''; });
  const hasAlbum = stringTagValues(tags, ['album']).some(function (v) { return String(v || '').trim() !== ''; });
  const have = new Set(asArray(data.candidates).filter(isObj).map(function (c) { return str(c.kind); }));
  const kinds = [];
  // Only genuinely missing data is prefetched; existing fields are never
  // re-searched automatically. Candidates already present also suppress it.
  if ((!hasTitle || !hasArtist || !hasAlbum) && !have.has('tags')) kinds.push('tags');
  const cover = isObj(data.cover) ? data.cover : {};
  if (str(cover.state) === 'missing' && !have.has('cover')) kinds.push('cover');
  const lyrics = isObj(data.lyrics) ? data.lyrics : {};
  if (str(lyrics.state) === 'missing' && !have.has('lyrics')) kinds.push('lyrics');
  return kinds;
}

async function maybePrefetchMissingCandidates(rt, data) {
  if (!rt || !state.session || !state.session.authenticated) return;
  if (trackJobRunning(rt)) return;
  if (!trackMissingCandidateKinds(data).length) return;
  const key = 'lyra-auto-candidates-' + rt.id;
  try {
    if (window.sessionStorage && sessionStorage.getItem(key)) return;
    if (window.sessionStorage) sessionStorage.setItem(key, '1');
  } catch (err) { /* storage may be unavailable; still allow this one prefetch */ }
  try {
    await beginTrackAction(
      rt,
      '/api/tracks/' + encodeURIComponent(rt.id) + '/candidates',
      { body: { field: 'missing' } },
      { kind: 'candidates', field: 'missing', candidateId: null }
    );
    announce('检测到缺失字段，已自动开始候选检索。');
  } catch (err) {
    try { if (window.sessionStorage) sessionStorage.removeItem(key); } catch (e) { /* ignore */ }
    if (err && err.name === 'AbortError') return;
    if (handleFailure(err)) return;
    toast('缺失字段候选检索入队失败：' + (err && err.message ? err.message : String(err)), 'error');
  }
}

async function renderTrack(route, ctx, content) {
  const id = String(route.id || '');
  if (!id) {
    content.replaceChildren(trackErrorBlock(new ApiError('URL 中缺少曲目 ID。', { status: 0, code: 'missing_track_id' })));
    return;
  }
  const rt = ensureTrackRuntime(id);
  let data;
  try {
    data = await api('GET', '/api/tracks/' + encodeURIComponent(id), { signal: ctx.signal });
  } catch (err) {
    if (err && err.name === 'AbortError') return;
    if (ctx.seq !== state.renderSeq) return;
    if (handleFailure(err)) return;
    content.replaceChildren(trackErrorBlock(err));
    return;
  }
  if (ctx.seq !== state.renderSeq) return;
  if (!isObj(data) || !isObj(data.track)) {
    content.replaceChildren(trackErrorBlock(new ApiError('服务端返回的曲目数据缺少 track 字段。', { status: 0, code: 'bad_response' })));
    return;
  }
  rt.data = data;
  rt.forms = null;
  content.replaceChildren(buildTrackPage(rt, route));
  maybePrefetchMissingCandidates(rt, data);
  if (trackJobRunning(rt)) {
    if (state.pollTimer === null) setPolling(pollTrackJob);
  } else {
    stopPolling();
  }
}

/* ------------------------------------------------------------------ sources */

function fmtRemainingUntil(ns) {
  if (typeof ns !== 'number' || !Number.isFinite(ns) || ns <= 0) return '';
  const diff = ns / 1e6 - Date.now();
  if (diff <= 0) return '';
  const sec = Math.ceil(diff / 1000);
  if (sec < 60) return sec + ' 秒';
  const min = Math.ceil(sec / 60);
  if (min < 60) return min + ' 分钟';
  const hr = Math.floor(min / 60);
  return hr + ' 小时 ' + (min % 60) + ' 分';
}
function sourceTestActive(entry) {
  return !!(entry && entry.jobId !== null && entry.jobId !== undefined && entry.workerStarted !== false && jobIsActive(entry));
}
function anySourceTestActive() {
  return Object.keys(state.sourceTests).some(function (k) { return sourceTestActive(state.sourceTests[k]); });
}
function resultHasContent(result) {
  if (result === null || result === undefined) return false;
  if (typeof result === 'string') {
    const t = result.trim();
    return t !== '' && t !== '{}' && t !== 'null';
  }
  if (Array.isArray(result)) return result.length > 0;
  if (isObj(result)) return Object.keys(result).length > 0;
  return true;
}
function sourceTestStatus(entry) {
  if (!entry) return { text: '', tone: '' };
  if (str(entry.error)) return { text: '测试请求失败：' + entry.error, tone: 'danger' };
  if (entry.jobId === null || entry.jobId === undefined) return { text: '', tone: '' };
  const id = '#' + entry.jobId;
  const stateText = str(entry.state);
  let text = '';
  let tone = '';
  if (stateText === 'queued') {
    text = '已入队（job ' + id + '，state=queued，mode=' + (entry.mode || '—') + '）' +
      (entry.workerStarted === false ? '；worker 未自动启动，需要 `nomess work` 或 cron，本页不轮询。' : '；等待 worker 执行。');
    tone = entry.workerStarted === false ? 'warn' : '';
  } else if (stateText === 'running') {
    text = '测试执行中（job ' + id + '，state=running）。';
  } else if (stateText === 'verifying') {
    text = '测试验证中（job ' + id + '，state=verifying）。';
  } else if (stateText === 'done') {
    text = '测试任务结束（job ' + id + '，state=done）。来源健康数据以服务端为准。';
    tone = 'ok';
  } else if (stateText === 'failed') {
    text = '测试失败（job ' + id + '，state=failed）' + (entry.lastError ? '：' + entry.lastError : '。服务端未返回错误信息。');
    tone = 'danger';
  } else if (stateText === 'canceled') {
    text = '测试已取消（job ' + id + '，state=canceled）。';
    tone = 'warn';
  } else {
    text = '测试任务 ' + id + ' 当前状态：' + (stateText || '未知') + '。';
  }
  if (str(entry.pollError)) text += ' ' + entry.pollError;
  return { text, tone };
}

function buildSourceCard(r, entry) {
  const provider = sourceName(r.provider);
  const card = h('article', { class: 'source-card' });
  const head = h('div', { class: 'source-head' });
  const titleWrap = h('div');
  titleWrap.appendChild(h('span', { class: 'eyebrow', text: 'Source' }));
  titleWrap.appendChild(h('h2', { class: 'source-title' }, h('span', { class: 'source' },
    h('span', { class: 'source-badge', 'aria-hidden': 'true', text: sourceInitial(r.provider) }),
    h('span', { text: provider }))));
  head.appendChild(titleWrap);
  const badges = h('div', { class: 'row', style: { justifyContent: 'flex-end' } });
  badges.appendChild(sourceHealthChip(r));
  const statusIsDisabled = r.status === 'disabled' || (!str(r.status) && r.enabled === false);
  if (typeof r.enabled === 'boolean' && !statusIsDisabled) {
    badges.appendChild(h('span', { class: 'chip' + (r.enabled ? ' is-ok' : ''), text: r.enabled ? '已启用' : '未启用' }));
  }
  head.appendChild(badges);
  card.appendChild(head);

  const meta = h('div', { class: 'source-meta' });
  kv(meta, '规则 SHA', hashChip(r.rule_sha));
  kv(meta, '规则文件', str(r.rule_path) || '—', 'mono');
  kv(meta, '最近成功', fullTime(numOrNull(r.last_ok_ns)));
  kv(meta, '最近运行', fullTime(numOrNull(r.last_run_ns)));
  const cf = numOrNull(r.consecutive_failures);
  kv(meta, '连续失败', fmtInt(cf));
  const breaker = numOrNull(r.breaker_until_ns);
  let breakerText = '无';
  let breakerTitle = '';
  if (breaker !== null && breaker > 0) {
    const remain = fmtRemainingUntil(breaker);
    if (remain) { breakerText = '熔断中，剩余 ' + remain; breakerTitle = '熔断至 ' + fmtDateTime(breaker, true); }
    else { breakerText = '已结束'; breakerTitle = '原熔断截止 ' + fmtDateTime(breaker, true); }
  }
  const breakerNode = h('span', { title: breakerTitle || null, text: breakerText });
  kv(meta, '熔断', breakerNode);
  const reqN = numOrNull(r.requests);
  const errN = numOrNull(r.errors);
  const schemaN = numOrNull(r.schema_errors);
  kv(meta, '请求', fmtInt(reqN));
  kv(meta, '错误', h('span', { class: errN !== null && errN > 0 ? 'error-text' : '', text: fmtInt(errN) }));
  kv(meta, 'schema 错误', h('span', { class: schemaN !== null && schemaN > 0 ? 'error-text' : '', text: fmtInt(schemaN) }));
  card.appendChild(meta);

  const lastError = str(r.last_error);
  card.appendChild(h('p', { class: 'source-error' + (lastError ? '' : ' is-empty'), text: lastError ? '最近错误：' + lastError : '最近错误：无' }));

  const active = sourceTestActive(entry);
  const testActions = h('div', { class: 'test-actions' });
  const fixtureBtn = h('button', {
    class: 'btn-ghost btn-sm', type: 'button', disabled: active,
    'data-focus-key': 'source-fixture-' + provider,
    title: active ? '该来源已有测试任务进行中' : '入队 fixture 测试（不发起真实网络请求）'
  }, 'Fixture 测试');
  const liveBtn = h('button', {
    class: 'btn-ghost btn-sm', type: 'button', disabled: active,
    'data-focus-key': 'source-live-' + provider,
    title: active ? '该来源已有测试任务进行中' : '入队 live 测试（使用规则 tests[].input，可能发起真实请求）'
  }, 'Live 测试');
  fixtureBtn.addEventListener('click', function () { startSourceTest(provider, 'fixture', fixtureBtn); });
  liveBtn.addEventListener('click', function () { startSourceTest(provider, 'live', liveBtn); });
  testActions.appendChild(fixtureBtn);
  testActions.appendChild(liveBtn);
  card.appendChild(testActions);

  const st = sourceTestStatus(entry);
  if (st.text) {
    card.appendChild(h('p', {
      class: 'test-status' + (st.tone === 'danger' ? ' is-danger' : st.tone === 'ok' ? ' is-ok' : ''),
      role: st.tone === 'danger' ? 'alert' : 'status',
      text: st.text
    }));
  }
  let resultText = '';
  if (entry && resultHasContent(entry.result)) {
    try {
      resultText = typeof entry.result === 'string' ? entry.result : JSON.stringify(entry.result, null, 2);
    } catch (err) {
      resultText = String(entry.result);
    }
  }
  if (resultText) {
    if (resultText.length > 6000) resultText = resultText.slice(0, 6000) + '\n…（已截断；完整结果请查看 worker 日志）';
    card.appendChild(h('details', null,
      h('summary', { text: '查看测试结果 JSON' }),
      h('pre', { class: 'job-result', text: resultText })));
  }
  return card;
}

const SOURCE_PRIORITY_CHAINS = [
  { key: 'tags', label: '标签匹配', hint: '标题、艺人、专辑等字段的搜索顺序' },
  { key: 'cover', label: '封面', hint: '封面查找顺序' },
  { key: 'lyrics', label: '歌词', hint: '歌词查找顺序' }
];
const SOURCE_PRIORITY_CAP_LABELS = {
  tags: '标签', cover: '封面', lyrics: '歌词', fingerprint: '指纹', acoustid: 'AcoustID'
};
const SOURCE_PRIORITY_STATUS_LABELS = {
  disabled: '未启用', ok: '正常', degraded: '降级', schema_error: '响应结构错误',
  rule_error: '规则错误', not_configured: '未配置', missing_api_key: '缺少 API key',
  missing_fpcalc: '缺少 fpcalc', not_implemented: '未实现', not_installed: '未安装',
  uninstalled: '未安装', unavailable: '不可用', unknown: '未知'
};

function sourcePriorityClearState() {
  const sp = state.sourcePriority;
  sp.loaded = false; sp.loading = false; sp.saving = false; sp.restoring = false;
  sp.error = null; sp.saveError = null; sp.saveErrorContext = ''; sp.savedMessage = '';
  sp.dirty = false; sp.available = []; sp.hasRouting = false; sp.routing = '';
  sp.routingKnown = true; sp.cjkFirst = []; sp.source = ''; sp.schemaVersion = '';
  sp.savedNs = 0; sp.warnings = []; sp.base = null; sp.draft = null;
}
function sourcePriorityCapabilityLabel(cap) { return SOURCE_PRIORITY_CAP_LABELS[cap] || String(cap); }
function sourcePriorityNormalizeCapabilities(value) {
  const out = [];
  const add = function (x) {
    const s = typeof x === 'string' ? x.trim() : '';
    if (s && out.indexOf(s) === -1) out.push(s);
  };
  if (Array.isArray(value)) {
    for (const x of value) {
      if (typeof x === 'string') add(x);
      else if (isObj(x)) add(x.id || x.key || x.name);
    }
  } else if (isObj(value)) {
    for (const k of Object.keys(value)) if (value[k] === true) add(k);
  } else if (typeof value === 'string') {
    value.split(/[\s,]+/).forEach(add);
  }
  return out;
}
function sourcePriorityRawIdList(value) {
  const out = [];
  for (const x of asArray(value)) {
    let id = '';
    if (typeof x === 'string') id = x;
    else if (isObj(x)) id = str(x.id) || str(x.provider) || str(x.source);
    if (id) out.push(id);
  }
  return out;
}
function sourcePriorityIdList(value) {
  const out = [];
  for (const id of sourcePriorityRawIdList(value)) if (out.indexOf(id) === -1) out.push(id);
  return out;
}
function sourcePriorityWarningList(value) {
  const out = [];
  const add = function (s) { const t = str(s); if (t && out.indexOf(t) === -1) out.push(t); };
  for (const w of asArray(value)) {
    if (typeof w === 'string') add(w);
    else if (isObj(w)) {
      let text = str(w.message) || str(w.detail) || str(w.code);
      if (!text && w.provider) text = str(w.provider) + ' 配置项异常';
      if (!text) { try { text = JSON.stringify(w); } catch (err) { text = String(w); } }
      add(text);
    }
  }
  return out;
}
function sourcePriorityNormalizeProvider(raw) {
  if (typeof raw === 'string') {
    return {
      id: raw, name: raw, enabled: null, status: '', implemented: null, selectable: null,
      configured: null, capabilities: [], ruleSha: '', hint: '', raw: raw
    };
  }
  if (!isObj(raw)) return null;
  const id = str(raw.id) || str(raw.provider) || str(raw.source) || str(raw.rule_id);
  if (!id) return null;
  let hint = str(raw.hint) || str(raw.reason) || str(raw.note) || str(raw.message) || str(raw.config_hint);
  if (!hint && (Array.isArray(raw.requires) || Array.isArray(raw.missing))) {
    hint = sourcePriorityIdList(raw.requires).concat(sourcePriorityIdList(raw.missing)).join('、');
  } else if (!hint && (str(raw.requires) || str(raw.missing))) {
    hint = str(raw.requires) || str(raw.missing);
  }
  return {
    id: id,
    name: str(raw.name) || str(raw.label) || str(raw.title) || id,
    enabled: boolOrNull(raw.enabled),
    status: str(raw.status) || str(raw.state),
    implemented: boolOrNull(raw.implemented),
    selectable: boolOrNull(raw.selectable),
    configured: boolOrNull(raw.configured),
    capabilities: sourcePriorityNormalizeCapabilities(raw.capabilities),
    ruleSha: str(raw.rule_sha),
    installed: boolOrNull(raw.installed),
    hint: hint,
    raw: raw
  };
}
function sourcePriorityEligible(p, key) {
  return !!(p && p.selectable === true && p.capabilities.indexOf(key) !== -1);
}
function sourcePriorityHasFieldCapability(p) {
  return SOURCE_PRIORITY_CHAINS.some(function (c) { return p && p.capabilities.indexOf(c.key) !== -1; });
}
function sourcePriorityStatusLabel(status) {
  return SOURCE_PRIORITY_STATUS_LABELS[status] || sourceStatus(status).label;
}
function sourcePriorityStatusTone(status) {
  const hit = SOURCE_STATUS[status];
  if (hit) return hit.tone;
  if (status === 'not_configured' || status === 'missing_api_key' || status === 'missing_fpcalc' || status === 'not_implemented' || status === 'unavailable' || status === 'not_installed' || status === 'uninstalled') return 'warn';
  return 'muted';
}
function sourcePriorityIsAcoustId(p) {
  return !!(p && /acoustid/i.test(p.id + ' ' + p.name));
}
function sourcePriorityBadgeDefs(p, includeLifecycle) {
  const out = [];
  const add = function (label, tone) {
    if (!label) return;
    for (const x of out) if (x.label === label) return;
    out.push({ label: label, tone: tone || 'muted' });
  };
  if (p.missing) { add('未知 / 未安装', 'warn'); return out; }
  if (p.enabled === true) add('已启用', 'ok');
  else if (p.enabled === false) add('未启用', 'muted');
  else if (p.status) add(sourcePriorityStatusLabel(p.status), sourcePriorityStatusTone(p.status));
  else add('状态未提供', 'muted');
  if (p.status && p.status !== 'ok' && p.status !== 'enabled' && p.status !== 'disabled') {
    add(sourcePriorityStatusLabel(p.status), sourcePriorityStatusTone(p.status));
  }
  if (p.configured === false) add('未配置', 'warn');
  if (p.implemented === false) add('未实现', 'warn');
  if (p.selectable === false) add(sourcePriorityIsAcoustId(p) ? '指纹阶段' : '不可选', 'muted');
  if (includeLifecycle && p.installed === false) add('未安装', 'warn');
  return out;
}
function sourcePriorityAcoustIdMessage(p) {
  if (!p || p.implemented === false) return '还没实现指纹识别；不能加入匹配顺序。';
  if (p.enabled !== true) return '当前未启用；启用后只在本地缺标题/艺人时用 fpcalc → AcoustID 补检索证据，再走普通匹配，不直接写盘。';
  if (p.configured !== true) return '已启用，但还缺 API key 或 fpcalc；补齐前不会调用指纹。';
  return '指纹预识别阶段已启用：只在本地缺标题/艺人时用 fpcalc → AcoustID 补检索证据，再走普通匹配；不直接写盘，也不是链内来源。';
}
function sourcePriorityNonChainProviders(sp) {
  return asArray(sp.available).filter(function (p) {
    if (p.selectable === true && sourcePriorityHasFieldCapability(p)) return false;
    return true;
  });
}
function sourcePriorityNonChainReason(p) {
  let text = p.hint || '';
  if (sourcePriorityIsAcoustId(p) && (p.selectable !== true || p.implemented === false)) {
    return sourcePriorityAcoustIdMessage(p);
  }
  if (!text) {
    if (p.implemented === false) text = '未实现/未验证；不能加入匹配顺序。';
    else if (p.selectable !== true) text = '当前不可选（selectable=false）；不能加入匹配顺序。';
    else if (!sourcePriorityHasFieldCapability(p)) text = '未声明标签/封面/歌词能力；不参与这三条链。';
    else if (p.configured === false || p.status === 'not_configured') text = '需要先完成配置。';
    else text = '当前未参与三条链。';
  }
  return text;
}
function adaptSourcePriorityPayload(raw, fallback) {
  let d = isObj(raw) ? raw : null;
  if (!d) return null;
  if (isObj(d.priority)) d = d.priority;
  else if (isObj(d.source_priority)) d = d.source_priority;
  else if (isObj(d.data) && Array.isArray(d.data.tags) && Array.isArray(d.data.cover) && Array.isArray(d.data.lyrics)) d = d.data;
  if (!Array.isArray(d.tags) || !Array.isArray(d.cover) || !Array.isArray(d.lyrics)) return null;
  const fallbackHasAvailable = fallback && Array.isArray(fallback.available) && fallback.available.length > 0;
  let availableRaw = Array.isArray(d.available) ? d.available : (fallbackHasAvailable ? fallback.available : []);
  const available = [];
  const byId = {};
  for (const item of availableRaw) {
    const p = sourcePriorityNormalizeProvider(item);
    if (!p || byId[p.id]) continue;
    byId[p.id] = p;
    available.push(p);
  }
  const hasRawRouting = Object.prototype.hasOwnProperty.call(d, 'routing') && typeof d.routing === 'string';
  const fallbackHasRouting = !!(fallback && fallback.hasRouting);
  const hasRouting = hasRawRouting || fallbackHasRouting;
  const routing = hasRawRouting ? d.routing : (fallbackHasRouting ? fallback.routing : '');
  const routingKnown = !hasRouting || routing === 'fixed' || routing === 'cjk_first';
  const cjkFirst = Array.isArray(d.cjk_first) ? sourcePriorityIdList(d.cjk_first) : (fallback && Array.isArray(fallback.cjkFirst) ? fallback.cjkFirst.slice() : []);
  const warnings = sourcePriorityWarningList(Array.isArray(d.warnings) ? d.warnings : (fallback ? fallback.warnings : []));
  const pushWarning = function (text) { if (text && warnings.indexOf(text) === -1) warnings.push(text); };
  const chains = {};
  for (const chain of SOURCE_PRIORITY_CHAINS) {
    const rawIds = sourcePriorityRawIdList(d[chain.key]);
    const seen = {};
    const explicit = [];
    for (const id of rawIds) {
      if (seen[id]) {
        pushWarning('“' + chain.label + '”链存在重复来源 ' + id + '，已去重。');
        continue;
      }
      seen[id] = true;
      explicit.push(id);
    }
    const out = [];
    for (const id of explicit) {
      const prov = byId[id];
      if (!prov) {
        pushWarning('“' + chain.label + '”链中的未知来源 ' + id + ' 已忽略（未在可用来源列表中）。');
        continue;
      }
      if (!sourcePriorityEligible(prov, chain.key)) {
        let why = '不具备“' + chain.label + '”能力';
        if (prov.selectable !== true) why = '不可选（selectable=false）';
        else if (prov.implemented === false) why = '未实现（implemented=false）';
        pushWarning('“' + chain.label + '”链中的 ' + id + ' 已忽略（' + why + '）。');
        continue;
      }
      out.push(id);
    }
    for (const p of available) {
      if (sourcePriorityEligible(p, chain.key) && out.indexOf(p.id) === -1) out.push(p.id);
    }
    chains[chain.key] = out;
  }
  return {
    schemaVersion: d.schema_version === undefined || d.schema_version === null ? (fallback ? fallback.schemaVersion : '') : String(d.schema_version),
    hasRouting: hasRouting,
    routing: routing,
    routingKnown: routingKnown,
    cjkFirst: cjkFirst,
    available: available,
    source: str(d.source) || (fallback ? fallback.source : ''),
    savedNs: numOrNull(d.saved_ns) !== null ? numOrNull(d.saved_ns) : (fallback ? fallback.savedNs : 0),
    warnings: warnings,
    chains: chains
  };
}
function sourcePrioritySnapshot(chains, routing) {
  return {
    tags: chains.tags.slice(),
    cover: chains.cover.slice(),
    lyrics: chains.lyrics.slice(),
    routing: routing
  };
}
function sourcePriorityDraftEqual(a, b) {
  if (!a || !b) return false;
  if (state.sourcePriority.hasRouting && a.routing !== b.routing) return false;
  for (const chain of SOURCE_PRIORITY_CHAINS) {
    const x = asArray(a[chain.key]);
    const y = asArray(b[chain.key]);
    if (x.length !== y.length) return false;
    for (let i = 0; i < x.length; i++) if (x[i] !== y[i]) return false;
  }
  return true;
}
function applySourcePriorityModel(model, opts) {
  const sp = state.sourcePriority;
  sp.available = model.available;
  sp.hasRouting = model.hasRouting;
  sp.routing = model.routing;
  sp.routingKnown = model.routingKnown;
  sp.cjkFirst = model.cjkFirst;
  sp.source = model.source;
  sp.schemaVersion = model.schemaVersion;
  sp.savedNs = model.savedNs;
  sp.warnings = model.warnings;
  sp.base = sourcePrioritySnapshot(model.chains, model.routing);
  sp.draft = sourcePrioritySnapshot(model.chains, model.routing);
  sp.dirty = false;
  sp.loaded = true;
  sp.loading = false;
  sp.saving = false;
  sp.restoring = false;
  sp.error = null;
  sp.saveError = null;
  sp.saveErrorContext = '';
  sp.savedMessage = opts && opts.message ? opts.message : '';
}
function markSourcePriorityDirty() {
  const sp = state.sourcePriority;
  sp.dirty = !sourcePriorityDraftEqual(sp.base, sp.draft);
  sp.savedMessage = '';
  sp.saveError = null;
  sp.saveErrorContext = '';
}
function sourcePriorityLoadFailure(err) {
  const sp = state.sourcePriority;
  sp.loaded = false;
  sp.loading = false;
  sp.base = null;
  sp.draft = null;
  sp.available = [];
  sp.warnings = [];
  sp.error = err;
  sp.saveError = null;
  sp.saveErrorContext = '';
  sp.savedMessage = '';
  sp.dirty = false;
}
function sourcePriorityErrorText(err, context) {
  const prefix = context ? context + '：' : '';
  if (!err) return prefix + '未知错误';
  let text = prefix + (err.message || String(err));
  if (err.status) text += '（HTTP ' + err.status + (err.code ? ' · ' + err.code : '') + '）';
  return text;
}

let sourcePriorityDrag = null;

function sourcePriorityProviderById(sp, id) {
  const list = asArray(sp.available);
  for (const p of list) if (p.id === id) return p;
  return null;
}
function sourcePriorityProviderLabel(sp, id) {
  const p = sourcePriorityProviderById(sp, id);
  return p ? p.name + (p.name !== id ? '（' + id + '）' : '') : id;
}
function sourcePriorityDetailsNode(err) {
  if (!err || err.details === undefined || err.details === null) return null;
  let text;
  if (typeof err.details === 'string') text = err.details;
  else {
    try { text = JSON.stringify(err.details, null, 2); }
    catch (e) { text = String(err.details); }
  }
  if (!text) return null;
  if (text.length > 6000) text = text.slice(0, 6000) + '\n…（已截断）';
  return h('details', { class: 'priority-error-details' },
    h('summary', { text: '服务端 details' }),
    h('pre', { class: 'job-result', text: text }));
}
function sourcePriorityErrorBanner(err, context, id) {
  const box = h('div', { class: 'priority-error', id: id || null, role: 'alert' });
  box.appendChild(h('p', { class: 'priority-error-title', text: sourcePriorityErrorText(err, context) }));
  const details = sourcePriorityDetailsNode(err);
  if (details) box.appendChild(details);
  return box;
}
function sourcePriorityWarningsNode(sp) {
  if (!sp.warnings || !sp.warnings.length) return null;
  const box = h('div', { class: 'priority-warnings', role: 'status' });
  box.appendChild(h('div', { class: 'priority-warnings-head' },
    svgIcon('warning', 'icon'),
    h('strong', { text: 'warnings / 配置提示' })));
  const list = h('ul', { class: 'priority-warning-list' });
  for (const w of sp.warnings) list.appendChild(h('li', { text: w }));
  box.appendChild(list);
  return box;
}
function sourcePriorityMetaNode(sp) {
  const meta = h('div', { class: 'priority-meta' });
  const source = sp.source || '—';
  const sourceTitle = sp.source === 'override'
    ? '当前使用本页保存的 override 顺序'
    : (sp.source === 'config' ? '当前使用服务端 config 配置' : '服务端未返回 source');
  meta.appendChild(h('span', { class: 'chip', title: sourceTitle, text: '当前来源：' + source }));
  if (sp.savedNs) meta.appendChild(h('span', { class: 'priority-meta-text', text: '上次保存：' + fmtDateTime(sp.savedNs) }));
  if (sp.schemaVersion) meta.appendChild(h('span', { class: 'priority-meta-text', text: 'schema ' + sp.schemaVersion }));
  meta.appendChild(h('span', { class: 'priority-meta-text', text: '全局策略 · 下一次 worker 运行生效' }));
  return meta;
}
function sourcePriorityBusy(sp) { return !!(sp.saving || sp.restoring); }
function sourcePriorityToolbar(sp, suffix, withStatus) {
  const busy = sourcePriorityBusy(sp);
  const bar = h('div', { class: 'priority-toolbar' + (suffix === 'bottom' ? ' is-bottom' : '') });
  if (withStatus) {
    let text = sp.dirty ? '有未保存修改' : (sp.savedMessage || '无未保存修改');
    if (sp.saving) text = '保存中…';
    else if (sp.restoring) text = '正在读取服务端当前顺序…';
    bar.appendChild(h('span', {
      id: suffix === 'top' ? 'sourcePriorityStatus' : null,
      class: 'priority-status' + (sp.dirty ? ' is-dirty' : ''),
      role: 'status', 'aria-live': 'polite', text: text
    }));
  }
  const actions = h('div', { class: 'priority-toolbar-actions' });
  const save = h('button', {
    class: 'btn', type: 'button',
    disabled: busy || !sp.dirty || !sp.hasRouting || !sp.routingKnown || !sp.loaded,
    'data-focus-key': 'source-priority-save-' + suffix,
    title: !sp.hasRouting ? '服务端未返回 routing，无法保存' : (!sp.routingKnown ? '服务端 routing 未识别，无法保存' : (!sp.dirty ? '没有未保存修改' : '保存三条链和中文标题路由；下一次 worker 运行生效')),
    text: sp.saving ? '保存中…' : '保存顺序'
  });
  const discard = h('button', {
    class: 'btn-ghost', type: 'button',
    disabled: busy || !sp.dirty,
    'data-focus-key': 'source-priority-discard-' + suffix,
    title: '放弃未保存的修改，恢复为当前读取到的顺序',
    text: '放弃修改'
  });
  const restore = h('button', {
    class: 'btn-ghost', type: 'button',
    disabled: busy || !sp.loaded,
    'data-focus-key': 'source-priority-restore-' + suffix,
    title: '重新从服务端读取当前顺序并丢弃草稿',
    text: sp.restoring ? '读取中…' : '恢复当前'
  });
  save.addEventListener('click', saveSourcePriority);
  discard.addEventListener('click', discardSourcePriorityChanges);
  restore.addEventListener('click', function () { restoreSourcePriorityFromServer({ message: '已恢复服务端当前顺序。' }); });
  actions.appendChild(save); actions.appendChild(discard); actions.appendChild(restore);
  bar.appendChild(actions);
  return bar;
}
function sourcePriorityCjkNames(sp) {
  const ids = asArray(sp.cjkFirst);
  if (!ids.length) return '';
  return ids.map(function (id) { return sourcePriorityProviderLabel(sp, id); }).join('、');
}
function sourcePriorityCjkHelpNode(sp) {
  return h('p', { class: 'priority-routing-help', id: 'sourcePriorityRoutingHelp' },
    sp.cjkFirst.length
      ? 'cjk_first 集合（来自 config，只读）：' + sourcePriorityCjkNames(sp) + '。'
      : 'cjk_first 集合来自 config，当前为空；不会额外前置任何源。',
    ' 本页不会提交 cjk_first。');
}
function sourcePriorityRoutingNode(sp) {
  if (!sp.hasRouting) {
    return h('section', { class: 'priority-routing' },
      h('h3', { text: '中文标题路由' }),
      h('p', { class: 'priority-note', text: '服务端未返回 routing 字段；本页不能保存 routing，也不会臆造该选择。' }));
  }
  if (!sp.routingKnown) {
    return h('section', { class: 'priority-routing' },
      h('h3', { text: '中文标题路由' }),
      h('p', { class: 'priority-note is-danger', text: '服务端返回了未识别的 routing：' + JSON.stringify(sp.routing) + '；本页无法安全保存。' }));
  }
  const busy = sourcePriorityBusy(sp);
  const select = h('select', {
    class: 'input', id: 'sourcePriorityRouting', 'data-focus-key': 'source-priority-routing', disabled: busy
  },
    h('option', { value: 'fixed', text: '严格按上面顺序（fixed）', selected: sp.draft.routing === 'fixed' }),
    h('option', { value: 'cjk_first', text: '中文标题优先国内源（cjk_first）', selected: sp.draft.routing === 'cjk_first' }));
  select.addEventListener('change', function () {
    const cur = state.sourcePriority;
    if (!cur || !cur.draft || !cur.loaded) return;
    cur.draft.routing = select.value;
    markSourcePriorityDirty();
    rerenderSourcePriority('routing');
  });
  const helpText = sp.draft.routing === 'cjk_first'
    ? '标题含中文时，worker 会先把 cjk_first 集合临时前置到搜索顺序前面，再按各字段链的顺序匹配；各链严格顺序本身不变。'
    : '严格按各字段链顺序匹配；当前不启用中文标题前置。';
  const section = h('section', { class: 'priority-routing' },
    h('h3', { text: '中文标题路由' }),
    h('div', { class: 'form-field' },
      h('label', { for: 'sourcePriorityRouting', class: 'form-label', text: '排序策略' }),
      select,
      h('p', { class: 'priority-routing-help', text: helpText }),
      sourcePriorityCjkHelpNode(sp)));
  return section;
}
function sourcePriorityNonChainSection(sp) {
  const providers = sourcePriorityNonChainProviders(sp);
  if (!providers.length) return null;
  const section = h('section', { class: 'priority-unavailable' });
  section.appendChild(h('h3', { text: '不可排 / 链外来源' }));
  section.appendChild(h('p', { class: 'priority-note', text: '这些来源当前不能加入三条链；指纹阶段只按 config 启用，不能拖动，也不会随 PUT 提交。来源状态只按服务端 available 字段显示。' }));
  const grid = h('div', { class: 'priority-unavailable-grid' });
  for (const p of providers) {
    const isAcoust = sourcePriorityIsAcoustId(p);
    const card = h('article', { class: 'priority-disabled-card' + (isAcoust ? ' is-acoustid' : '') });
    const nameLine = h('div', { class: 'priority-name-line' },
      h('strong', { class: 'priority-name', text: p.name }),
      p.name !== p.id ? h('code', { class: 'priority-id', text: p.id }) : null);
    card.appendChild(nameLine);
    const badges = h('div', { class: 'priority-badges' });
    for (const def of sourcePriorityBadgeDefs(p, true)) badges.appendChild(statusInline(def.label, def.tone));
    for (const cap of p.capabilities) badges.appendChild(h('span', { class: 'chip priority-cap', text: sourcePriorityCapabilityLabel(cap) }));
    card.appendChild(badges);
    card.appendChild(h('p', { class: 'priority-disabled-reason', text: sourcePriorityNonChainReason(p) }));
    grid.appendChild(card);
  }
  section.appendChild(grid);
  return section;
}
function focusSourcePriorityMove(chainKey, id) {
  const nodes = Array.from(document.querySelectorAll('#sourcePriorityPanel [data-priority-move]')).filter(function (n) {
    return n.getAttribute('data-priority-chain') === chainKey && n.getAttribute('data-priority-id') === id && !n.disabled;
  });
  if (nodes.length) { try { nodes[0].focus(); } catch (e) { /* ignore */ } }
}
function sourcePriorityMove(chainKey, index, delta) {
  const sp = state.sourcePriority;
  if (!sp || !sp.draft || sourcePriorityBusy(sp)) return;
  const arr = sp.draft[chainKey];
  const to = index + delta;
  if (!Array.isArray(arr) || to < 0 || to >= arr.length) return;
  const id = arr[index];
  arr.splice(index, 1);
  arr.splice(to, 0, id);
  markSourcePriorityDirty();
  rerenderSourcePriority({ chain: chainKey, id: id });
}
function sourcePriorityClearDropMarkers(list) {
  if (!list) return;
  for (const item of list.querySelectorAll('.priority-item')) item.classList.remove('is-drop-before', 'is-drop-after');
}
function sourcePriorityDropPosition(list, event) {
  const li = event.target && event.target.closest ? event.target.closest('.priority-item') : null;
  if (!li || !list.contains(li)) return null;
  const rawIdx = Number(li.getAttribute('data-priority-index'));
  if (!Number.isFinite(rawIdx)) return null;
  const rect = li.getBoundingClientRect();
  return { index: rawIdx, after: event.clientY > rect.top + rect.height / 2 };
}
function sourcePriorityMarkDrop(list, event) {
  sourcePriorityClearDropMarkers(list);
  const pos = sourcePriorityDropPosition(list, event);
  if (!pos) return;
  const li = list.querySelectorAll('.priority-item')[pos.index];
  if (li) li.classList.add(pos.after ? 'is-drop-after' : 'is-drop-before');
}
function sourcePriorityReorderFromDrop(chainKey, list, event) {
  const sp = state.sourcePriority;
  const drag = sourcePriorityDrag;
  const arr = sp && sp.draft ? sp.draft[chainKey] : null;
  if (!drag || drag.chain !== chainKey || !Array.isArray(arr)) return false;
  const pos = sourcePriorityDropPosition(list, event);
  if (!pos) return false;
  const from = drag.index;
  let target = pos.index + (pos.after ? 1 : 0);
  if (from < target) target--;
  target = Math.max(0, Math.min(arr.length - 1, target));
  if (target === from) return false;
  const id = arr[from];
  arr.splice(from, 1);
  arr.splice(target, 0, id);
  return true;
}
function buildSourcePriorityItem(chainKey, id, index, total, sp) {
  const p = sourcePriorityProviderById(sp, id) || {
    id: id, name: id, enabled: null, status: '', implemented: null, selectable: null,
    configured: null, capabilities: [], hint: '', missing: true
  };
  const busy = sourcePriorityBusy(sp);
  const li = h('li', {
    class: 'priority-item' + (p.enabled === false ? ' is-disabled' : ''),
    draggable: busy ? 'false' : 'true',
    'data-priority-index': String(index),
    'data-priority-chain': chainKey,
    'data-priority-id': id
  });
  li.appendChild(h('span', { class: 'home-drag-handle priority-drag', title: '拖拽排序（仅在本链内）', 'aria-hidden': 'true' }, svgIcon('grip', 'icon')));
  li.appendChild(h('span', { class: 'priority-index', text: String(index + 1) }));
  const main = h('div', { class: 'priority-item-main' });
  const nameLine = h('div', { class: 'priority-name-line' }, h('strong', { class: 'priority-name', text: p.name || id }));
  if ((p.name || id) !== id) nameLine.appendChild(h('code', { class: 'priority-id', text: id }));
  main.appendChild(nameLine);
  const badges = h('div', { class: 'priority-badges' });
  for (const def of sourcePriorityBadgeDefs(p, false)) badges.appendChild(statusInline(def.label, def.tone));
  for (const cap of p.capabilities) badges.appendChild(h('span', { class: 'chip priority-cap', text: sourcePriorityCapabilityLabel(cap) }));
  main.appendChild(badges);
  if (p.hint) main.appendChild(h('p', { class: 'priority-hint', text: p.hint }));
  li.appendChild(main);
  const actions = h('div', { class: 'priority-item-actions' });
  const up = h('button', {
    class: 'btn-ghost btn-sm priority-move', type: 'button', disabled: busy || index === 0,
    'aria-label': '上移 ' + (p.name || id), title: '上移（键盘可用）',
    'data-priority-move': 'up', 'data-priority-chain': chainKey, 'data-priority-id': id,
    'data-focus-key': 'priority-' + chainKey + '-up-' + id, text: '上移'
  });
  const down = h('button', {
    class: 'btn-ghost btn-sm priority-move', type: 'button', disabled: busy || index === total - 1,
    'aria-label': '下移 ' + (p.name || id), title: '下移（键盘可用）',
    'data-priority-move': 'down', 'data-priority-chain': chainKey, 'data-priority-id': id,
    'data-focus-key': 'priority-' + chainKey + '-down-' + id, text: '下移'
  });
  up.addEventListener('click', function () { sourcePriorityMove(chainKey, index, -1); });
  down.addEventListener('click', function () { sourcePriorityMove(chainKey, index, 1); });
  actions.appendChild(up); actions.appendChild(down);
  li.appendChild(actions);
  li.addEventListener('dragstart', function (e) {
    if (busy || !sp.draft) { e.preventDefault(); return; }
    if (e.target && e.target.closest && e.target.closest('button, a, input, select, textarea')) { e.preventDefault(); return; }
    sourcePriorityDrag = { chain: chainKey, index: index };
    if (e.dataTransfer) {
      e.dataTransfer.effectAllowed = 'move';
      try { e.dataTransfer.setData('text/plain', chainKey + '|' + index); } catch (err) { /* ignore */ }
    }
    li.classList.add('is-dragging');
  });
  li.addEventListener('dragend', function () {
    sourcePriorityDrag = null;
    li.classList.remove('is-dragging');
    const list = li.closest('.priority-list');
    sourcePriorityClearDropMarkers(list);
  });
  return li;
}
function buildSourcePriorityChain(chain, sp) {
  const ids = asArray(sp.draft[chain.key]);
  const busy = sourcePriorityBusy(sp);
  const section = h('section', { class: 'priority-chain', 'data-chain': chain.key });
  section.appendChild(h('header', { class: 'priority-chain-head' },
    h('h3', { text: chain.label }),
    h('span', { class: 'priority-count', text: ids.length + ' 个可排来源' }),
    h('p', { class: 'priority-chain-hint', text: chain.hint + ' · 仅显示 selectable 且具备该字段能力的来源' })));
  const list = h('ol', { class: 'priority-list', 'data-chain': chain.key, 'aria-label': chain.label + '搜索顺序' });
  if (!ids.length) {
    list.appendChild(h('li', { class: 'priority-list-empty', text: '当前没有可排来源（需要 selectable=true 且具备“' + chain.label + '”能力）。' }));
  } else {
    for (let i = 0; i < ids.length; i++) list.appendChild(buildSourcePriorityItem(chain.key, ids[i], i, ids.length, sp));
  }
  list.addEventListener('dragover', function (e) {
    if (sourcePriorityBusy(state.sourcePriority) || !sourcePriorityDrag || sourcePriorityDrag.chain !== chain.key) return;
    e.preventDefault();
    if (e.dataTransfer) e.dataTransfer.dropEffect = 'move';
    sourcePriorityMarkDrop(list, e);
  });
  list.addEventListener('dragleave', function (e) {
    if (!list.contains(e.relatedTarget)) sourcePriorityClearDropMarkers(list);
  });
  list.addEventListener('drop', function (e) {
    if (sourcePriorityBusy(state.sourcePriority) || !sourcePriorityDrag || sourcePriorityDrag.chain !== chain.key) return;
    e.preventDefault();
    const changed = sourcePriorityReorderFromDrop(chain.key, list, e);
    sourcePriorityDrag = null;
    sourcePriorityClearDropMarkers(list);
    if (changed) {
      markSourcePriorityDirty();
      rerenderSourcePriority();
    }
  });
  section.appendChild(list);
  return section;
}
function buildSourcePriorityChains(sp) {
  const wrap = h('div', { class: 'priority-chains' });
  wrap.appendChild(h('p', { class: 'priority-chains-hint', text: '三条链彼此独立：每个字段从上到下就是该字段的搜索顺序。拖拽只在本链内生效；也可用“上移/下移”按钮（键盘可用）。' }));
  const grid = h('div', { class: 'priority-grid' });
  for (const chain of SOURCE_PRIORITY_CHAINS) grid.appendChild(buildSourcePriorityChain(chain, sp));
  wrap.appendChild(grid);
  return wrap;
}
function sourcePriorityRoutingSummary(sp) {
  const r = sp.draft && sp.draft.routing;
  return r === 'cjk_first' ? '中文标题优先国内源（cjk_first）' : (r === 'fixed' ? '严格按顺序（fixed）' : '—');
}
function sourcePriorityScopeNote() {
  return h('p', { class: 'priority-scope' },
    svgIcon('shield', 'icon'),
    h('span', { text: '全局来源策略，不属于 profile；保存后下一次 worker 运行生效。只调整三条搜索链与中文标题路由，不编辑规则 YAML、来源启用状态、匹配阈值，也不影响权限或曲库。' }));
}
function buildSourcePriorityPanel() {
  const sp = state.sourcePriority;
  const panel = h('section', { class: 'panel priority-panel section-gap', id: 'sourcePriorityPanel', 'aria-label': '匹配优先度' });
  panel.appendChild(panelHead('Priority', '匹配优先度', '全局来源策略 · 不属于 profile · 下一次 worker 运行生效', null));
  panel.appendChild(sourcePriorityScopeNote());
  if (!sp.loaded) {
    if (sp.error) {
      const box = h('div', { class: 'priority-load-error' });
      box.appendChild(sourcePriorityErrorBanner(sp.error, '加载来源优先度失败', 'sourcePriorityLoadError'));
      const retry = h('button', {
        class: 'btn-ghost btn-sm', type: 'button',
        disabled: sp.restoring, 'data-focus-key': 'source-priority-retry',
        text: sp.restoring ? '重新加载中…' : '重新加载'
      });
      retry.addEventListener('click', function () { restoreSourcePriorityFromServer({ initial: true, message: '已重新加载服务端当前顺序。' }); });
      box.appendChild(retry);
      panel.appendChild(box);
    } else {
      panel.appendChild(h('p', { class: 'priority-note', text: sp.loading ? '正在加载服务端当前顺序…' : '尚未加载来源优先度。' }));
    }
    return panel;
  }
  panel.appendChild(sourcePriorityMetaNode(sp));
  const warnings = sourcePriorityWarningsNode(sp);
  if (warnings) panel.appendChild(warnings);
  panel.appendChild(sourcePriorityToolbar(sp, 'top', true));
  if (sp.saveError) panel.appendChild(sourcePriorityErrorBanner(sp.saveError, sp.saveErrorContext || '操作失败', 'sourcePrioritySaveError'));
  panel.appendChild(buildSourcePriorityChains(sp));
  panel.appendChild(sourcePriorityRoutingNode(sp));
  panel.appendChild(sourcePriorityToolbar(sp, 'bottom', false));
  const nonChain = sourcePriorityNonChainSection(sp);
  if (nonChain) panel.appendChild(nonChain);
  panel.appendChild(h('p', { class: 'priority-footnote', text: '当前路由摘要：' + sourcePriorityRoutingSummary(sp) + '。cjk_first 集合来自服务端 config，只读且不随 PUT 提交。' }));
  return panel;
}
function sourcePriorityCloneSnapshot(snapshot) {
  return {
    tags: asArray(snapshot.tags).slice(),
    cover: asArray(snapshot.cover).slice(),
    lyrics: asArray(snapshot.lyrics).slice(),
    routing: snapshot.routing
  };
}
async function saveSourcePriority() {
  const sp = state.sourcePriority;
  if (!sp || !sp.loaded || !sp.draft || sourcePriorityBusy(sp) || !sp.dirty || !sp.hasRouting || !sp.routingKnown) return;
  const payload = {
    routing: sp.draft.routing,
    tags: sp.draft.tags.slice(),
    cover: sp.draft.cover.slice(),
    lyrics: sp.draft.lyrics.slice()
  };
  sp.saving = true; sp.saveError = null; sp.saveErrorContext = ''; sp.savedMessage = '';
  rerenderSourcePriority();
  try {
    let response = await api('PUT', '/api/source-priority', { body: payload });
    let model = adaptSourcePriorityPayload(response, sp);
    if (!model) {
      const raw = await api('GET', '/api/source-priority');
      model = adaptSourcePriorityPayload(raw, sp);
    }
    if (!model) {
      throw new ApiError('服务端保存后未返回可识别的来源优先度数据（需要 routing/tags/cover/lyrics）。', { status: 200, code: 'invalid_source_priority' });
    }
    applySourcePriorityModel(model, { message: '已保存，下一次 worker 运行生效。' });
    sp.saving = false;
    if (state.route && state.route.name === 'sources') rerenderSourcePriority();
  } catch (err) {
    sp.saving = false;
    if (err && err.name === 'AbortError') return;
    if (handleFailure(err)) {
      if (state.route && state.route.name === 'sources') rerenderSourcePriority();
      return;
    }
    sp.saveError = err;
    sp.saveErrorContext = '保存失败';
    sp.savedMessage = '';
    if (state.route && state.route.name === 'sources') {
      rerenderSourcePriority();
      const box = document.getElementById('sourcePrioritySaveError');
      if (box) { try { box.scrollIntoView({ block: 'nearest' }); } catch (e) { /* ignore */ } }
    }
  }
}
function discardSourcePriorityChanges() {
  const sp = state.sourcePriority;
  if (!sp || !sp.loaded || !sp.base || sourcePriorityBusy(sp)) return;
  sp.draft = sourcePriorityCloneSnapshot(sp.base);
  sp.dirty = false;
  sp.saveError = null;
  sp.saveErrorContext = '';
  sp.savedMessage = '';
  rerenderSourcePriority();
}
async function restoreSourcePriorityFromServer(opts) {
  opts = opts || {};
  const sp = state.sourcePriority;
  if (!sp || sourcePriorityBusy(sp)) return;
  sp.restoring = true;
  sp.saveError = null;
  sp.saveErrorContext = '';
  sp.savedMessage = '';
  if (state.route && state.route.name === 'sources') rerenderSourcePriority();
  try {
    const raw = await api('GET', '/api/source-priority');
    const model = adaptSourcePriorityPayload(raw, sp.loaded ? sp : null);
    if (!model) {
      throw new ApiError('服务端返回的来源优先度结构不符合契约（需要 routing/tags/cover/lyrics）。', { status: 200, code: 'invalid_source_priority' });
    }
    applySourcePriorityModel(model, { message: opts.message || '已恢复服务端当前顺序。' });
    sp.restoring = false;
    if (state.route && state.route.name === 'sources') rerenderSourcePriority();
  } catch (err) {
    sp.restoring = false;
    if (err && err.name === 'AbortError') return;
    if (handleFailure(err)) return;
    if (sp.base) {
      sp.saveError = err;
      sp.saveErrorContext = '恢复当前失败';
    } else {
      sourcePriorityLoadFailure(err);
    }
    if (state.route && state.route.name === 'sources') {
      rerenderSourcePriority();
      const box = document.getElementById('sourcePrioritySaveError') || document.getElementById('sourcePriorityLoadError');
      if (box) { try { box.scrollIntoView({ block: 'nearest' }); } catch (e) { /* ignore */ } }
    }
  }
}

function rerenderSourcePriority(focus) {
  const old = document.getElementById('sourcePriorityPanel');
  if (!old) return;
  const next = buildSourcePriorityPanel();
  old.replaceWith(next);
  if (focus === 'routing') {
    const el = document.getElementById('sourcePriorityRouting');
    if (el) { try { el.focus(); } catch (e) { /* ignore */ } }
  } else if (focus && focus.chain) {
    focusSourcePriorityMove(focus.chain, focus.id);
  }
}

function buildSourcesPage(items) {
  const frag = document.createDocumentFragment();
  frag.appendChild(pageHead({
    eyebrow: 'Sources',
    title: '来源',
    lead: '查看启用状态、规则 SHA、健康、最近错误与请求/错误计数，并在本页调整全局匹配优先度。来源规则仍只从 YAML 文件读，本页不写规则、启用状态或匹配阈值；Fixture/Live 测试只入队，由 worker 执行。'
  }));
  frag.appendChild(buildSourcePriorityPanel());
  if (!items.length) {
    const box = emptyBlock('暂无来源数据', '服务端返回 0 个来源。请检查配置的 sources/*.yaml，或查看 worker 日志。', null);
    box.classList.add('section-gap');
    frag.appendChild(box);
    return frag;
  }
  const grid = h('div', { class: 'source-grid section-gap' });
  for (const r of items) {
    if (!isObj(r)) continue;
    const key = str(r.provider);
    grid.appendChild(buildSourceCard(r, key ? state.sourceTests[key] : null));
  }
  frag.appendChild(grid);
  return frag;
}

async function refreshSourceTestJobs(signal) {
  const providers = Object.keys(state.sourceTests).filter(function (p) { return sourceTestActive(state.sourceTests[p]); });
  if (!providers.length) return;
  const results = await Promise.allSettled(providers.map(function (p) {
    const entry = state.sourceTests[p];
    return api('GET', '/api/jobs/' + encodeURIComponent(entry.jobId), signal ? { signal } : undefined);
  }));
  for (let i = 0; i < providers.length; i++) {
    const entry = state.sourceTests[providers[i]];
    const res = results[i];
    if (res.status === 'fulfilled') {
      const data = isObj(res.value) ? res.value : {};
      if (typeof data.state === 'string' && data.state) entry.state = data.state;
      if (typeof data.last_error === 'string') entry.lastError = data.last_error;
      if (data.result !== undefined) entry.result = data.result;
      entry.pollError = '';
    } else {
      const err = res.reason;
      if (err && err.name === 'AbortError') throw err;
      if (err instanceof ApiError && err.status === 401) throw err;
      if (err instanceof ApiError && (err.status === 409 && err.code === 'notice_required')) throw err;
      if (err instanceof ApiError && err.status === 404) {
        entry.state = 'failed';
        entry.lastError = '任务已不存在（HTTP 404）：' + err.message;
      } else {
        entry.pollError = '查询测试任务状态失败：' + (err && err.message ? err.message : String(err));
      }
    }
  }
}

async function fetchSourcesItems(signal) {
  const data = await api('GET', '/api/sources', signal ? { signal } : undefined);
  return asArray(isObj(data) ? data.items : null).filter(isObj);
}

async function reloadSourcesView(opts) {
  opts = opts || {};
  const key = opts.key || state.routeKey;
  if (state.route.name !== 'sources') return false;
  await refreshSourceTestJobs(opts.signal);
  if (state.routeKey !== key) return false;
  const items = await fetchSourcesItems(opts.signal);
  if (state.routeKey !== key) return false;
  replaceContentPreservingFocus(dom.routeView, buildSourcesPage(items));
  if (anySourceTestActive()) {
    if (state.pollTimer === null) setPolling(pollSourcesOnce);
  } else {
    stopPolling();
  }
  return true;
}

async function pollSourcesOnce() {
  const key = state.routeKey;
  if (!state.route || state.route.name !== 'sources') { stopPolling(); return; }
  try {
    await reloadSourcesView({ key: key });
  } catch (err) {
    if (err && err.name === 'AbortError') return;
    if (handleFailure(err)) return;
    if (state.routeKey !== key) return;
    toast('实时刷新失败：' + (err && err.message ? err.message : String(err)), 'error');
    stopPolling();
  }
}

async function renderSources(route, ctx, content) {
  try {
    sourcePriorityClearState();
    state.sourcePriority.loading = true;
    await refreshSourceTestJobs(ctx.signal);
    if (ctx.seq !== state.renderSeq) return;
    const sourcesReq = fetchSourcesItems(ctx.signal);
    const priorityReq = api('GET', '/api/source-priority', { signal: ctx.signal });
    const results = await Promise.allSettled([sourcesReq, priorityReq]);
    if (ctx.seq !== state.renderSeq) return;
    const sourceRes = results[0];
    const priorityRes = results[1];
    if (sourceRes.status === 'rejected') {
      state.sourcePriority.loading = false;
      const err = sourceRes.reason;
      if (err && err.name === 'AbortError') return;
      if (handleFailure(err)) return;
      content.replaceChildren(errorBlock(err, function () { renderRoute({ nav: false }); }));
      return;
    }
    const items = sourceRes.value;
    if (priorityRes.status === 'fulfilled') {
      const model = adaptSourcePriorityPayload(priorityRes.value, null);
      if (model) applySourcePriorityModel(model);
      else sourcePriorityLoadFailure(new ApiError('服务端返回的来源优先度结构不符合契约（需要 routing/tags/cover/lyrics）。', { status: 200, code: 'invalid_source_priority' }));
    } else {
      const err = priorityRes.reason;
      if (err && err.name === 'AbortError') return;
      if (handleFailure(err)) return;
      sourcePriorityLoadFailure(err);
    }
    state.sourcePriority.loading = false;
    content.replaceChildren(buildSourcesPage(items));
    if (anySourceTestActive()) setPolling(pollSourcesOnce);
    else stopPolling();
  } catch (err) {
    state.sourcePriority.loading = false;
    if (err && err.name === 'AbortError') return;
    if (ctx.seq !== state.renderSeq) return;
    if (handleFailure(err)) return;
    content.replaceChildren(errorBlock(err, function () { renderRoute({ nav: false }); }));
  }
}

async function startSourceTest(provider, mode, btn) {
  const existing = state.sourceTests[provider];
  if (sourceTestActive(existing)) { toast('该来源已有测试任务进行中。', 'error'); return; }
  setButtonBusy(btn, true, '正在入队…');
  try {
    const resp = await api('POST', '/api/sources/' + encodeURIComponent(provider) + '/test', { body: { mode: mode } });
    const parsed = parseEnqueueResponse(resp);
    if (parsed.id === null) {
      throw new ApiError('服务端已接受测试请求，但响应中没有任务编号，无法跟踪状态。', { status: 0, code: 'missing_job_id' });
    }
    state.sourceTests[provider] = {
      provider: provider, mode: mode, jobId: parsed.id, state: parsed.state,
      workerStarted: parsed.workerStarted, lastError: parsed.lastError, result: parsed.result, pollError: ''
    };
  } catch (err) {
    if (!(err instanceof ApiError && (err.status === 401 || (err.status === 409 && err.code === 'notice_required')))) {
      state.sourceTests[provider] = {
        provider: provider, mode: mode, jobId: null, state: '', workerStarted: true,
        error: err && err.message ? err.message : String(err), lastError: '', result: null, pollError: ''
      };
    }
    if (!handleFailure(err)) {
      /* The card will render the real error text on the refresh below. */
    }
  } finally {
    if (btn && btn.isConnected) setButtonBusy(btn, false);
  }
  if (!state.session || !state.session.authenticated) return;
  try {
    await reloadSourcesView({ key: state.routeKey });
  } catch (err) {
    if (err && err.name === 'AbortError') return;
    if (handleFailure(err)) return;
    toast('刷新来源失败：' + (err && err.message ? err.message : String(err)), 'error');
  }
}

/* --------------------------------------------------------------------- runs */

async function fetchRunsAndJobs(signal) {
  const results = await Promise.allSettled([
    api('GET', '/api/runs?limit=50', signal ? { signal } : undefined),
    api('GET', '/api/jobs?limit=50', signal ? { signal } : undefined)
  ]);
  function normalizeResult(res) {
    if (res.status === 'fulfilled') {
      const d = isObj(res.value) ? res.value : {};
      return { items: asArray(d.items).filter(isObj), total: numOrNull(d.total), error: null };
    }
    return { items: [], total: null, error: res.reason };
  }
  return { runs: normalizeResult(results[0]), jobs: normalizeResult(results[1]) };
}
function consumeDataErrors(parts) {
  for (const part of parts) {
    if (!part || !part.error) continue;
    if (part.error && part.error.name === 'AbortError') return 'abort';
    if (handleFailure(part.error)) return 'handled';
  }
  return '';
}
function runStateChip(run) {
  const exit = str(run.exit_state);
  if (exit) return runExitChip(exit);
  const started = numOrNull(run.started_ns);
  const finished = numOrNull(run.finished_ns);
  if (started !== null && started > 0 && (finished === null || finished <= 0)) return roundChip('进行中', 'warn');
  return h('span', { class: 'muted', text: '—' });
}
function buildRunsPanel(part) {
  const panel = h('article', { class: 'panel section-gap' });
  const runs = asArray(part.items);
  panel.appendChild(panelHead('Runs', '运行记录',
    '执行记录：时间、触发、请求、写入、验证与错误；只显示服务端返回的 count',
    part.total !== null ? h('span', { class: 'chip', text: '共 ' + fmtInt(part.total) + ' 条' }) : null));
  if (part.error) {
    panel.appendChild(errorBlock(part.error, function () { renderRoute({ nav: false }); }));
    return panel;
  }
  if (!runs.length) {
    panel.appendChild(inlineEmpty('暂无运行记录。'));
    return panel;
  }
  const table = h('table', { class: 'data runs-table' });
  table.appendChild(h('thead', null, h('tr', null,
    h('th', { scope: 'col', text: '开始' }),
    h('th', { scope: 'col', text: '触发' }),
    h('th', { scope: 'col', text: '退出状态' }),
    h('th', { scope: 'col', class: 'num', text: '请求' }),
    h('th', { scope: 'col', class: 'num', text: '写入' }),
    h('th', { scope: 'col', class: 'num', text: '已验证' }),
    h('th', { scope: 'col', class: 'num', text: '验证失败' }),
    h('th', { scope: 'col', class: 'num', text: '已回滚' }),
    h('th', { scope: 'col', class: 'num', text: '恢复失败' }),
    h('th', { scope: 'col', class: 'num', text: '错误' }),
    h('th', { scope: 'col', text: '耗时' }),
    h('th', { scope: 'col', text: '详情' }))));
  const tbody = h('tbody');
  for (const run of runs) {
    const triggerCell = h('td', null, h('span', { class: 'trigger', text: str(run.trigger) || '—' }));
    if (run.dry_run === true) triggerCell.appendChild(h('span', { class: 'chip is-warn', style: { marginLeft: '6px' }, text: 'dry_run' }));
    const vf = numOrNull(run.verify_failed);
    const rb = numOrNull(run.rolled_back);
    const rf = numOrNull(run.restore_failed);
    const er = numOrNull(run.errors);
    const detailText = str(run.detail);
    const detailCell = h('td', { class: 'wrap-cell' });
    if (detailText) {
      detailCell.appendChild(h('details', null,
        h('summary', { text: '查看' }),
        h('p', { class: 'field-note', text: detailText })));
    } else {
      detailCell.appendChild(h('span', { class: 'muted', text: '—' }));
    }
    tbody.appendChild(h('tr', null,
      h('td', null, fullTime(numOrNull(run.started_ns))),
      triggerCell,
      h('td', null, runStateChip(run)),
      h('td', { class: 'num', text: fmtInt(numOrNull(run.requests)) }),
      h('td', { class: 'num', text: fmtInt(numOrNull(run.written)) }),
      h('td', { class: 'num', text: fmtInt(numOrNull(run.verified)) }),
      h('td', { class: 'num' + (vf !== null && vf > 0 ? ' error-text' : ''), text: fmtInt(vf) }),
      h('td', { class: 'num' + (rb !== null && rb > 0 ? ' error-text' : ''), text: fmtInt(rb) }),
      h('td', { class: 'num' + (rf !== null && rf > 0 ? ' error-text' : ''), text: fmtInt(rf) }),
      h('td', { class: 'num' + (er !== null && er > 0 ? ' error-text' : ''), text: fmtInt(er) }),
      h('td', { text: fmtElapsed(numOrNull(run.started_ns), numOrNull(run.finished_ns)) }),
      detailCell));
  }
  table.appendChild(tbody);
  panel.appendChild(h('div', { class: 'table-scroll' }, table));
  if (part.total !== null && part.total > runs.length) {
    panel.appendChild(h('p', { class: 'table-note' },
      svgIcon('clock', 'icon icon-sm'),
      h('span', { text: '接口 total=' + fmtInt(part.total) + '；本页请求 limit=50，当前显示最近 ' + fmtInt(runs.length) + ' 条。' })));
  }
  return panel;
}
function buildJobsPanel(part) {
  const panel = h('article', { class: 'panel section-gap' });
  const jobs = asArray(part.items);
  panel.appendChild(panelHead('Jobs', '任务队列',
    '队列项：状态、尝试次数与最近错误；入队不等于执行成功',
    part.total !== null ? h('span', { class: 'chip', text: '共 ' + fmtInt(part.total) + ' 条' }) : null));
  if (part.error) {
    panel.appendChild(errorBlock(part.error, function () { renderRoute({ nav: false }); }));
    return panel;
  }
  if (!jobs.length) {
    panel.appendChild(inlineEmpty('暂无任务。'));
    return panel;
  }
  const table = h('table', { class: 'data jobs-table' });
  table.appendChild(h('thead', null, h('tr', null,
    h('th', { scope: 'col', text: '任务' }),
    h('th', { scope: 'col', text: '类型' }),
    h('th', { scope: 'col', text: '状态' }),
    h('th', { scope: 'col', class: 'num', text: '优先级' }),
    h('th', { scope: 'col', text: '请求者' }),
    h('th', { scope: 'col', class: 'num', text: '尝试' }),
    h('th', { scope: 'col', text: '创建时间' }),
    h('th', { scope: 'col', text: '最近错误' }))));
  const tbody = h('tbody');
  for (const job of jobs) {
    const st = jobStateInfo(job.state);
    tbody.appendChild(h('tr', null,
      h('td', { class: 'nowrap', text: '#' + (job.id !== undefined && job.id !== null ? job.id : '—') }),
      h('td', { class: 'wrap-cell', text: str(job.kind) || '—' }),
      h('td', null, roundChip(st.label, st.tone)),
      h('td', { class: 'num', text: fmtInt(numOrNull(job.priority)) }),
      h('td', { class: 'wrap-cell', text: str(job.requested_by) || '—' }),
      h('td', { class: 'num', text: fmtInt(numOrNull(job.attempts)) }),
      h('td', null, fullTime(numOrNull(job.created_ns))),
      h('td', { class: 'wrap-cell' }, str(job.last_error)
        ? h('span', { class: 'error-text', text: job.last_error })
        : h('span', { class: 'muted', text: '—' }))));
  }
  table.appendChild(tbody);
  panel.appendChild(h('div', { class: 'table-scroll' }, table));
  if (part.total !== null && part.total > jobs.length) {
    panel.appendChild(h('p', { class: 'table-note' },
      svgIcon('clock', 'icon icon-sm'),
      h('span', { text: '接口 total=' + fmtInt(part.total) + '；本页请求 limit=50，当前显示最近 ' + fmtInt(jobs.length) + ' 条。' })));
  }
  panel.appendChild(h('p', { class: 'table-note' },
    svgIcon('warning', 'icon icon-sm'),
    h('span', { text: 'M1 契约未提供按 job/run 重试接口；失败原因在本表如实显示。需要再次执行时，请在首页重新入队 scan 或 scrape。' })));
  return panel;
}
function buildRunsPage(data) {
  const frag = document.createDocumentFragment();
  frag.appendChild(pageHead({
    eyebrow: 'Runs',
    title: '任务',
    lead: 'run 是执行记录，job 是队列项。存在 queued / running / verifying 任务或未结束的 run 时每 2 秒轮询，空闲时不轮询。'
  }));
  frag.appendChild(h('p', { class: 'scroll-hint', text: '窄屏可左右滑动运行/任务表查看请求、验证与错误列。' }));
  frag.appendChild(buildRunsPanel(data.runs));
  frag.appendChild(buildJobsPanel(data.jobs));
  return frag;
}
async function renderRuns(route, ctx, content) {
  let data;
  try {
    data = await fetchRunsAndJobs(ctx.signal);
  } catch (err) {
    if (err && err.name === 'AbortError') return;
    if (ctx.seq !== state.renderSeq) return;
    if (handleFailure(err)) return;
    content.replaceChildren(errorBlock(err, function () { renderRoute({ nav: false }); }));
    return;
  }
  if (ctx.seq !== state.renderSeq) return;
  const action = consumeDataErrors([data.runs, data.jobs]);
  if (action === 'abort' || action === 'handled') return;
  content.replaceChildren(buildRunsPage(data));
  if (runsHaveActive(data.runs.items) || jobsHaveActive(data.jobs.items)) setPolling(pollRunsOnce);
  else stopPolling();
}
async function pollRunsOnce() {
  const key = state.routeKey;
  if (!state.route || state.route.name !== 'runs') { stopPolling(); return; }
  let data;
  try {
    data = await fetchRunsAndJobs();
  } catch (err) {
    if (handleFailure(err)) return;
    if (state.routeKey !== key) return;
    toast('实时刷新失败：' + (err && err.message ? err.message : String(err)), 'error');
    stopPolling();
    return;
  }
  if (state.routeKey !== key) return;
  const action = consumeDataErrors([data.runs, data.jobs]);
  if (action === 'abort' || action === 'handled') return;
  if (data.runs.error && data.jobs.error) {
    const err = data.runs.error || data.jobs.error;
    toast('实时刷新失败：' + (err && err.message ? err.message : String(err)), 'error');
    stopPolling();
    return;
  }
  replaceContentPreservingFocus(dom.routeView, buildRunsPage(data));
  if (!(runsHaveActive(data.runs.items) || jobsHaveActive(data.jobs.items))) stopPolling();
}

/* ------------------------------------------------------------- preferences */

const PREF_TABS = [
  ['profiles', '配置档'],
  ['appearance', '主题与外观'],
  ['home', '首页布局'],
  ['views', '保存视图'],
  ['track', '曲目详情']
];

function prefsTabIsValid(tab) {
  return PREF_TABS.some(function (x) { return x[0] === tab; });
}
function profileErrorText(err) {
  if (!err) return '未知错误';
  let text = err.message || String(err);
  if (err.details && isObj(err.details)) {
    const bits = [];
    if (err.details.rule) bits.push('规则 ' + err.details.rule);
    if (err.details.field) bits.push('字段 ' + err.details.field);
    if (bits.length) text += '（' + bits.join(' · ') + '）';
  }
  if (err instanceof ApiError && err.code && !text) text = err.code;
  return text;
}
function showPrefError(el, err) {
  if (!el) return;
  el.hidden = false;
  el.textContent = err ? profileErrorText(err) : '';
}
function clearPrefError(el) {
  if (!el) return;
  el.hidden = true;
  el.textContent = '';
}
function profileSourceText() {
  if (state.themeSource === 'server') return '服务端配置档';
  if (state.themeSource === 'server-boot') return '服务端首屏主题（配置档接口不可用）';
  return '本机临时主题（服务端配置档不可用）';
}
function profileSourceTone() {
  return state.themeSource === 'server' ? 'ok' : 'warn';
}
function profileInitial(name) {
  const s = String(name || 'N').trim();
  return s ? s.charAt(0).toUpperCase() : 'N';
}
function profileAvatarNode(profile, cls) {
  const box = h('span', { class: cls || 'profile-avatar', 'aria-hidden': 'true' });
  const url = profileAssetUrl(profile, 'avatar');
  if (url) {
    const img = h('img', { src: url, alt: '' });
    img.addEventListener('error', function () { replaceChildrenSafe(box, document.createTextNode(profileInitial(profile && profile.name))); });
    box.appendChild(img);
  } else {
    box.textContent = profileInitial(profile && profile.name);
  }
  return box;
}
function replaceProfileInState(updated) {
  if (!isObj(updated)) return;
  state.profile = updated;
  const idx = state.profiles.items.findIndex(function (p) { return String(p.id) === String(updated.id); });
  if (idx !== -1) state.profiles.items[idx] = updated;
  else if (updated.id !== null && updated.id !== undefined) state.profiles.items.push(updated);
}
async function refreshProfileStateAndRender(okText) {
  await loadProfiles();
  if (okText) toast(okText, 'ok');
  await renderRoute({ nav: false });
}
function profileCardActionsBusy(card, busy) {
  $$('button, input, a', card).forEach(function (el) { if (el.tagName !== 'A') el.disabled = busy; });
}

function buildProfileManager() {
  const frag = document.createDocumentFragment();
  const available = state.profiles.available;
  if (!available) {
    const err = state.profiles.error;
    const box = h('div', { class: 'availability is-off', id: 'profilesUnavailable' });
    box.appendChild(h('strong', { text: '配置档接口不可用' }));
    if (err) {
      box.appendChild(h('div', { text: 'GET /api/profiles → HTTP ' + (err.status || '—') + (err.code ? ' / ' + err.code : '') + '：' + (err.message || '') }));
    } else {
      box.appendChild(h('div', { text: '服务端未返回可用的配置档列表；页面没有伪造任何配置档。' }));
    }
    box.appendChild(h('div', { style: { marginTop: '6px' }, text: '外观编辑仍可在“主题与外观”分区进行，但只会保存为本机临时主题并明确标记；不会伪装成服务端配置档。' }));
    const retry = h('button', { class: 'btn-ghost btn-sm', type: 'button', style: { marginTop: '10px' } }, '重新读取配置档');
    retry.addEventListener('click', async function () {
      retry.disabled = true;
      await loadProfiles();
      renderRoute({ nav: false });
    });
    box.appendChild(retry);
    frag.appendChild(box);
    return frag;
  }
  if (!state.profiles.items.length) {
    frag.appendChild(h('div', { class: 'availability' },
      h('strong', { text: '服务端返回 0 个配置档' }),
      h('div', { text: '没有可显示的配置档；本页不会创建或猜测一个默认配置档。' })));
    return frag;
  }
  const newBlock = h('section', { class: 'pref-subcard', 'aria-labelledby': 'newProfileTitle' });
  newBlock.appendChild(h('h2', { id: 'newProfileTitle', text: '新建 / 导入' }));
  const newForm = h('form', { class: 'pref-inline-form', id: 'newProfileForm', novalidate: true });
  const nameInput = h('input', { class: 'input', id: 'newProfileName', type: 'text', maxlength: '80', placeholder: '新配置档名称', 'aria-label': '新配置档名称', required: true });
  const newBtn = h('button', { class: 'btn-primary btn-sm', type: 'submit' }, '新建配置档');
  newForm.appendChild(nameInput);
  newForm.appendChild(newBtn);
  newForm.addEventListener('submit', async function (ev) {
    ev.preventDefault();
    if (blockUnsavedPrefsDraft()) return;
    const name = nameInput.value.trim();
    if (!name) { showPrefError(errors, new Error('请输入配置档名称。')); return; }
    clearPrefError(errors);
    setButtonBusy(newBtn, true, '正在创建…');
    try {
      await createProfile(name);
      await refreshProfileStateAndRender('配置档已创建；它不会自动激活。');
    } catch (err) {
      if (!handleFailure(err)) showPrefError(errors, err);
      if (newBtn.isConnected) setButtonBusy(newBtn, false);
    }
  });
  newBlock.appendChild(newForm);

  const importDetails = h('details', { class: 'pref-details' });
  importDetails.appendChild(h('summary', { text: '导入配置档 JSON（只导入展示偏好）' }));
  const importInput = h('input', { class: 'input', id: 'importProfileFile', type: 'file', accept: 'application/json,.json' });
  importDetails.appendChild(importInput);
  importDetails.appendChild(h('p', { class: 'pref-note', text: '导入由服务端严格校验，只创建新的非默认配置档；不会导入 token、路径、源规则或曲库数据，也不会自动激活。' }));
  importInput.addEventListener('change', async function () {
    const file = importInput.files && importInput.files[0];
    if (!file) return;
    if (blockUnsavedPrefsDraft()) { importInput.value = ''; return; }
    clearPrefError(errors);
    try {
      const text = await file.text();
      let doc;
      try { doc = JSON.parse(text); } catch (err) { throw new Error('文件不是合法 JSON：' + err.message); }
      importInput.disabled = true;
      await importProfile(doc);
      importInput.value = '';
      await refreshProfileStateAndRender('配置档已导入；它不会自动激活。');
    } catch (err) {
      importInput.disabled = false;
      importInput.value = '';
      if (!handleFailure(err)) showPrefError(errors, err);
    }
  });
  newBlock.appendChild(importDetails);

  const refreshBtn = h('button', { class: 'btn-ghost btn-sm', type: 'button', id: 'refreshProfilesBtn' }, svgIcon('refresh', 'icon icon-sm'), '刷新列表');
  refreshBtn.addEventListener('click', async function () {
    if (blockUnsavedPrefsDraft()) return;
    refreshBtn.disabled = true;
    await loadProfiles();
    await renderRoute({ nav: false });
  });
  newBlock.appendChild(h('div', { class: 'btn-row', style: { marginTop: '10px' } }, refreshBtn));
  frag.appendChild(newBlock);

  const errors = h('p', { class: 'form-error', id: 'profilesError', role: 'alert', hidden: true });
  frag.appendChild(errors);

  const count = state.profiles.items.length;
  const list = h('section', { class: 'pref-profiles', 'aria-label': '配置档列表' });
  list.appendChild(h('div', { class: 'pref-section-head' },
    h('h2', { text: '配置档（' + count + '）' }),
    h('p', { class: 'pref-note', text: '配置档只影响呈现与操作习惯，不改变登录态、权限、数据口径、源规则或写入策略。' })));
  for (const p of state.profiles.items) {
    const card = h('article', { class: 'profile-card' + (p.is_active ? ' is-active' : '') + (p.is_default ? ' is-default' : '') });
    const head = h('div', { class: 'profile-card-head' },
      profileAvatarNode({ name: p.name, assets: p.data && p.data.theme && p.data.theme.avatar ? p.assets : null }, 'profile-avatar'),
      h('div', { class: 'profile-card-title' },
        h('h3', { text: p.name }),
        h('div', { class: 'profile-badges' },
          p.is_default ? h('span', { class: 'chip is-ok', text: '默认' }) : null,
          p.is_active ? h('span', { class: 'chip', text: '当前启用' }) : null,
          h('span', { class: 'chip mono', text: '#' + (p.id === null ? '—' : p.id) }))));
    card.appendChild(head);

    const actions = h('div', { class: 'profile-actions' });
    const actionButtons = {};
    if (!p.is_active) {
      const b = h('button', { class: 'btn-primary btn-sm', type: 'button' }, '激活');
      b.addEventListener('click', async function () {
        if (blockUnsavedPrefsDraft()) return;
        profileCardActionsBusy(card, true);
        try { await activateProfile(p.id); toast('已切换到配置档“' + p.name + '”；只改变呈现。', 'ok'); }
        catch (err) { profileCardActionsBusy(card, false); if (!handleFailure(err)) showPrefError(errors, err); }
      });
      actionButtons.activate = b;
      actions.appendChild(b);
    }
    if (!p.is_default) {
      const b = h('button', { class: 'btn-ghost btn-sm', type: 'button' }, '设为默认');
      b.addEventListener('click', async function () {
        if (blockUnsavedPrefsDraft()) return;
        profileCardActionsBusy(card, true);
        try {
          await api('PUT', '/api/profiles/' + encodeURIComponent(p.id), { body: { is_default: true } });
          await refreshProfileStateAndRender('已设为默认配置档。');
        } catch (err) { profileCardActionsBusy(card, false); if (!handleFailure(err)) showPrefError(errors, err); }
      });
      actionButtons.default = b;
      actions.appendChild(b);
    }
    const cloneBtn = h('button', { class: 'btn-ghost btn-sm', type: 'button' }, '克隆');
    cloneBtn.addEventListener('click', async function () {
      if (blockUnsavedPrefsDraft()) return;
      profileCardActionsBusy(card, true);
      try { await cloneProfile(p.id); await refreshProfileStateAndRender('已克隆配置档；新配置档不会自动激活。'); }
      catch (err) { profileCardActionsBusy(card, false); if (!handleFailure(err)) showPrefError(errors, err); }
    });
    actions.appendChild(cloneBtn);

    const exportBtn = h('button', { class: 'btn-ghost btn-sm', type: 'button' }, '导出');
    exportBtn.addEventListener('click', async function () {
      if (blockUnsavedPrefsDraft()) return;
      exportBtn.disabled = true;
      try {
        const doc = await exportProfile(p.id);
        downloadJson(doc, 'lyra-profile-' + (p.id === null ? 'x' : p.id) + '.json');
        toast('配置档 JSON 已导出（不含资产二进制、token、路径或源规则）。', 'ok');
      } catch (err) { if (!handleFailure(err)) showPrefError(errors, err); }
      finally { if (exportBtn.isConnected) exportBtn.disabled = false; }
    });
    actions.appendChild(exportBtn);

    const resetBtn = h('button', { class: 'btn-ghost btn-sm', type: 'button' }, '重置');
    resetBtn.addEventListener('click', async function () {
      if (blockUnsavedPrefsDraft()) return;
      if (!window.confirm('重置配置档“' + p.name + '”的所有展示偏好？名称与默认标记保留；背景/头像资产会被移除。')) return;
      profileCardActionsBusy(card, true);
      try { await resetProfile(p.id); await refreshProfileStateAndRender('配置档已重置为默认展示偏好。'); }
      catch (err) { profileCardActionsBusy(card, false); if (!handleFailure(err)) showPrefError(errors, err); }
    });
    actions.appendChild(resetBtn);

    const canDelete = !p.is_default && count > 1;
    const delBtn = h('button', { class: 'btn-ghost btn-sm', type: 'button', disabled: !canDelete, title: p.is_default ? '默认配置档不可删除' : (count <= 1 ? '最后一个配置档不可删除' : '删除配置档') }, '删除');
    if (canDelete) delBtn.addEventListener('click', async function () {
      if (blockUnsavedPrefsDraft()) return;
      if (!window.confirm('删除配置档“' + p.name + '”？其展示数据和头像/背景资产会被删除；不会影响其它配置档。')) return;
      profileCardActionsBusy(card, true);
      try { await deleteProfile(p.id); await refreshProfileStateAndRender('配置档已删除。'); }
      catch (err) { profileCardActionsBusy(card, false); if (!handleFailure(err)) showPrefError(errors, err); }
    });
    actions.appendChild(delBtn);
    card.appendChild(actions);

    const renameDetails = h('details', { class: 'pref-details' });
    renameDetails.appendChild(h('summary', { text: '改名' }));
    const renameForm = h('form', { class: 'pref-inline-form', novalidate: true });
    const renameInput = h('input', { class: 'input', type: 'text', maxlength: '80', value: p.name, 'aria-label': '配置档新名称', required: true });
    const renameBtn = h('button', { class: 'btn-primary btn-sm', type: 'submit' }, '保存名称');
    renameForm.appendChild(renameInput);
    renameForm.appendChild(renameBtn);
    renameForm.addEventListener('submit', async function (ev) {
      ev.preventDefault();
      if (blockUnsavedPrefsDraft()) return;
      const name = renameInput.value.trim();
      if (!name) { showPrefError(errors, new Error('配置档名称不能为空。')); return; }
      clearPrefError(errors);
      setButtonBusy(renameBtn, true, '正在保存…');
      try {
        await api('PUT', '/api/profiles/' + encodeURIComponent(p.id), { body: { name: name } });
        await refreshProfileStateAndRender('配置档名称已更新。');
      } catch (err) { if (!handleFailure(err)) showPrefError(errors, err); if (renameBtn.isConnected) setButtonBusy(renameBtn, false); }
    });
    renameDetails.appendChild(renameForm);
    card.appendChild(renameDetails);
    list.appendChild(card);
  }
  frag.appendChild(list);
  return frag;
}

function downloadJson(obj, filename) {
  const blob = new Blob([JSON.stringify(obj, null, 2)], { type: 'application/json' });
  const url = URL.createObjectURL(blob);
  const a = h('a', { href: url, download: filename, style: { display: 'none' } });
  document.body.appendChild(a);
  a.click();
  a.remove();
  setTimeout(function () { try { URL.revokeObjectURL(url); } catch (err) { /* ignore */ } }, 30 * 1000);
}

/* ------------------------------------------------------ theme/appearance tab */

function ensureThemeDraft() {
  if (state.themeDraft && state.themeDraftDirty) return;
  let baseline;
  if (state.profile && state.themeSource === 'server') baseline = normalizeTheme(state.profile.data.theme);
  else if (state.themeBaseline) baseline = normalizeTheme(state.themeBaseline);
  else baseline = normalizeTheme(state.ui);
  state.themeBaseline = baseline;
  state.themeDraft = deepClone(baseline);
  state.themeDraftDirty = false;
}
function previewThemeDraft() {
  state.ui = normalizeTheme(state.themeDraft);
  state.themeDraftDirty = true;
  syncUiControls();
}
function markThemeCustom() {
  /* The bigscreen preset carries the chrome layout (hidden nav, larger
     spacing). Tuning colors/fonts under it must not silently drop that layout;
     select the explicit “custom” preset when leaving big-screen presentation. */
  if (state.themeDraft && state.themeDraft.preset === 'bigscreen') return;
  if (state.themeDraft && state.themeDraft.preset !== 'custom') {
    state.themeDraft.preset = 'custom';
    updateAppearancePresetState();
  }
}
function updateAppearancePresetState() {
  if (!isObj(state.themeDraft)) return;
  $$('[data-theme-preset]').forEach(function (btn) {
    const p = btn.getAttribute('data-theme-preset');
    btn.setAttribute('aria-pressed', state.themeDraft.preset === p ? 'true' : 'false');
  });
}
function saveThemeDraftLocal() {
  const normalized = normalizeTheme(state.themeDraft);
  state.ui = normalized;
  state.themeSource = 'local';
  state.themeBaseline = normalizeTheme(normalized);
  state.themeDraft = deepClone(normalized);
  state.themeDraftDirty = false;
  saveLocalTheme(normalized);
  applyThemeToRoot(normalized);
  updateProfileChrome();
  toast('已保存为本机临时主题；服务端配置档不可用，未做服务端校验。', 'ok');
}
function themeEditorSetPreset(presetId) {
  if (presetId === 'custom') {
    state.themeDraft.preset = 'custom';
  } else {
    const t = themePresetData(presetId);
    state.themeDraft = t;
  }
  previewThemeDraft();
  renderPrefsTabBody();
}
function buildAppearanceTab() {
  ensureThemeDraft();
  const frag = document.createDocumentFragment();
  const localOnly = !(state.profile && state.themeSource === 'server');
  const source = h('div', { class: 'pref-source' },
    h('span', { class: 'round ' + (profileSourceTone() === 'ok' ? 'is-ok' : 'is-warn') },
      svgIcon(profileSourceTone() === 'ok' ? 'check' : 'warning', 'icon icon-sm'),
      h('span', { text: localOnly ? '本机临时主题（服务端配置档未提供）' : '编辑服务端配置档：' + (state.profile ? state.profile.name : '') })),
    state.themeDraftDirty ? h('span', { class: 'chip is-warn', text: '有未保存的外观草稿' }) : null);
  frag.appendChild(source);
  if (localOnly) {
    frag.appendChild(h('p', { class: 'pref-note', text: '当前配置档接口不可用：这里的修改只写入本浏览器 localStorage，不会被当作服务端真源；保存后会明确标记为“本机临时主题”。服务端配置档恢复后，服务端注入的主题会重新成为首屏真源。' }));
  } else {
    frag.appendChild(h('p', { class: 'pref-note', text: '修改会立即应用到当前页面作为预览；只有点击“保存外观”才会写入服务端配置档并经过服务端严格校验（背景对比度、字号下限、颜色格式等）。' }));
  }

  const errorBox = h('p', { class: 'form-error', id: 'themeError', role: 'alert', hidden: true });
  frag.appendChild(errorBox);

  /* presets */
  const presetPanel = h('section', { class: 'pref-card' });
  presetPanel.appendChild(h('div', { class: 'pref-card-head' },
    h('div', null, h('span', { class: 'eyebrow', text: 'Presets' }), h('h2', { text: '主题预设' })),
    state.themeDraftDirty ? h('span', { class: 'chip is-warn', text: '预览中 · 未保存' }) : null));
  const presetGrid = h('div', { class: 'option-grid preset-grid' });
  for (const preset of THEME_PRESET_OPTIONS) {
    const btn = h('button', { class: 'option-card', type: 'button', 'data-theme-preset': preset.id, 'aria-pressed': state.themeDraft.preset === preset.id ? 'true' : 'false' }, h('span', { class: 'theme-preview ' + preset.preview, 'aria-hidden': 'true' }), h('span', null, h('strong', { text: preset.label }), h('small', { text: preset.hint })));
    btn.addEventListener('click', function () { themeEditorSetPreset(preset.id); });
    presetGrid.appendChild(btn);
  }
  presetPanel.appendChild(presetGrid);
  frag.appendChild(presetPanel);

  /* mode, colors */
  const colorPanel = h('section', { class: 'pref-card' });
  colorPanel.appendChild(h('h2', { text: '颜色与明暗' }));
  const modeRow = h('div', { class: 'pref-block' });
  modeRow.appendChild(h('h3', { text: '明暗' }));
  const modeGroup = h('div', { class: 'segmented', role: 'group', 'aria-label': '明暗模式' });
  [['light', '浅色'], ['dark', '深色'], ['system', '跟随系统']].forEach(function (opt) {
    const b = h('button', { type: 'button', 'data-theme-mode-opt': opt[0], 'aria-pressed': state.themeDraft.mode === opt[0] ? 'true' : 'false' }, opt[1]);
    b.addEventListener('click', function () {
      state.themeDraft.mode = opt[0];
      if (opt[0] === 'system') {
        state.themeDraft.background.type = 'preset';
        state.themeDraft.background.value = 'ikb';
        state.themeDraft.background.asset = '';
      }
      markThemeCustom();
      previewThemeDraft();
      renderPrefsTabBody();
    });
    modeGroup.appendChild(b);
  });
  modeRow.appendChild(modeGroup);
  colorPanel.appendChild(modeRow);
  colorRow(colorPanel, 'primary', '主色', '交互色/按钮与强调');
  colorRow(colorPanel, 'accent', '强调色', '次级图表与装饰');
  frag.appendChild(colorPanel);

  /* background */
  const bg = state.themeDraft.background;
  const bgPanel = h('section', { class: 'pref-card' });
  bgPanel.appendChild(h('h2', { text: '背景' }));
  const bgGrid = h('div', { class: 'form-grid' });
  const bgTypeField = h('div', { class: 'form-field' });
  bgTypeField.appendChild(h('label', { class: 'form-label', for: 'themeBgType', text: '背景类型' }));
  const bgType = h('select', { class: 'input', id: 'themeBgType' });
  [['preset', '预设'], ['gradient', '渐变'], ['solid', '纯色'], ['image', '本地上传']].forEach(function (opt) {
    bgType.appendChild(h('option', { value: opt[0], selected: bg.type === opt[0], text: opt[1] }));
  });
  bgTypeField.appendChild(bgType);
  bgGrid.appendChild(bgTypeField);
  const bgData = backgroundChoices();
  if (bg.type === 'solid') {
    const f = h('div', { class: 'form-field' });
    f.appendChild(h('label', { class: 'form-label', for: 'themeBgSolid', text: '纯色' }));
    const solidInput = h('input', { class: 'input', id: 'themeBgSolid', type: 'color', value: isHexColor(bg.value) ? bg.value : '#F6F8FF' });
    solidInput.addEventListener('input', function () {
      state.themeDraft.background.value = solidInput.value;
      markThemeCustom();
      previewThemeDraft();
    });
    f.appendChild(solidInput);
    bgGrid.appendChild(f);
  } else if (bg.type === 'gradient' || bg.type === 'preset') {
    const list = bg.type === 'gradient' ? bgData.gradients : bgData.presets;
    const f = h('div', { class: 'form-field' });
    f.appendChild(h('label', { class: 'form-label', for: 'themeBgValue', text: bg.type === 'gradient' ? '渐变预设' : '背景预设' }));
    const sel = h('select', { class: 'input', id: 'themeBgValue' });
    let found = false;
    for (const item of list) {
      if (item.id === bg.value) found = true;
      sel.appendChild(h('option', { value: item.id, selected: item.id === bg.value, text: item.label || item.id }));
    }
    if (!found) sel.appendChild(h('option', { value: bg.value, selected: true, text: '当前值：' + bg.value }));
    sel.addEventListener('change', function () {
      state.themeDraft.background.value = sel.value;
      markThemeCustom();
      previewThemeDraft();
    });
    f.appendChild(sel);
    bgGrid.appendChild(f);
  }
  bgPanel.appendChild(bgGrid);
  if (bg.type === 'image') {
    const cur = state.profile ? profileAssetUrl(state.profile, 'background') : '';
    const imgBox = h('div', { class: 'pref-bg-preview' });
    if (cur) imgBox.appendChild(h('img', { src: cur, alt: '当前背景缩略图' }));
    else imgBox.appendChild(h('span', { class: 'muted', text: '尚未上传背景图' }));
    bgPanel.appendChild(imgBox);
    const file = h('input', { class: 'input', id: 'themeBgFile', type: 'file', accept: 'image/jpeg,image/png,image/webp', disabled: localOnly });
    bgPanel.appendChild(h('label', { class: 'form-label', for: 'themeBgFile', text: '上传背景图片（JPEG / PNG / WebP，≤5 MiB）' }));
    bgPanel.appendChild(file);
    bgPanel.appendChild(h('p', { class: 'pref-note', text: '上传会立即写入服务端并检查图片平均色与文字对比度；不通过会显示服务端真实错误。背景图仅用于当前 profile 的背景引用。' }));
    file.addEventListener('change', function () { uploadThemeAsset('background', file, errorBox); });
  } else {
    bgPanel.appendChild(h('p', { class: 'pref-note', text: '选择“本地上传”后可上传一张背景图片；上传前预览会使用当前已保存的背景。' }));
  }
  if (bg.type === 'image' && localOnly) bgPanel.appendChild(h('p', { class: 'pref-note', text: '本机临时主题模式不支持上传（需要服务端配置档与资产接口）。' }));
  frag.appendChild(bgPanel);

  /* glass, density */
  const surfacePanel = h('section', { class: 'pref-card' });
  surfacePanel.appendChild(h('h2', { text: '毛玻璃、密度与版式' }));
  const glassBlock = h('div', { class: 'pref-block' });
  glassBlock.appendChild(h('h3', { text: '毛玻璃强度（' + Math.round(state.themeDraft.glass.strength * 100) + '%）' }));
  const glassRange = h('input', { type: 'range', min: '0', max: '100', step: '1', value: String(Math.round(state.themeDraft.glass.strength * 100)), 'aria-label': '毛玻璃强度百分比' });
  glassBlock.appendChild(glassRange);
  const glassTargets = h('div', { class: 'pref-check-grid' });
  for (const [id, label] of GLASS_TARGETS) {
    const cb = h('input', { type: 'checkbox', id: 'glass-' + id, checked: state.themeDraft.glass.targets.indexOf(id) !== -1 });
    glassTargets.appendChild(h('label', { class: 'inline-check', for: 'glass-' + id }, cb, h('span', { text: label })));
    cb.addEventListener('change', function () {
      const set = state.themeDraft.glass.targets.filter(function (x) { return x !== id; });
      if (cb.checked) set.push(id);
      state.themeDraft.glass.targets = set;
      markThemeCustom(); previewThemeDraft(); renderPrefsTabBody();
    });
  }
  glassBlock.appendChild(glassTargets);
  surfacePanel.appendChild(glassBlock);
  glassRange.addEventListener('input', function () {
    state.themeDraft.glass.strength = Math.max(0, Math.min(1, Number(glassRange.value) / 100));
    markThemeCustom(); previewThemeDraft();
    const label = glassBlock.querySelector('h3'); if (label) label.textContent = '毛玻璃强度（' + glassRange.value + '%）';
  });

  const densityBlock = h('div', { class: 'pref-block' });
  densityBlock.appendChild(h('h3', { text: '密度' }));
  const densityGroup = h('div', { class: 'segmented', role: 'group', 'aria-label': '界面密度' });
  [['comfortable', '舒适'], ['compact', '紧凑']].forEach(function (opt) {
    const b = h('button', { type: 'button', 'data-theme-density-opt': opt[0], 'aria-pressed': state.themeDraft.density === opt[0] ? 'true' : 'false' }, opt[1]);
    b.addEventListener('click', function () { state.themeDraft.density = opt[0]; markThemeCustom(); previewThemeDraft(); renderPrefsTabBody(); });
    densityGroup.appendChild(b);
  });
  densityBlock.appendChild(densityGroup);
  surfacePanel.appendChild(densityBlock);

  const radiusBlock = h('div', { class: 'pref-block' });
  radiusBlock.appendChild(h('h3', { text: '圆角档（只使用 24 / 28 / 999 三档）' }));
  const radiusGroup = h('div', { class: 'segmented', role: 'group', 'aria-label': '圆角档' });
  [['card', '卡片 24 / 弹层 28'], ['dialog', '28 / 28'], ['pill', '胶囊 999']].forEach(function (opt) {
    const b = h('button', { type: 'button', 'data-theme-radius-opt': opt[0], 'aria-pressed': state.themeDraft.radius === opt[0] ? 'true' : 'false' }, opt[1]);
    b.addEventListener('click', function () { state.themeDraft.radius = opt[0]; markThemeCustom(); previewThemeDraft(); renderPrefsTabBody(); });
    radiusGroup.appendChild(b);
  });
  radiusBlock.appendChild(radiusGroup);
  surfacePanel.appendChild(radiusBlock);
  frag.appendChild(surfacePanel);

  /* fonts */
  const fontPanel = h('section', { class: 'pref-card' });
  fontPanel.appendChild(h('h2', { text: '字号、行高与显示' }));
  const fontBlock = h('div', { class: 'pref-block' });
  fontBlock.appendChild(rangeField('字体缩放（90–120%）', 'themeFontScale', 90, 120, 1, state.themeDraft.font_scale, '%'));
  const bodyPx = h('div', { class: 'pref-field' });
  bodyPx.appendChild(h('label', { class: 'form-label', for: 'themeFontBody', text: '正文字号（12–24 px）' }));
  const bodyNum = h('input', { class: 'input', id: 'themeFontBody', type: 'number', min: '12', max: '24', step: '1', value: String(state.themeDraft.font_body_px) });
  bodyPx.appendChild(bodyNum);
  fontBlock.appendChild(bodyPx);
  const smallPx = h('div', { class: 'pref-field' });
  smallPx.appendChild(h('label', { class: 'form-label', for: 'themeFontSmall', text: '小字字号（11–18 px，且不大于正文）' }));
  const smallNum = h('input', { class: 'input', id: 'themeFontSmall', type: 'number', min: '11', max: '18', step: '1', value: String(state.themeDraft.font_small_px) });
  smallPx.appendChild(smallNum);
  fontBlock.appendChild(smallPx);
  fontBlock.appendChild(rangeField('行高（1.2–2.0）', 'themeLineHeight', 1.2, 2.0, 0.05, state.themeDraft.line_height, ''));
  fontPanel.appendChild(fontBlock);
  const displayBlock = h('div', { class: 'pref-block' });
  displayBlock.appendChild(h('h3', { text: '显示名与头像（仅界面显示，不是账号身份）' }));
  const nameLabel = h('label', { class: 'form-label', for: 'themeDisplayName', text: '显示名（最多 80 字符）' });
  const nameInput = h('input', { class: 'input', id: 'themeDisplayName', type: 'text', maxlength: '80', value: state.themeDraft.display_name || '' });
  displayBlock.appendChild(nameLabel);
  displayBlock.appendChild(nameInput);
  const avatarWrap = h('div', { class: 'pref-avatar-row' });
  const avatarPreview = profileAvatarNode({ name: state.themeDraft.display_name || (state.profile ? state.profile.name : 'N'), assets: state.themeDraft.avatar && state.profile ? state.profile.assets : null }, 'profile-avatar');
  avatarWrap.appendChild(avatarPreview);
  const avatarInput = h('input', { class: 'input', id: 'themeAvatarFile', type: 'file', accept: 'image/jpeg,image/png,image/webp', disabled: localOnly });
  const clearAvatar = h('button', { class: 'btn-ghost btn-sm', type: 'button', disabled: localOnly || !state.themeDraft.avatar }, '清除头像引用（保存后生效）');
  avatarWrap.appendChild(h('div', { class: 'grow' },
    h('label', { class: 'form-label', for: 'themeAvatarFile', text: '上传头像（JPEG / PNG / WebP，≤1 MiB）' }),
    avatarInput,
    h('p', { class: 'pref-note', text: '上传会立即写入服务端头像资产并设置 avatar=avatar；清除只移除配置引用，旧资产文件由服务端管理。' })));
  avatarWrap.appendChild(clearAvatar);
  displayBlock.appendChild(avatarWrap);
  avatarInput.addEventListener('change', function () { uploadThemeAsset('avatar', avatarInput, errorBox); });
  clearAvatar.addEventListener('click', function () {
    state.themeDraft.avatar = '';
    state.themeDraftDirty = true;
    previewThemeDraft();
    renderPrefsTabBody();
  });
  fontPanel.appendChild(displayBlock);
  frag.appendChild(fontPanel);

  /* actions */
  const actions = h('div', { class: 'pref-sticky-actions' });
  const saveBtn = h('button', { class: 'btn-primary', type: 'button', 'data-focus-key': 'theme-save' }, '保存外观');
  const discardBtn = h('button', { class: 'btn-ghost', type: 'button' }, '放弃修改');
  const resetBtn = h('button', { class: 'btn-ghost', type: 'button' }, '恢复默认外观（需保存）');
  const cloneBtn = h('button', { class: 'btn-ghost btn-sm', type: 'button' }, '复制为配置档');
  actions.appendChild(saveBtn);
  actions.appendChild(discardBtn);
  actions.appendChild(resetBtn);
  actions.appendChild(cloneBtn);
  frag.appendChild(actions);
  frag.appendChild(h('p', { class: 'pref-note', text: '服务端严格校验会拒绝未知字段、无效颜色、低对比度背景、超出范围的字号；错误会显示在本分区的红色提示中。没有自定义 raw CSS / JS，也没有任何外部字体或 CDN。' }));

  saveBtn.addEventListener('click', function () { saveThemeDraft(saveBtn, errorBox); });
  discardBtn.addEventListener('click', function () {
    state.themeDraft = deepClone(state.themeBaseline);
    state.themeDraftDirty = false;
    state.ui = normalizeTheme(state.themeDraft);
    syncUiControls();
    toast('已放弃未保存的外观草稿。', 'info');
    renderPrefsTabBody();
  });
  resetBtn.addEventListener('click', function () {
    state.themeDraft = themePresetData('default');
    state.themeDraftDirty = true;
    previewThemeDraft();
    renderPrefsTabBody();
  });
  cloneBtn.addEventListener('click', async function () {
    if (blockUnsavedPrefsDraft()) return;
    if (!state.profile) { toast('当前没有服务端配置档可复制。', 'error'); return; }
    cloneBtn.disabled = true;
    try { await cloneProfile(state.profile.id); await refreshProfileStateAndRender('已复制当前配置档（包含展示偏好与资产）；新配置档不会自动激活。'); }
    catch (err) { if (!handleFailure(err)) showPrefError(errorBox, err); }
    finally { if (cloneBtn.isConnected) cloneBtn.disabled = false; }
  });

  /* interactions */
  function colorRow(panel, key, label, hint) {
    const block = h('div', { class: 'pref-block' });
    block.appendChild(h('h3', { text: label }));
    block.appendChild(h('p', { class: 'pref-note', text: hint }));
    const row = h('div', { class: 'color-row' });
    const color = h('input', { type: 'color', value: isHexColor(state.themeDraft[key]) ? state.themeDraft[key] : '#002FA7', 'aria-label': label + '颜色选择器' });
    const text = h('input', { class: 'input', type: 'text', maxlength: '7', value: state.themeDraft[key] || '', 'aria-label': label + '十六进制值', spellcheck: 'false' });
    color.addEventListener('input', function () {
      state.themeDraft[key] = color.value;
      text.value = color.value;
      markThemeCustom(); previewThemeDraft();
    });
    text.addEventListener('input', function () {
      state.themeDraft[key] = text.value;
      if (isHexColor(text.value)) color.value = text.value;
      markThemeCustom(); previewThemeDraft();
    });
    row.appendChild(color);
    row.appendChild(text);
    block.appendChild(row);
    panel.appendChild(block);
  }
  function rangeField(label, id, min, max, step, value, unit) {
    const wrap = h('div', { class: 'pref-field' });
    wrap.appendChild(h('label', { class: 'form-label', for: id, text: label }));
    const row = h('div', { class: 'range-row' });
    const range = h('input', { type: 'range', id: id, min: String(min), max: String(max), step: String(step), value: String(value), 'aria-label': label });
    const out = h('output', { for: id, class: 'range-out', text: String(value) + unit });
    range.addEventListener('input', function () {
      const v = Number(range.value);
      if (id === 'themeFontScale') state.themeDraft.font_scale = v;
      else if (id === 'themeLineHeight') state.themeDraft.line_height = v;
      markThemeCustom(); previewThemeDraft();
      out.textContent = String(v) + unit;
    });
    row.appendChild(range); row.appendChild(out);
    wrap.appendChild(row);
    return wrap;
  }
  bodyNum.addEventListener('input', function () {
    state.themeDraft.font_body_px = bodyNum.value === '' ? null : Number(bodyNum.value);
    markThemeCustom(); previewThemeDraft();
  });
  smallNum.addEventListener('input', function () {
    state.themeDraft.font_small_px = smallNum.value === '' ? null : Number(smallNum.value);
    markThemeCustom(); previewThemeDraft();
  });
  nameInput.addEventListener('input', function () {
    state.themeDraft.display_name = nameInput.value;
    state.themeDraftDirty = true;
    previewThemeDraft();
  });
  bgType.addEventListener('change', function () {
    const next = bgType.value;
    state.themeDraft.background.type = next;
    state.themeDraft.background.asset = next === 'image' ? 'background' : '';
    if (next === 'image') state.themeDraft.background.value = '';
    else if (next === 'solid') state.themeDraft.background.value = isHexColor(state.themeDraft.background.value) ? state.themeDraft.background.value : '#F6F8FF';
    else if (next === 'gradient') {
      const list = backgroundChoices().gradients;
      if (!list.some(function (x) { return x.id === state.themeDraft.background.value; })) state.themeDraft.background.value = list.length ? list[0].id : 'ikb';
    } else if (next === 'preset') {
      const list = backgroundChoices().presets;
      if (!list.some(function (x) { return x.id === state.themeDraft.background.value; })) state.themeDraft.background.value = 'ikb';
    }
    markThemeCustom(); previewThemeDraft(); renderPrefsTabBody();
  });
  return frag;
}
function backgroundChoices() {
  const b = state.profiles.registry && isObj(state.profiles.registry.backgrounds) ? state.profiles.registry.backgrounds : LOCAL_BACKGROUNDS;
  return {
    gradients: asArray(b.gradients).filter(function (x) { return isObj(x) && typeof x.id === 'string'; }),
    presets: asArray(b.presets).filter(function (x) { return isObj(x) && typeof x.id === 'string'; })
  };
}
async function saveThemeDraft(btn, errorBox) {
  clearPrefError(errorBox);
  if (!isObj(state.themeDraft)) return;
  const serverMode = !!(state.profile && state.themeSource === 'server');
  if (!serverMode) {
    saveThemeDraftLocal();
    renderPrefsTabBody();
    return;
  }
  /* Pass the actual draft values, not a coerced preview, so the server can
     reject invalid colours/font sizes/background contrast honestly. */
  const data = deepClone(state.profile.data);
  data.theme = themeSaveObject(state.themeDraft);
  if (btn) setButtonBusy(btn, true, '正在保存…');
  try {
    const updated = await saveProfileData(state.profile.id, data);
    replaceProfileInState(updated);
    state.themeSource = 'server';
    state.themeBaseline = normalizeTheme(updated.data.theme);
    state.themeDraft = deepClone(state.themeBaseline);
    state.themeDraftDirty = false;
    state.ui = normalizeTheme(updated.data.theme);
    syncUiControls();
    toast('外观已保存并通过服务端校验。', 'ok');
    renderPrefsTabBody();
  } catch (err) {
    if (!handleFailure(err)) showPrefError(errorBox, err);
    if (btn && btn.isConnected) setButtonBusy(btn, false);
  }
}
function themeSaveObject(t) {
  const d = isObj(t) ? t : state.themeDraft;
  const bg = isObj(d.background) ? d.background : {};
  const glass = isObj(d.glass) ? d.glass : {};
  return {
    preset: d.preset,
    mode: d.mode,
    primary: d.primary,
    accent: d.accent,
    background: { type: bg.type, value: bg.value, asset: bg.asset },
    glass: { strength: glass.strength, targets: Array.isArray(glass.targets) ? glass.targets.slice() : [] },
    density: d.density,
    font_scale: d.font_scale,
    font_body_px: d.font_body_px,
    font_small_px: d.font_small_px,
    line_height: d.line_height,
    radius: d.radius,
    display_name: d.display_name,
    avatar: d.avatar
  };
}
async function uploadThemeAsset(kind, input, errorBox) {
  const file = input.files && input.files[0];
  if (!file) return;
  clearPrefError(errorBox);
  if (!state.profile || state.themeSource !== 'server') {
    showPrefError(errorBox, new Error('当前没有可用的服务端配置档，不能上传资产。'));
    input.value = '';
    return;
  }
  const limits = state.profiles.registry && isObj(state.profiles.registry.limits) ? state.profiles.registry.limits : null;
  const max = kind === 'avatar' ? (limits && limits.avatar_bytes ? limits.avatar_bytes : 1048576) : (limits && limits.background_bytes ? limits.background_bytes : 5 * 1024 * 1024);
  if (file.size > max) {
    showPrefError(errorBox, new Error('文件超过 ' + (kind === 'avatar' ? '1 MiB' : '5 MiB') + ' 上限：' + fmtBytes(file.size)));
    input.value = '';
    return;
  }
  if (file.type && ['image/jpeg', 'image/png', 'image/webp'].indexOf(file.type) === -1) {
    showPrefError(errorBox, new Error('仅支持 JPEG / PNG / WebP；当前类型：' + file.type));
    input.value = '';
    return;
  }
  input.disabled = true;
  try {
    const updated = await uploadProfileAsset(state.profile.id, kind, file);
    replaceProfileInState(updated);
    state.themeSource = 'server';
    state.themeBaseline = normalizeTheme(updated.data.theme);
    if (kind === 'background') {
      state.themeDraft.background = deepClone(updated.data.theme.background);
    } else {
      state.themeDraft.avatar = updated.data.theme.avatar;
    }
    state.themeDraftDirty = !themeValuesEqual(state.themeDraft, state.themeBaseline);
    state.ui = normalizeTheme(state.themeDraft);
    syncUiControls();
    toast(kind === 'background' ? '背景已上传并附加到当前 profile。' : '头像已上传并附加到当前 profile。', 'ok');
    renderPrefsTabBody();
  } catch (err) {
    if (!handleFailure(err)) showPrefError(errorBox, err);
  } finally {
    if (input.isConnected) { input.disabled = false; input.value = ''; }
  }
}
function themeValuesEqual(a, b) {
  try { return JSON.stringify(themeSaveObject(a)) === JSON.stringify(themeSaveObject(b)); } catch (err) { return false; }
}

/* ---------------------------------------------- home layout / views / track */

function buildPrefsUnavailable(message) {
  return h('div', { class: 'availability is-off' },
    h('strong', { text: '需要服务端配置档' }),
    h('div', { text: message || '这一分区的设置保存在服务端配置档中；当前配置档接口不可用，本页不提供伪造的本地数据。' }));
}

function buildHomeLayoutTab() {
  return buildHomeLayoutEditor({ inPrefs: true });
}
function buildViewsPrefsTab() {
  return buildViewsManager();
}
function buildTrackPrefsTab() {
  return buildTrackPrefsSection();
}

function prefsTabContent(tab) {
  if (tab === 'profiles') return buildProfileManager();
  if (tab === 'appearance') return buildAppearanceTab();
  if (tab === 'home') {
    if (!state.profiles.available || !state.profile) return buildPrefsUnavailable();
    return buildHomeLayoutTab();
  }
  if (tab === 'views') {
    if (!state.profiles.available || !state.profile) return buildPrefsUnavailable();
    return buildViewsPrefsTab();
  }
  if (tab === 'track') {
    if (!state.profiles.available || !state.profile) return buildPrefsUnavailable();
    return buildTrackPrefsTab();
  }
  return buildProfileManager();
}
function renderPrefsTabBody() {
  const body = document.getElementById('prefsBody');
  if (!body) return;
  replaceContentPreservingFocus(body, prefsTabContent(state.prefsTab));
}
function switchPrefsTab(tab) {
  if (!prefsTabIsValid(tab)) return;
  state.prefsTab = tab;
  const q = new URLSearchParams(location.search);
  if (tab === 'profiles') q.delete('tab'); else q.set('tab', tab);
  history.replaceState({}, '', '/preferences' + (q.toString() ? '?' + q.toString() : ''));
  $$('[data-pref-tab]').forEach(function (b) {
    const on = b.getAttribute('data-pref-tab') === tab;
    b.setAttribute('aria-selected', on ? 'true' : 'false');
    b.setAttribute('tabindex', on ? '0' : '-1');
    b.classList.toggle('active', on);
  });
  renderPrefsTabBody();
  const panel = document.getElementById('prefsBody');
  if (panel) panel.setAttribute('aria-labelledby', 'prefTab-' + tab);
}

function buildPreferencesPage() {
  const frag = document.createDocumentFragment();
  const refreshBtn = h('button', { class: 'btn-ghost btn-sm', type: 'button' }, svgIcon('refresh', 'icon icon-sm'), '刷新配置档');
  refreshBtn.addEventListener('click', async function () {
    if (blockUnsavedPrefsDraft()) return;
    refreshBtn.disabled = true;
    await loadProfiles();
    await renderRoute({ nav: false });
  });
  frag.appendChild(pageHead({
    eyebrow: 'Preferences',
    title: '个性化',
    lead: '配置档只改变呈现与操作习惯，不改变登录态、权限、数据口径、源规则或写入/验证/回滚策略。',
    actions: refreshBtn
  }));
  const source = h('div', { class: 'pref-source', id: 'profileSourceRow' },
    h('span', { class: 'round ' + (profileSourceTone() === 'ok' ? 'is-ok' : 'is-warn') },
      svgIcon(profileSourceTone() === 'ok' ? 'check' : 'warning', 'icon icon-sm'),
      h('span', { text: profileSourceText() })),
    state.profile ? h('span', { class: 'muted', text: '当前配置档：' + state.profile.name }) : null);
  frag.appendChild(source);
  const tabs = h('div', { class: 'pref-tabs', role: 'tablist', 'aria-label': '个性化分区' });
  for (const [id, label] of PREF_TABS) {
    const on = state.prefsTab === id;
    const b = h('button', {
      class: 'pref-tab' + (on ? ' active' : ''), type: 'button', role: 'tab',
      id: 'prefTab-' + id, 'data-pref-tab': id,
      'aria-selected': on ? 'true' : 'false', 'aria-controls': 'prefsBody',
      tabindex: on ? '0' : '-1'
    }, label);
    b.addEventListener('click', function () { switchPrefsTab(id); });
    tabs.appendChild(b);
  }
  frag.appendChild(tabs);
  const body = h('div', { id: 'prefsBody', class: 'pref-body', role: 'tabpanel', 'aria-labelledby': 'prefTab-' + state.prefsTab });
  frag.appendChild(body);
  return frag;
}

async function renderPreferences(route, ctx, content) {
  const qtab = route.query.get('tab');
  if (qtab && prefsTabIsValid(qtab)) state.prefsTab = qtab;
  else if (!prefsTabIsValid(state.prefsTab)) state.prefsTab = 'profiles';
  if (state.prefsTab === 'appearance') ensureThemeDraft();
  content.replaceChildren(buildPreferencesPage());
  const body = document.getElementById('prefsBody');
  if (body) body.replaceChildren(prefsTabContent(state.prefsTab));
}


/* ------------------------------------------------- M4 section builders (next) */

function registryDefaultComponents() {
  const reg = state.profiles.registry && Array.isArray(state.profiles.registry.components) ? state.profiles.registry.components : [];
  const out = [];
  for (const meta of reg) {
    if (!isObj(meta) || !str(meta.id)) continue;
    const c = { id: str(meta.id), visible: meta.default_visible === true, span: Math.max(1, Math.min(3, numOrNull(meta.default_span) || 1)), title: '', time_range: 0, top_n: 0, source: '', view_id: '' };
    if (c.id === 'trend') c.time_range = 30;
    if (c.id === 'recent_runs' || c.id === 'review' || c.id === 'missing_cover_dirs') c.top_n = 5;
    out.push(c);
  }
  return out.length ? out : deepClone(HOME_COMPONENT_DEFAULT);
}
function ensureHomeDraft() {
  if (state.homeDraft && state.homeDraftDirty) return;
  const base = isObj(state.profile.data.home) ? state.profile.data.home : { mode: 'design', components: deepClone(HOME_COMPONENT_DEFAULT), refresh_seconds: 0 };
  state.homeDraft = { mode: base.mode === 'components' ? 'components' : 'design', components: deepClone(asArray(base.components)), refresh_seconds: Number(base.refresh_seconds) === 30 || Number(base.refresh_seconds) === 60 ? Number(base.refresh_seconds) : 0 };
  state.homeDraftDirty = false;
}
function homeDraftSaveData() {
  return { mode: state.homeDraft.mode === 'components' ? 'components' : 'design', components: deepClone(asArray(state.homeDraft.components)), refresh_seconds: Number(state.homeDraft.refresh_seconds) === 30 || Number(state.homeDraft.refresh_seconds) === 60 ? Number(state.homeDraft.refresh_seconds) : 0 };
}
function moveHomeComponent(id, dir) {
  if (!state.homeDraft) return;
  const arr = state.homeDraft.components;
  const idx = arr.findIndex(function (c) { return c.id === id; });
  const to = idx + dir;
  if (idx < 0 || to < 0 || to >= arr.length) return;
  const tmp = arr[idx]; arr[idx] = arr[to]; arr[to] = tmp;
  state.homeDraftDirty = true;
  renderPrefsTabBody();
}
function moveHomeComponentBefore(dragId, targetId) {
  if (!state.homeDraft || dragId === targetId) return;
  const arr = state.homeDraft.components;
  const from = arr.findIndex(function (c) { return c.id === dragId; });
  const to = arr.findIndex(function (c) { return c.id === targetId; });
  if (from < 0 || to < 0) return;
  const item = arr.splice(from, 1)[0];
  const targetIdx = arr.findIndex(function (c) { return c.id === targetId; });
  arr.splice(targetIdx < 0 ? arr.length : targetIdx, 0, item);
  state.homeDraftDirty = true;
  renderPrefsTabBody();
}
function buildHomeLayoutEditor() {
  ensureHomeDraft();
  const frag = document.createDocumentFragment();
  const source = h('div', { class: 'pref-source' },
    h('span', { class: 'round is-ok' }, svgIcon('check', 'icon icon-sm'), h('span', { text: '服务端配置档：' + (state.profile ? state.profile.name : '') })),
    state.homeDraftDirty ? h('span', { class: 'chip is-warn', text: '有未保存的首页布局草稿' }) : null);
  frag.appendChild(source);
  const errorBox = h('p', { class: 'form-error', id: 'homeLayoutError', role: 'alert', hidden: true });
  frag.appendChild(errorBox);

  const stylePanel = h('section', { class: 'pref-card' });
  stylePanel.appendChild(h('h2', { text: '首页样式' }));
  const styleField = h('div', { class: 'form-field' });
  styleField.appendChild(h('label', { class: 'form-label', for: 'homeMode', text: '选择首页样式' }));
  const modeSel = h('select', { class: 'input', id: 'homeMode' });
  [['design', '设计稿默认（design）'], ['components', '自定义组件编排（components）']].forEach(function (opt) {
    modeSel.appendChild(h('option', { value: opt[0], selected: state.homeDraft.mode === opt[0], text: opt[1] }));
  });
  modeSel.addEventListener('change', function () {
    state.homeDraft.mode = modeSel.value === 'components' ? 'components' : 'design';
    state.homeDraftDirty = true;
    renderPrefsTabBody();
  });
  styleField.appendChild(modeSel);
  styleField.appendChild(h('p', { class: 'pref-note', text: '设计稿默认使用固定信息结构（蓝色 hero、6 KPI、治理进度/字段覆盖、来源/需要处理、最近任务），并在底部追加 6 个 M4 扩展面板（actions、missing_cover_dirs、disk_cache、saved_view_counts、quick_actions、system_status）；扩展面板读取当前配置档中对应组件的标题/参数/显示配置，默认全显示。只有自定义组件编排才编辑下方组件的显示/隐藏、顺序、跨列与参数；切换样式不会丢失配置。' }));
  stylePanel.appendChild(styleField);
  frag.appendChild(stylePanel);

  if (state.homeDraft.mode === 'components') {
    frag.appendChild(h('p', { class: 'pref-note', text: '自定义组件编排：组件注册表由服务端定义；此处只决定显示/隐藏、顺序、跨列与受支持的参数；不会新增自定义组件、公式、静态数字或外链。首页只请求可见组件的聚合数据。' }));
  }

  const topPanel = h('section', { class: 'pref-card' });
  topPanel.appendChild(h('h2', { text: '刷新与轮询' }));
  const refreshField = h('div', { class: 'form-field' });
  refreshField.appendChild(h('label', { class: 'form-label', for: 'homeRefreshSeconds', text: '页面打开时的自动刷新间隔' }));
  const refreshSel = h('select', { class: 'input', id: 'homeRefreshSeconds' });
  [['0', '关闭（不轮询）'], ['30', '每 30 秒'], ['60', '每 60 秒']].forEach(function (opt) {
    refreshSel.appendChild(h('option', { value: opt[0], selected: String(state.homeDraft.refresh_seconds) === opt[0], text: opt[1] }));
  });
  refreshSel.addEventListener('change', function () { state.homeDraft.refresh_seconds = Number(refreshSel.value); state.homeDraftDirty = true; });
  refreshField.appendChild(refreshSel);
  refreshField.appendChild(h('p', { class: 'pref-note', text: '只在首页打开且页面可见时轮询；离开首页即清除定时器。设计稿默认与自定义组件编排都使用此设置；大屏布局由主题预设（大屏）控制，可配合 30/60 秒使用。任务运行期间仍按既有的 2 秒状态轮询。' }));
  topPanel.appendChild(refreshField);
  frag.appendChild(topPanel);

  const listPanel = h('section', { class: 'pref-card' });
  listPanel.appendChild(h('div', { class: 'pref-section-head' },
    h('h2', { text: '组件顺序与参数（拖拽或键盘上移/下移）' }),
    h('p', { class: 'pref-note', text: '跨列 1–3 在大屏三列网格中生效；窄屏自动堆叠。隐藏仍保留配置，节省的是数据请求。' })));
  const list = h('div', { class: 'home-edit-list' });
  let draggingId = null;
  state.homeDraft.components.forEach(function (c, idx) {
    const meta = componentMetaFor(c.id);
    const title = componentTitleOf(c, meta);
    const row = h('article', { class: 'home-edit-row' + (c.visible ? '' : ' is-hidden'), 'data-component-id': c.id });
    const drag = h('span', { class: 'home-drag-handle', draggable: 'true', title: '拖拽排序', 'aria-hidden': 'true' }, svgIcon('grip', 'icon'));
    drag.addEventListener('dragstart', function (ev) {
      draggingId = c.id;
      try { ev.dataTransfer.effectAllowed = 'move'; ev.dataTransfer.setData('text/plain', c.id); } catch (err) { /* ignore */ }
    });
    drag.addEventListener('dragend', function () { draggingId = null; });
    row.addEventListener('dragover', function (ev) { if (draggingId) ev.preventDefault(); });
    row.addEventListener('drop', function (ev) { ev.preventDefault(); const id = draggingId || (ev.dataTransfer && ev.dataTransfer.getData('text/plain')); if (id) moveHomeComponentBefore(id, c.id); });
    const head = h('div', { class: 'home-edit-head' },
      drag,
      h('div', { class: 'home-edit-title' }, h('h3', { text: title }), h('small', { class: 'muted', text: '服务端组件 ' + c.id + ' · ' + (meta && meta.description ? meta.description : '') })),
      h('div', { class: 'home-edit-order' },
        h('button', { class: 'icon-btn icon-btn-sm', type: 'button', 'data-focus-key': 'home-up-' + c.id, disabled: idx === 0, 'aria-label': '上移 ' + title, title: '上移' }, svgIcon('up', 'icon icon-sm')),
        h('button', { class: 'icon-btn icon-btn-sm', type: 'button', 'data-focus-key': 'home-down-' + c.id, disabled: idx === state.homeDraft.components.length - 1, 'aria-label': '下移 ' + title, title: '下移' }, svgIcon('down', 'icon icon-sm'))));
    const upBtn = head.querySelector('[data-focus-key="home-up-' + c.id + '"]');
    const downBtn = head.querySelector('[data-focus-key="home-down-' + c.id + '"]');
    upBtn.addEventListener('click', function () { moveHomeComponent(c.id, -1); });
    downBtn.addEventListener('click', function () { moveHomeComponent(c.id, 1); });
    row.appendChild(head);

    const fields = h('div', { class: 'home-edit-fields' });
    const visibleLabel = h('label', { class: 'inline-check', for: 'home-visible-' + c.id }, h('input', { type: 'checkbox', id: 'home-visible-' + c.id, checked: c.visible === true }), h('span', { text: '显示' }));
    visibleLabel.querySelector('input').addEventListener('change', function (ev) {
      c.visible = ev.target.checked; state.homeDraftDirty = true; row.classList.toggle('is-hidden', !c.visible);
    });
    fields.appendChild(visibleLabel);
    const aliasField = h('div', { class: 'form-field' });
    aliasField.appendChild(h('label', { class: 'form-label', for: 'home-title-' + c.id, text: '标题别名（可选）' }));
    const alias = h('input', { class: 'input', id: 'home-title-' + c.id, type: 'text', maxlength: '80', value: c.title || '', placeholder: title });
    alias.addEventListener('input', function () { c.title = alias.value; state.homeDraftDirty = true; });
    aliasField.appendChild(alias);
    fields.appendChild(aliasField);
    const spanField = h('div', { class: 'form-field' });
    spanField.appendChild(h('label', { class: 'form-label', for: 'home-span-' + c.id, text: '跨列（1–3）' }));
    const spanSel = h('select', { class: 'input', id: 'home-span-' + c.id });
    [1, 2, 3].forEach(function (n) { spanSel.appendChild(h('option', { value: String(n), selected: Number(c.span) === n, text: String(n) + ' 列' })); });
    spanSel.addEventListener('change', function () { c.span = Number(spanSel.value); state.homeDraftDirty = true; });
    spanField.appendChild(spanSel);
    fields.appendChild(spanField);
    const supports = meta && Array.isArray(meta.supports) ? meta.supports : [];
    if (supports.indexOf('time_range') !== -1) {
      const f = h('div', { class: 'form-field' });
      f.appendChild(h('label', { class: 'form-label', for: 'home-range-' + c.id, text: '时间范围' }));
      const sel = h('select', { class: 'input', id: 'home-range-' + c.id });
      [['0', '默认'], ['7', '7 天'], ['30', '30 天'], ['90', '90 天']].forEach(function (opt) { sel.appendChild(h('option', { value: opt[0], selected: String(Number(c.time_range) || 0) === opt[0], text: opt[1] })); });
      sel.addEventListener('change', function () { c.time_range = Number(sel.value); state.homeDraftDirty = true; });
      f.appendChild(sel);
      fields.appendChild(f);
    }
    if (supports.indexOf('top_n') !== -1) {
      const f = h('div', { class: 'form-field' });
      f.appendChild(h('label', { class: 'form-label', for: 'home-topn-' + c.id, text: 'Top N（0=默认，最多 20）' }));
      const num = h('input', { class: 'input', id: 'home-topn-' + c.id, type: 'number', min: '0', max: '20', step: '1', value: String(Number(c.top_n) || 0) });
      num.addEventListener('input', function () { c.top_n = num.value === '' ? 0 : Number(num.value); state.homeDraftDirty = true; });
      f.appendChild(num);
      fields.appendChild(f);
    }
    if (supports.indexOf('source') !== -1) {
      const f = h('div', { class: 'form-field' });
      f.appendChild(h('label', { class: 'form-label', for: 'home-source-' + c.id, text: '来源过滤（provider id，留空=全部）' }));
      const input = h('input', { class: 'input', id: 'home-source-' + c.id, type: 'text', maxlength: '64', value: c.source || '', placeholder: '例如 netease', pattern: '[a-z0-9_-]{0,64}', spellcheck: 'false' });
      input.addEventListener('input', function () { c.source = input.value; state.homeDraftDirty = true; });
      f.appendChild(input);
      fields.appendChild(f);
    }
    if (supports.indexOf('view_id') !== -1) {
      const f = h('div', { class: 'form-field' });
      f.appendChild(h('label', { class: 'form-label', for: 'home-view-' + c.id, text: '引用保存视图' }));
      const sel = h('select', { class: 'input', id: 'home-view-' + c.id });
      sel.appendChild(h('option', { value: '', selected: !c.view_id, text: '不使用（全部）' }));
      const views = Array.isArray(state.profile.data.views) ? state.profile.data.views : [];
      let found = !c.view_id;
      for (const v of views) {
        if (!isObj(v)) continue;
        if (String(v.id) === String(c.view_id)) found = true;
        sel.appendChild(h('option', { value: String(v.id), selected: String(v.id) === String(c.view_id), text: str(v.name) || str(v.id) }));
      }
      if (!found) sel.appendChild(h('option', { value: String(c.view_id), selected: true, text: '当前值（视图已不存在）：' + c.view_id }));
      sel.addEventListener('change', function () {
        if (!c.view_id && sel.value) c.view_id = sel.value;
        else c.view_id = sel.value;
        state.homeDraftDirty = true;
      });
      f.appendChild(sel);
      fields.appendChild(f);
    }
    if (!supports.length) fields.appendChild(h('span', { class: 'field-note', text: '该组件没有可配置参数。' }));
    row.appendChild(fields);
    list.appendChild(row);
  });
  listPanel.appendChild(list);
  listPanel.hidden = state.homeDraft.mode !== 'components';
  frag.appendChild(listPanel);

  const actions = h('div', { class: 'pref-sticky-actions' });
  const saveBtn = h('button', { class: 'btn-primary', type: 'button', 'data-focus-key': 'home-layout-save' }, '保存首页布局');
  const discardBtn = h('button', { class: 'btn-ghost', type: 'button' }, '放弃修改');
  const resetBtn = h('button', { class: 'btn-ghost', type: 'button' }, '恢复默认组件布局（需保存）');
  resetBtn.hidden = state.homeDraft.mode !== 'components';
  const homeLink = internalLink('/', '到首页查看', { class: 'btn-ghost btn-sm' }, 'arrow');
  actions.appendChild(saveBtn); actions.appendChild(discardBtn); actions.appendChild(resetBtn); actions.appendChild(homeLink);
  frag.appendChild(actions);
  frag.appendChild(h('p', {
    class: 'pref-note',
    text: state.homeDraft.mode === 'components'
      ? '保存前：组件标题与所有参数都保留为草稿；保存后首页立刻按新布局请求可见组件。隐藏组件不再请求；本页发起的任务仍通过 /api/jobs/{id} 做状态轮询。'
      : '保存后首页按设计稿默认结构渲染；底部 6 个扩展面板同样读取本配置档的同名组件配置（标题/参数/可见性）。组件编排数据仍保留，切换到自定义组件编排后可继续编辑。刷新间隔保存后同样生效。'
  }));

  saveBtn.addEventListener('click', async function () {
    clearPrefError(errorBox);
    if (state.themeDraftDirty) { toast('当前有未保存的外观草稿；请先保存或放弃。', 'error'); return; }
    const data = deepClone(state.profile.data);
    data.home = homeDraftSaveData();
    setButtonBusy(saveBtn, true, '正在保存…');
    try {
      const updated = await saveProfileData(state.profile.id, data);
      replaceProfileInState(updated);
      state.homeDraftDirty = false;
      state.homeDraft = null;
      state.homeComponents = null;
      state.ui = normalizeTheme(updated.data.theme);
      state.themeBaseline = normalizeTheme(updated.data.theme);
      syncUiControls();
      toast('首页布局已保存。', 'ok');
      renderPrefsTabBody();
    } catch (err) {
      if (!handleFailure(err)) showPrefError(errorBox, err);
      if (saveBtn.isConnected) setButtonBusy(saveBtn, false);
    }
  });
  discardBtn.addEventListener('click', function () {
    state.homeDraft = null; state.homeDraftDirty = false;
    renderPrefsTabBody();
  });
  resetBtn.addEventListener('click', function () {
    const mode = state.homeDraft && state.homeDraft.mode === 'components' ? 'components' : 'design';
    state.homeDraft = { mode: mode, components: registryDefaultComponents(), refresh_seconds: 0 };
    state.homeDraftDirty = true;
    renderPrefsTabBody();
  });
  return frag;
}

/* --------------------------------------------------- saved views manager */

function hasUnsavedPrefsDraft() {
  return !!(state.themeDraftDirty || state.homeDraftDirty || state.trackDraftDirty);
}
function blockUnsavedPrefsDraft() {
  if (!hasUnsavedPrefsDraft()) return false;
  toast('当前有未保存的偏好草稿；请先保存或放弃。', 'error');
  return true;
}
async function saveProfileMutation(mutator) {
  if (!state.profile || state.themeSource !== 'server') throw new Error('当前没有可用的服务端配置档。');
  if (blockUnsavedPrefsDraft()) throw new Error('当前有未保存的偏好草稿；请先保存或放弃。');
  const data = deepClone(state.profile.data);
  mutator(data);
  const updated = await saveProfileData(state.profile.id, data);
  replaceProfileInState(updated);
  state.ui = normalizeTheme(updated.data.theme);
  state.themeBaseline = normalizeTheme(updated.data.theme);
  syncUiControls();
  return updated;
}
function viewSummaryText(v) {
  const bits = [];
  bits.push('根 ' + (Number(v.root) > 0 ? '#' + v.root : '全部'));
  if (v.dir) bits.push('目录 ' + v.dir);
  if (v.filter && v.filter !== 'all') bits.push('筛选 ' + libraryFilterLabel(v.filter));
  if (v.q) bits.push('搜索 ' + v.q);
  bits.push('排序 ' + librarySortLabel(v.sort) + (v.order === 'desc' ? '↓' : '↑'));
  bits.push(v.page_size + ' 条/页');
  bits.push(v.layout === 'grid' ? '网格 · 封面 ' + v.cover_size : '列表');
  bits.push('密度 ' + (v.density === 'compact' ? '紧凑' : '舒适'));
  bits.push('列 ' + (Array.isArray(v.columns) ? v.columns.map(function (c) { return LIB_COLUMN_LABELS[c] || c; }).join(' / ') || '（无）' : '—'));
  return bits.join(' · ');
}
function buildViewsManager() {
  const frag = document.createDocumentFragment();
  const views = libraryProfileViews();
  const lib = state.profile.data.library || { default_view_id: '', remember_last: false };
  const errBox = h('p', { class: 'form-error', id: 'viewsError', role: 'alert', hidden: true });
  frag.appendChild(h('p', { class: 'pref-note', text: '保存视图只保存展示定义（根、目录、筛选、排序、分页、列、布局、封面尺寸、密度、钉选），不含 SQL、脚本、曲库数据或秘密；保存走服务端严格校验配置档。' }));
  frag.appendChild(errBox);

  const top = h('section', { class: 'pref-card' });
  top.appendChild(h('h2', { text: '默认视图与上次位置' }));
  const defaultName = lib.default_view_id ? ((findLibraryView(lib.default_view_id) || {}).name || lib.default_view_id) : '';
  top.appendChild(h('p', { class: 'pref-note', text: '当前默认视图：' + (defaultName || '未设置（/library 直接浏览全部）') + '。默认视图在“记住上次位置”关闭时生效；开启时先回到上次位置。' }));
  const remember = h('label', { class: 'inline-check', for: 'viewsRememberLast' },
    h('input', { type: 'checkbox', id: 'viewsRememberLast', checked: lib.remember_last === true }),
    h('span', { text: '记住上次浏览位置（按 profile 记在本机；关闭后 /library 回到默认视图）' }));
  top.appendChild(remember);
  remember.querySelector('input').addEventListener('change', async function (ev) {
    if (blockUnsavedPrefsDraft()) { ev.target.checked = !ev.target.checked; return; }
    const checked = ev.target.checked;
    try {
      await saveProfileMutation(function (data) { data.library.remember_last = checked; });
      toast('已更新“记住上次位置”。', 'ok');
      renderPrefsTabBody();
    } catch (err) { ev.target.checked = !checked; if (!handleFailure(err)) showPrefError(errBox, err); }
  });
  const lastPath = readLibraryLast();
  const lastLine = h('p', { class: 'pref-note', text: lastPath ? '本机记住的上次位置：' + lastPath : '本机尚未记住上次位置。' });
  top.appendChild(lastLine);
  const clearLast = h('button', { class: 'btn-ghost btn-sm', type: 'button' }, '清除本机上次位置');
  clearLast.addEventListener('click', function () { clearLibraryLast(); toast('已清除本机记住的上次位置。', 'ok'); renderPrefsTabBody(); });
  top.appendChild(h('div', { class: 'btn-row', style: { marginTop: '8px' } }, clearLast));
  const importInput = h('input', { class: 'input', type: 'file', accept: 'application/json,.json', 'aria-label': '导入保存视图 JSON' });
  top.appendChild(h('p', { class: 'pref-note', text: '导入只接收视图定义（JSON），由服务端校验；不会激活视图、不会导入数据、秘密或脚本。' }));
  top.appendChild(importInput);
  importInput.addEventListener('change', async function () {
    const file = importInput.files && importInput.files[0];
    if (!file) return;
    inputClear(importInput);
    clearPrefError(errBox);
    if (blockUnsavedPrefsDraft()) return;
    try {
      const text = await file.text();
      let doc;
      try { doc = JSON.parse(text); } catch (e) { throw new Error('文件不是合法 JSON：' + e.message); }
      if (isObj(doc) && typeof doc.id === 'string' && typeof doc.name === 'string' && !isObj(doc.view)) { doc = { schema_version: 1, kind: 'lyra.saved_view', view: doc }; }
      if (!isObj(doc) || !isObj(doc.view)) throw new Error('没有找到视图定义（应包含 view 对象）。');
      if (doc.schema_version !== undefined && doc.schema_version !== 1) throw new Error('不支持的视图 JSON schema_version。');
      const rawView = doc.view;
      const existing = libraryProfileViews();
      if (existing.length >= 50) throw new Error('最多允许 50 个视图。');
      const imported = deepClone(rawView);
      if (!isObj(imported)) throw new Error('视图定义必须是对象。');
      imported.id = makeSavedViewId(existing);
      const updated = await saveProfileMutation(function (data) {
        if (!Array.isArray(data.views)) data.views = [];
        data.views.push(imported);
      });
      toast('视图“' + (str(imported.name) || imported.id) + '”已导入为新的视图。', 'ok');
      renderPrefsTabBody();
    } catch (err) { if (!handleFailure(err)) showPrefError(errBox, err); }
  });
  frag.appendChild(top);

  const listPanel = h('section', { class: 'pref-card' });
  listPanel.appendChild(h('div', { class: 'pref-section-head' },
    h('h2', { text: '保存视图（' + views.length + '）' }),
    h('p', { class: 'pref-note', text: '钉选视图会出现在首页的 quick_actions 组件；设为默认视图只改变 /library 的默认入口。' })));
  if (!views.length) {
    listPanel.appendChild(h('div', { class: 'availability' }, h('strong', { text: '当前配置档没有保存视图' }), h('div', { text: '可以在曲库页面使用“保存当前为视图”创建，或导入一个只含定义的 JSON。' })));
  }
  for (const v of views) {
    const card = h('article', { class: 'view-card' + (lib.default_view_id === v.id ? ' is-default' : '') });
    const head = h('div', { class: 'view-card-head' },
      h('h3', { text: str(v.name) || str(v.id) }),
      h('div', { class: 'profile-badges' },
        lib.default_view_id === v.id ? h('span', { class: 'chip is-ok', text: '默认' }) : null,
        v.pinned === true ? h('span', { class: 'chip', text: '钉选' }) : null,
        h('span', { class: 'chip mono', text: '#' + v.id })));
    card.appendChild(head);
    card.appendChild(h('p', { class: 'view-summary', text: viewSummaryText(v) }));
    const actions = h('div', { class: 'btn-row view-actions' });
    const open = h('a', { class: 'btn-ghost btn-sm', href: libraryViewHref(v.id), 'data-link': true }, '打开');
    actions.appendChild(open);
    if (lib.default_view_id !== v.id) {
      const b = h('button', { class: 'btn-ghost btn-sm', type: 'button' }, '设为默认');
      b.addEventListener('click', async function () {
        if (blockUnsavedPrefsDraft()) return;
        b.disabled = true;
        try { await saveProfileMutation(function (data) { data.library.default_view_id = v.id; }); toast('已设为默认视图。', 'ok'); renderPrefsTabBody(); }
        catch (err) { b.disabled = false; if (!handleFailure(err)) showPrefError(errBox, err); }
      });
      actions.appendChild(b);
    }
    const pinBtn = h('button', { class: 'btn-ghost btn-sm', type: 'button' }, v.pinned === true ? '取消钉选' : '钉选');
    pinBtn.addEventListener('click', async function () {
      if (blockUnsavedPrefsDraft()) return;
      pinBtn.disabled = true;
      try {
        await saveProfileMutation(function (data) {
          const found = (data.views || []).find(function (x) { return String(x.id) === String(v.id); });
          if (found) found.pinned = !(found.pinned === true);
        });
        toast('已更新钉选状态。', 'ok');
        renderPrefsTabBody();
      } catch (err) { pinBtn.disabled = false; if (!handleFailure(err)) showPrefError(errBox, err); }
    });
    actions.appendChild(pinBtn);
    const copyBtn = h('button', { class: 'btn-ghost btn-sm', type: 'button' }, '复制');
    copyBtn.addEventListener('click', async function () {
      if (blockUnsavedPrefsDraft()) return;
      if (views.length >= 50) { showPrefError(errBox, new Error('最多允许 50 个视图。')); return; }
      copyBtn.disabled = true;
      try {
        const copy = deepClone(v);
        copy.id = makeSavedViewId(views);
        copy.name = (String(v.name || '视图') + ' 副本').slice(0, 80);
        const updated = await saveProfileMutation(function (data) { data.views.push(copy); });
        toast('已复制视图。', 'ok');
        renderPrefsTabBody();
      } catch (err) { copyBtn.disabled = false; if (!handleFailure(err)) showPrefError(errBox, err); }
    });
    actions.appendChild(copyBtn);
    const exportBtn = h('button', { class: 'btn-ghost btn-sm', type: 'button' }, '导出定义');
    exportBtn.addEventListener('click', function () {
      downloadJson({ schema_version: 1, kind: 'lyra.saved_view', view: deepClone(v) }, 'lyra-view-' + v.id + '.json');
      toast('视图定义已导出（只含定义，不含数据、秘密或脚本）。', 'ok');
    });
    actions.appendChild(exportBtn);
    const delBtn = h('button', { class: 'btn-ghost btn-sm', type: 'button' }, '删除');
    delBtn.addEventListener('click', async function () {
      if (blockUnsavedPrefsDraft()) return;
      if (!window.confirm('删除保存视图“' + (v.name || v.id) + '”？默认入口与首页组件对该视图的引用会被一并清除。')) return;
      delBtn.disabled = true;
      try {
        await saveProfileMutation(function (data) {
          data.views = (data.views || []).filter(function (x) { return String(x.id) !== String(v.id); });
          if (data.library.default_view_id === v.id) data.library.default_view_id = '';
          if (Array.isArray(data.home && data.home.components)) {
            for (const c of data.home.components) if (c.view_id === v.id) c.view_id = '';
          }
        });
        const last = readLibraryLast();
        if (last && last.indexOf('/library/view/' + v.id) === 0) clearLibraryLast();
        toast('视图已删除；默认入口或组件引用已清理。', 'ok');
        renderPrefsTabBody();
      } catch (err) { delBtn.disabled = false; if (!handleFailure(err)) showPrefError(errBox, err); }
    });
    actions.appendChild(delBtn);
    card.appendChild(actions);
    const rename = h('details', { class: 'pref-details' });
    rename.appendChild(h('summary', { text: '改名' }));
    const rf = h('form', { class: 'pref-inline-form', novalidate: true });
    const ri = h('input', { class: 'input', type: 'text', maxlength: '80', value: str(v.name), 'aria-label': '视图新名称', required: true });
    const rb = h('button', { class: 'btn-primary btn-sm', type: 'submit' }, '保存名称');
    rf.appendChild(ri); rf.appendChild(rb);
    rf.addEventListener('submit', async function (ev) {
      ev.preventDefault();
      if (blockUnsavedPrefsDraft()) return;
      const name = ri.value.trim();
      if (!name) { showPrefError(errBox, new Error('视图名称不能为空。')); return; }
      clearPrefError(errBox);
      try {
        await saveProfileMutation(function (data) {
          const found = (data.views || []).find(function (x) { return String(x.id) === String(v.id); });
          if (found) found.name = name;
        });
        toast('视图名称已更新。', 'ok');
        renderPrefsTabBody();
      } catch (err) { if (!handleFailure(err)) showPrefError(errBox, err); }
    });
    rename.appendChild(rf);
    card.appendChild(rename);
    listPanel.appendChild(card);
  }
  if (lib.default_view_id) {
    const clearDef = h('button', { class: 'btn-ghost btn-sm', type: 'button', style: { marginTop: '10px' } }, '清除默认视图');
    clearDef.addEventListener('click', async function () {
      if (blockUnsavedPrefsDraft()) return;
      clearDef.disabled = true;
      try { await saveProfileMutation(function (data) { data.library.default_view_id = ''; }); toast('已清除默认视图。', 'ok'); renderPrefsTabBody(); }
      catch (err) { clearDef.disabled = false; if (!handleFailure(err)) showPrefError(errBox, err); }
    });
    listPanel.appendChild(clearDef);
  }
  frag.appendChild(listPanel);
  frag.appendChild(h('p', { class: 'pref-note', text: '导入、导出与删除都只操作当前配置档的保存视图，不会写入曲库文件。没有 SQL、公式、脚本型动作或外部请求。' }));
  return frag;
}
function inputClear(input) { try { input.value = ''; } catch (err) { /* ignore */ } }

/* ------------------------------------------------------- track preferences */

const TRACK_SECTION_LABELS = {
  tags: '标签', cover: '封面', lyrics: '歌词', tag_candidates: '标签候选', cover_candidates: '封面候选', lyrics_candidates: '歌词候选', history: '历史与撤销', files: '文件信息'
};
const TRACK_MAIN_SECTIONS = ['tags', 'lyrics', 'tag_candidates', 'cover_candidates', 'lyrics_candidates', 'history'];
const TRACK_SIDE_SECTIONS = ['cover', 'files'];
function trackPrefsDefaults() {
  return {
    collapsed: [], order: DEFAULT_TRACK_ORDER.slice(), advanced: false,
    cover_size: 'md', lyrics_size: 'md', editor_width: 'normal'
  };
}
function normalizeTrackPrefs(raw) {
  const d = isObj(raw) ? raw : {};
  const base = trackPrefsDefaults();
  const order = [];
  function addSection(x) {
    if (typeof x === 'string' && TRACK_SECTION_LABELS[x] && order.indexOf(x) === -1) order.push(x);
  }
  for (const x of asArray(d.order)) {
    if (x === 'candidates') ['tag_candidates', 'cover_candidates', 'lyrics_candidates'].forEach(addSection);
    else addSection(x);
  }
  for (const x of DEFAULT_TRACK_ORDER) if (order.indexOf(x) === -1) order.push(x);
  const collapsed = [];
  for (const x of asArray(d.collapsed)) {
    if (x === 'candidates') continue;
    if (typeof x === 'string' && TRACK_SECTION_LABELS[x] && collapsed.indexOf(x) === -1) collapsed.push(x);
  }
  return {
    collapsed: collapsed, order: order,
    advanced: d.advanced === true,
    cover_size: ['sm', 'md', 'lg'].indexOf(d.cover_size) !== -1 ? d.cover_size : base.cover_size,
    lyrics_size: ['sm', 'md', 'lg'].indexOf(d.lyrics_size) !== -1 ? d.lyrics_size : base.lyrics_size,
    editor_width: d.editor_width === 'wide' ? 'wide' : 'normal'
  };
}
function trackPrefsForPage() {
  if (state.profile && state.themeSource === 'server' && state.profile.data) return normalizeTrackPrefs(state.profile.data.track);
  return trackPrefsDefaults();
}
async function saveTrackPrefsPatch(patch) {
  if (!state.profile || state.themeSource !== 'server') throw new Error('当前没有可用的服务端配置档，无法保存曲目详情偏好。');
  if (blockUnsavedPrefsDraft()) throw new Error('当前有未保存的外观/首页布局草稿；请先保存或放弃。');
  const data = deepClone(state.profile.data);
  data.track = Object.assign(normalizeTrackPrefs(data.track), patch);
  const updated = await saveProfileData(state.profile.id, data);
  replaceProfileInState(updated);
  state.ui = normalizeTheme(updated.data.theme);
  state.themeBaseline = normalizeTheme(updated.data.theme);
  return updated;
}
function buildTrackPrefsSection() {
  const pref = normalizeTrackPrefs(state.profile.data.track);
  const frag = document.createDocumentFragment();
  frag.appendChild(h('p', { class: 'pref-note', text: '曲目详情偏好按当前配置档记忆；区块折叠也会在曲目页面就地切换并保存。布局固定为编辑列（标签/歌词/候选/历史）和预览列（封面/文件），排序作用于各自列内的顺序。' }));
  const errorBox = h('p', { class: 'form-error', id: 'trackPrefsError', role: 'alert', hidden: true });
  frag.appendChild(errorBox);

  const orderPanel = h('section', { class: 'pref-card' });
  orderPanel.appendChild(h('h2', { text: '区块顺序' }));
  const orderList = h('div', { class: 'home-edit-list' });
  pref.order.forEach(function (id, idx) {
    const row = h('div', { class: 'track-order-row' },
      h('span', { class: 'track-order-name', text: TRACK_SECTION_LABELS[id] || id }),
      h('span', { class: 'muted', text: id }),
      h('div', { class: 'home-edit-order' },
        (function () {
          const b = h('button', { class: 'icon-btn icon-btn-sm', type: 'button', disabled: idx === 0, 'aria-label': '上移 ' + (TRACK_SECTION_LABELS[id] || id), 'data-focus-key': 'track-order-up-' + id }, svgIcon('up', 'icon icon-sm'));
          b.addEventListener('click', async function () {
            clearPrefError(errorBox);
            const next = pref.order.slice();
            const tmp = next[idx]; next[idx] = next[idx - 1]; next[idx - 1] = tmp;
            b.disabled = true;
            try { await saveTrackPrefsPatch({ order: next }); pref.order = next; toast('区块顺序已保存。', 'ok'); renderPrefsTabBody(); }
            catch (err) { if (b.isConnected) b.disabled = false; if (!handleFailure(err)) showPrefError(errorBox, err); }
          });
          return b;
        })(),
        (function () {
          const b = h('button', { class: 'icon-btn icon-btn-sm', type: 'button', disabled: idx === pref.order.length - 1, 'aria-label': '下移 ' + (TRACK_SECTION_LABELS[id] || id), 'data-focus-key': 'track-order-down-' + id }, svgIcon('down', 'icon icon-sm'));
          b.addEventListener('click', async function () {
            clearPrefError(errorBox);
            const next = pref.order.slice();
            const tmp = next[idx]; next[idx] = next[idx + 1]; next[idx + 1] = tmp;
            b.disabled = true;
            try { await saveTrackPrefsPatch({ order: next }); pref.order = next; toast('区块顺序已保存。', 'ok'); renderPrefsTabBody(); }
            catch (err) { if (b.isConnected) b.disabled = false; if (!handleFailure(err)) showPrefError(errorBox, err); }
          });
          return b;
        })()));
    orderList.appendChild(row);
  });
  orderPanel.appendChild(orderList);
  orderPanel.appendChild(h('p', { class: 'pref-note', text: '提示：封面和文件信息固定在预览列；把标签/歌词/三个候选卡/历史、封面/文件各自相对顺序调整后，曲目页会按此顺序渲染。' }));
  frag.appendChild(orderPanel);

  const displayPanel = h('section', { class: 'pref-card' });
  displayPanel.appendChild(h('h2', { text: '折叠、尺寸与编辑栏' }));
  const block = h('div', { class: 'pref-block' });
  block.appendChild(h('h3', { text: '默认折叠的区块' }));
  const checks = h('div', { class: 'pref-check-grid' });
  for (const id of DEFAULT_TRACK_ORDER) {
    const cb = h('input', { type: 'checkbox', id: 'track-collapse-' + id, checked: pref.collapsed.indexOf(id) !== -1 });
    cb.addEventListener('change', async function () {
      clearPrefError(errorBox);
      const next = [];
      for (const sid of DEFAULT_TRACK_ORDER) {
        const input = document.getElementById('track-collapse-' + sid);
        if (input && input.checked) next.push(sid);
      }
      try { await saveTrackPrefsPatch({ collapsed: next }); pref.collapsed = next; toast('折叠偏好已保存。', 'ok'); }
      catch (err) { cb.checked = !cb.checked; if (!handleFailure(err)) showPrefError(errorBox, err); }
    });
    checks.appendChild(h('label', { class: 'inline-check', for: 'track-collapse-' + id }, cb, h('span', { text: TRACK_SECTION_LABELS[id] })));
  }
  block.appendChild(checks);
  const advCb = h('input', { type: 'checkbox', id: 'track-advanced', checked: pref.advanced === true });
  advCb.addEventListener('change', async function () {
    clearPrefError(errorBox);
    try { await saveTrackPrefsPatch({ advanced: advCb.checked }); pref.advanced = advCb.checked; toast('高级字段显示偏好已保存。', 'ok'); renderPrefsTabBody(); }
    catch (err) { advCb.checked = !advCb.checked; if (!handleFailure(err)) showPrefError(errorBox, err); }
  });
  block.appendChild(h('label', { class: 'inline-check', for: 'track-advanced', style: { marginTop: '10px' } }, advCb, h('span', { text: '显示高级字段（file_sig、根/专辑 ID、首次/最近扫描、平台 ID、inode、原始数值）' })));
  displayPanel.appendChild(block);

  const sizeGrid = h('div', { class: 'form-grid' });
  const coverField = h('div', { class: 'form-field' });
  coverField.appendChild(h('label', { class: 'form-label', for: 'trackCoverSize', text: '封面预览尺寸' }));
  const coverSel = h('select', { class: 'input', id: 'trackCoverSize' });
  [['sm', '小'], ['md', '中'], ['lg', '大']].forEach(function (o) { coverSel.appendChild(h('option', { value: o[0], selected: pref.cover_size === o[0], text: o[1] })); });
  coverField.appendChild(coverSel);
  const lyricsField = h('div', { class: 'form-field' });
  lyricsField.appendChild(h('label', { class: 'form-label', for: 'trackLyricsSize', text: '歌词预览尺寸' }));
  const lyricsSel = h('select', { class: 'input', id: 'trackLyricsSize' });
  [['sm', '小'], ['md', '中'], ['lg', '大']].forEach(function (o) { lyricsSel.appendChild(h('option', { value: o[0], selected: pref.lyrics_size === o[0], text: o[1] })); });
  lyricsField.appendChild(lyricsSel);
  const widthField = h('div', { class: 'form-field' });
  widthField.appendChild(h('label', { class: 'form-label', for: 'trackEditorWidth', text: '编辑栏宽度' }));
  const widthSel = h('select', { class: 'input', id: 'trackEditorWidth' });
  [['normal', '标准'], ['wide', '更宽']].forEach(function (o) { widthSel.appendChild(h('option', { value: o[0], selected: pref.editor_width === o[0], text: o[1] })); });
  widthField.appendChild(widthSel);
  sizeGrid.appendChild(coverField); sizeGrid.appendChild(lyricsField); sizeGrid.appendChild(widthField);
  displayPanel.appendChild(h('div', { class: 'pref-block' }, sizeGrid));
  function bindSize(sel, field) {
    sel.addEventListener('change', async function () {
      clearPrefError(errorBox);
      const patch = {}; patch[field] = sel.value;
      try { await saveTrackPrefsPatch(patch); pref[field] = sel.value; toast('曲目详情偏好已保存。', 'ok'); }
      catch (err) { if (!handleFailure(err)) showPrefError(errorBox, err); }
    });
  }
  bindSize(coverSel, 'cover_size'); bindSize(lyricsSel, 'lyrics_size'); bindSize(widthSel, 'editor_width');
  const reset = h('button', { class: 'btn-ghost btn-sm', type: 'button' }, '恢复默认曲目详情偏好');
  reset.addEventListener('click', async function () {
    clearPrefError(errorBox);
    reset.disabled = true;
    try { await saveTrackPrefsPatch(trackPrefsDefaults()); toast('曲目详情偏好已恢复默认。', 'ok'); renderPrefsTabBody(); }
    catch (err) { reset.disabled = false; if (!handleFailure(err)) showPrefError(errorBox, err); }
  });
  displayPanel.appendChild(h('div', { class: 'btn-row', style: { marginTop: '12px' } }, reset));
  frag.appendChild(displayPanel);
  frag.appendChild(h('p', { class: 'pref-note', text: '这里不会增加自定义批量动作或脚本；曲目页的批量/写入动作仍只由系统定义。' }));
  return frag;
}


/* ---------------------------------------------------------- notice page / 404 */

function buildNoticePage(info, err) {
  const frag = document.createDocumentFragment();
  frag.appendChild(pageHead({
    back: { href: '/', label: '返回首页' },
    eyebrow: 'Notice',
    title: '使用须知',
    lead: '本页随时可以主动查看；安装级确认只记录一次，确认后不会在任何页面、会话或重启后自动再弹。'
  }));
  if (err) {
    frag.appendChild(h('p', { class: 'form-error', role: 'alert' },
      '读取当前须知状态失败：' + (err.message || String(err)) + '。以下为固定流程说明，根目录与备份策略以服务端配置为准。'));
  }
  if (info) {
    const status = h('div', { class: 'notice-status' });
    status.appendChild(roundChip(info.ack ? '已确认' : '尚未确认', info.ack ? 'ok' : 'warn', info.ack ? 'check' : 'warning'));
    if (info.version) status.appendChild(h('span', { class: 'chip', text: '版本 ' + info.version }));
    if (info.ack && info.accepted_ns > 0) status.appendChild(h('span', { class: 'chip', text: '确认于 ' + fmtDateTime(info.accepted_ns) }));
    if (info.ack && info.accepted_via) status.appendChild(h('span', { class: 'chip', text: '确认方式 ' + info.accepted_via }));
    if (info.writable === false) status.appendChild(h('span', { class: 'chip is-warn', text: '只读（writable=false）' }));
    else if (info.writable === true) status.appendChild(h('span', { class: 'chip', text: '可写（writable=true）' }));
    status.appendChild(h('span', { class: 'chip', text: info.ack ? '此后不自动弹出' : '确认后不再自动弹出' }));
    frag.appendChild(status);
  }
  const panel = h('article', { class: 'notice-page section-gap' });
  const copy = h('div', { class: 'notice-copy' });
  appendChildren(copy, [noticeContent(info || null)]);
  panel.appendChild(copy);
  frag.appendChild(panel);
  return frag;
}

async function renderNoticePage(route, ctx, content) {
  let info = null;
  let err = null;
  try {
    const raw = await api('GET', '/api/notice', { signal: ctx.signal });
    info = normalizeNotice(raw);
    state.noticeInfo = info;
  } catch (e) {
    if (e && e.name === 'AbortError') return;
    if (ctx.seq !== state.renderSeq) return;
    if (handleFailure(e)) return;
    err = e;
  }
  if (ctx.seq !== state.renderSeq) return;
  content.replaceChildren(buildNoticePage(info, err));
}

function buildNotFound() {
  const frag = document.createDocumentFragment();
  frag.appendChild(pageHead({
    eyebrow: '404',
    title: '页面不存在',
    lead: '这个地址没有对应的页面。可能是链接过期，或路径拼写有误。'
  }));
  const actions = h('div', { class: 'btn-row' });
  actions.appendChild(h('a', { class: 'btn-primary', href: '/', 'data-link': true }, '返回首页'));
  actions.appendChild(h('a', { class: 'btn-ghost', href: '/library', 'data-link': true }, '打开曲库'));
  const box = emptyBlock('没有找到页面', '请从导航进入首页、曲库、来源、任务、个性化或使用须知。', actions);
  box.classList.add('section-gap');
  frag.appendChild(box);
  return frag;
}
function renderNotFound(content) {
  content.replaceChildren(buildNotFound());
}

/* ---------------------------------------------------------------- dispatch */

async function renderRouteView(route, ctx, content) {
  switch (route.name) {
    case 'home': await renderHome(route, ctx, content); break;
    case 'library': await renderLibrary(route, ctx, content); break;
    case 'track': await renderTrack(route, ctx, content); break;
    case 'sources': await renderSources(route, ctx, content); break;
    case 'runs': await renderRuns(route, ctx, content); break;
    case 'preferences': await renderPreferences(route, ctx, content); break;
    case 'notice': await renderNoticePage(route, ctx, content); break;
    default: renderNotFound(content); break;
  }
}

/* -------------------------------------------------------------------- start */

cacheDom();
boot();
