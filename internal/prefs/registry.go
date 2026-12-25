package prefs

// ComponentMeta is the server-owned home component registry. A profile may
// reference only ids listed here; metadata is read-only API output.
type ComponentMeta struct {
	ID             string   `json:"id"`
	Title          string   `json:"title"`
	Description    string   `json:"description"`
	Kind           string   `json:"kind"`
	DefaultVisible bool     `json:"default_visible"`
	DefaultSpan    int      `json:"default_span"`
	Supports       []string `json:"supports"`
}

type BackgroundChoice struct {
	ID    string   `json:"id"`
	Label string   `json:"label"`
	Light []string `json:"light"`
	Dark  []string `json:"dark"`
}

type BackgroundRegistry struct {
	Gradients []BackgroundChoice `json:"gradients"`
	Presets   []BackgroundChoice `json:"presets"`
	Solid     bool               `json:"solid"`
	Image     bool               `json:"image"`
}

type Limits struct {
	BackgroundBytes int64      `json:"background_bytes"`
	AvatarBytes     int64      `json:"avatar_bytes"`
	FontScale       [2]int     `json:"font_scale"`
	FontBodyPx      [2]int     `json:"font_body_px"`
	FontSmallPx     [2]int     `json:"font_small_px"`
	LineHeight      [2]float64 `json:"line_height"`
	MaxViews        int        `json:"max_views"`
}

type SystemAction struct {
	ID    string `json:"id"`
	Label string `json:"label"`
	URL   string `json:"url"`
}

type Registry struct {
	SchemaVersion int                `json:"schema_version"`
	Components    []ComponentMeta    `json:"components"`
	Backgrounds   BackgroundRegistry `json:"backgrounds"`
	Limits        Limits             `json:"limits"`
	SystemActions []SystemAction     `json:"system_actions"`
	GlassTargets  []string           `json:"glass_targets"`
	Sections      []string           `json:"sections"`
	ViewSorts     []string           `json:"view_sort"`
	ViewColumns   []string           `json:"view_columns"`
	ViewFilters   []string           `json:"view_filters"`
}

const (
	MaxProfileDataBytes = 256 << 10
	MaxBackgroundBytes  = 5 << 20
	MaxAvatarBytes      = 1 << 20
)

var componentMetas = []ComponentMeta{
	{ID: "kpi", Title: "关键指标", Description: "已扫描曲目/专辑与扫描状态", Kind: "kpi", DefaultVisible: true, DefaultSpan: 3, Supports: []string{}},
	{ID: "tag_coverage", Title: "标签字段覆盖", Description: "title/artist/album/year/genre 等字段覆盖率", Kind: "coverage", DefaultVisible: true, DefaultSpan: 1, Supports: []string{}},
	{ID: "cover", Title: "封面覆盖率", Description: "曲目与专辑封面覆盖及内嵌/外部构成", Kind: "coverage", DefaultVisible: true, DefaultSpan: 1, Supports: []string{}},
	{ID: "lyrics", Title: "歌词覆盖率", Description: "歌词覆盖及内嵌/外部/纯文本构成", Kind: "coverage", DefaultVisible: true, DefaultSpan: 1, Supports: []string{}},
	{ID: "trend", Title: "30 天趋势", Description: "每日真实统计快照与服务端趋势 SVG", Kind: "chart", DefaultVisible: true, DefaultSpan: 2, Supports: []string{"time_range"}},
	{ID: "sources", Title: "来源健康", Description: "规则源启用、状态、错误与健康计数", Kind: "status", DefaultVisible: true, DefaultSpan: 1, Supports: []string{"source"}},
	{ID: "verification", Title: "写入验证事件", Description: "verified/rolled_back/restore_failed 计数", Kind: "status", DefaultVisible: true, DefaultSpan: 1, Supports: []string{"time_range"}},
	{ID: "writes", Title: "写入统计", Description: "今日与近 7 天写入/失败/验证失败", Kind: "status", DefaultVisible: true, DefaultSpan: 1, Supports: []string{"time_range"}},
	{ID: "recent_runs", Title: "最近任务", Description: "最近扫描/刮削/测试运行记录", Kind: "list", DefaultVisible: true, DefaultSpan: 1, Supports: []string{"time_range", "top_n"}},
	{ID: "review", Title: "待审核队列", Description: "needs_review 曲目前几条", Kind: "list", DefaultVisible: true, DefaultSpan: 1, Supports: []string{"top_n"}},
	{ID: "actions", Title: "系统动作", Description: "服务端注册的系统操作入口", Kind: "actions", DefaultVisible: true, DefaultSpan: 1, Supports: []string{}},
	{ID: "missing_cover_dirs", Title: "缺封面目录", Description: "缺封面曲目最多的目录", Kind: "list", DefaultVisible: true, DefaultSpan: 1, Supports: []string{"top_n"}},
	{ID: "disk_cache", Title: "磁盘/缓存", Description: "数据目录磁盘与缓存/数据库体积", Kind: "status", DefaultVisible: true, DefaultSpan: 1, Supports: []string{}},
	{ID: "saved_view_counts", Title: "保存视图", Description: "当前 profile 的保存视图计数", Kind: "status", DefaultVisible: true, DefaultSpan: 1, Supports: []string{"view_id"}},
	{ID: "quick_actions", Title: "快捷动作", Description: "当前 profile 中 pinned 的保存视图", Kind: "actions", DefaultVisible: true, DefaultSpan: 1, Supports: []string{}},
	{ID: "system_status", Title: "系统状态", Description: "版本、worker、扫描与来源数量", Kind: "status", DefaultVisible: true, DefaultSpan: 1, Supports: []string{}},
}

var backgroundGradients = []BackgroundChoice{
	{ID: "ikb", Label: "克莱因蓝浅玻璃", Light: []string{"#F6F8FF", "#EDF3FF", "#F8FAFF"}, Dark: []string{"#0A1228", "#111D3B", "#0B1226"}},
	{ID: "dawn", Label: "晨曦", Light: []string{"#FFF7F0", "#FBE9DA"}, Dark: []string{"#2A1712", "#1B0F0B"}},
	{ID: "dusk", Label: "暮色", Light: []string{"#F4F0FF", "#E6E0FF"}, Dark: []string{"#1A1530", "#0E0B1F"}},
	{ID: "aurora", Label: "极光", Light: []string{"#EEF9F7", "#E0F3FF"}, Dark: []string{"#071C1B", "#0B1226"}},
	{ID: "paper", Label: "纸页", Light: []string{"#FBFBF7", "#F2F2EA"}, Dark: []string{"#171717", "#0E0E0E"}},
	{ID: "midnight", Label: "午夜", Light: []string{"#EAF0FF", "#DCE7FF"}, Dark: []string{"#050A18", "#0B1226"}},
}

var backgroundPresets = []BackgroundChoice{
	{ID: "default", Label: "默认", Light: []string{"#FFFFFF"}, Dark: []string{"#0E1830"}},
	{ID: "ikb", Label: "克莱因蓝", Light: []string{"#F6F8FF"}, Dark: []string{"#0A1228"}},
	{ID: "warm", Label: "暖色", Light: []string{"#FFF6EC"}, Dark: []string{"#1A130C"}},
	{ID: "cool", Label: "冷色", Light: []string{"#F0F6FF"}, Dark: []string{"#0B1626"}},
	{ID: "contrast", Label: "高对比", Light: []string{"#FFFFFF"}, Dark: []string{"#000000"}},
}

var systemActions = []SystemAction{
	{ID: "scan", Label: "扫描曲库", URL: "/library"},
	{ID: "scrape", Label: "开始刮削", URL: "/review"},
	{ID: "review", Label: "待审核", URL: "/review"},
	{ID: "sources", Label: "来源健康", URL: "/sources"},
	{ID: "runs", Label: "任务与运行", URL: "/runs"},
	{ID: "notice", Label: "使用须知", URL: "/notice"},
	{ID: "profiles", Label: "个性化", URL: "/preferences"},
}

var glassTargets = []string{"topbar", "summary", "kpi", "overlays"}
var sectionIDs = []string{"tags", "cover", "lyrics", "candidates", "tag_candidates", "cover_candidates", "lyrics_candidates", "history", "files"}
var viewSorts = []string{"rel_path", "title", "artist", "album", "year", "mtime", "size", "duration_ms", "format", "state"}
var viewColumns = []string{"title", "artist", "album", "year", "format", "duration", "size", "mtime", "cover", "lyrics", "state", "rel_path"}
var viewFilters = []string{"all", "missing_cover", "missing_lyrics", "missing_title", "missing_artist", "missing_album", "missing_year", "missing_genre", "needs_review", "no_match", "error"}

func RegistryInfo() Registry {
	return Registry{
		SchemaVersion: 1,
		Components:    componentMetas,
		Backgrounds:   BackgroundRegistry{Gradients: backgroundGradients, Presets: backgroundPresets, Solid: true, Image: true},
		Limits: Limits{
			BackgroundBytes: MaxBackgroundBytes, AvatarBytes: MaxAvatarBytes,
			FontScale: [2]int{90, 120}, FontBodyPx: [2]int{12, 24}, FontSmallPx: [2]int{11, 18},
			LineHeight: [2]float64{1.2, 2.0}, MaxViews: 50,
		},
		SystemActions: systemActions,
		GlassTargets:  glassTargets,
		Sections:      sectionIDs,
		ViewSorts:     viewSorts,
		ViewColumns:   viewColumns,
		ViewFilters:   viewFilters,
	}
}

func validComponent(id string) (ComponentMeta, bool) {
	for _, c := range componentMetas {
		if c.ID == id {
			return c, true
		}
	}
	return ComponentMeta{}, false
}
