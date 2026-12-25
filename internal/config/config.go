// Package config defines NOMESS's global, file-only configuration.
//
// Security and write-policy switches that protect the library (backup,
// read-back verification, audio-region comparison, rollback) are deliberately
// NOT configurable. They live in code and cannot be turned off by TOML.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
)

const Version = "1.1.1"

const DefaultConfigPath = "/etc/lyra/config.toml"

type Config struct {
	Server         Server         `toml:"server"`
	Library        Library        `toml:"library"`
	Rules          Rules          `toml:"rules"`
	Write          Write          `toml:"write"`
	Limits         Limits         `toml:"limits"`
	SourcePriority SourcePriority `toml:"source_priority"`
	Sources        Sources        `toml:"sources"`
	AcoustID       AcoustID       `toml:"acoustid"`
	Match          Match          `toml:"match"`
}

type Server struct {
	Listen           string `toml:"listen"`
	AllowNonLoopback bool   `toml:"allow_non_loopback"`
	AutoWorker       bool   `toml:"auto_worker"`
	TokenFile        string `toml:"token_file"`
	DataDir          string `toml:"data_dir"`
	WebDir           string `toml:"web_dir"`
	CookieSecure     bool   `toml:"cookie_secure"`
	SessionTTLHours  int    `toml:"session_ttl_hours"`
}

type Library struct {
	Roots          []string `toml:"roots"`
	FollowSymlinks bool     `toml:"follow_symlinks"`
}

type Rules struct {
	Dir         string `toml:"dir"`
	SecretsFile string `toml:"secrets_file"`
}

type Write struct {
	Mode           string `toml:"mode"` // fill | force
	RetainBackups  bool   `toml:"retain_backups"`
	BackupKeepDays int    `toml:"backup_keep_days"`
	BackupMaxGB    int    `toml:"backup_max_gb"`
	CoverName      string `toml:"cover_name"`
	LyricsSidecar  bool   `toml:"lyrics_sidecar"`
}

type Limits struct {
	GlobalRPS         float64 `toml:"global_rps"`
	MaxParallelAssets int     `toml:"max_parallel_assets"`
	RequestsPerRun    int     `toml:"requests_per_run"`
	JSONMaxBytes      int64   `toml:"json_max_bytes"`
	AssetMaxBytes     int64   `toml:"asset_max_bytes"`
	CacheMaxMB        int     `toml:"cache_max_mb"`
}

type SourcePriority struct {
	Routing string   `toml:"routing"`
	Tags    []string `toml:"tags"`
	Cover   []string `toml:"cover"`
	Lyrics  []string `toml:"lyrics"`
	// CJKFirst is the configurable front-of-list source set used when
	// routing=cjk_first and the search title contains a Han character. Keeping
	// this list in config preserves the "no site knowledge in Go" boundary.
	CJKFirst []string `toml:"cjk_first"`
}

type Sources struct {
	FirstConfidentWins bool `toml:"first_confident_wins"`
	// UserAgent is substituted into rule headers written as
	// "{{ sources.user_agent }}". MusicBrainz asks for a contact URL/address.
	UserAgent string `toml:"user_agent"`
}

type AcoustID struct {
	Enabled bool `toml:"enabled"`
	// APIKeyFile is the AcoustID application key. UserKeyFile is optional
	// until 2027-01-01, after which AcoustID requires a user key for lookups.
	APIKeyFile  string  `toml:"api_key_file"`
	UserKeyFile string  `toml:"user_key_file"`
	FPCalcPath  string  `toml:"fpcalc_path"`
	MinScore    float64 `toml:"min_score"`
}

// Match holds the calibrated-in-M1 matching thresholds. They are configurable,
// but automatic writes are still gated by the hard rules in internal/match.
type Match struct {
	AutoScore           float64 `toml:"auto_score"`
	MinMargin           float64 `toml:"min_margin"`
	DurationToleranceMS int64   `toml:"duration_tolerance_ms"`
}

// Default returns the v2.4 section 11.2 defaults, including the local-state
// location (/var/lib/lyra) that the plan uses for the DB, cache, and token.
func Default() Config {
	return Config{
		Server: Server{
			Listen:           "127.0.0.1:61280",
			AllowNonLoopback: false,
			AutoWorker:       true,
			TokenFile:        "/var/lib/lyra/token",
			DataDir:          "/var/lib/lyra",
			WebDir:           "web",
			SessionTTLHours:  8760,
		},
		Library: Library{
			Roots: []string{"/srv/music"},
		},
		Rules: Rules{
			Dir:         "/etc/lyra/sources",
			SecretsFile: "/etc/lyra/secrets.yaml",
		},
		Write: Write{
			Mode:           "fill",
			RetainBackups:  true,
			BackupKeepDays: 7,
			BackupMaxGB:    20,
			CoverName:      "cover",
			LyricsSidecar:  true,
		},
		Limits: Limits{
			GlobalRPS:         2,
			MaxParallelAssets: 2,
			RequestsPerRun:    200,
			JSONMaxBytes:      2 << 20,
			AssetMaxBytes:     10 << 20,
			CacheMaxMB:        200,
		},
		SourcePriority: SourcePriority{
			Routing:  "cjk_first",
			Tags:     []string{"musicbrainz", "netease", "qq", "kugou", "migu"},
			Cover:    []string{"coverartarchive", "netease", "qq", "kugou", "migu"},
			Lyrics:   []string{"lrclib", "netease", "qq", "kugou", "migu"},
			CJKFirst: []string{"netease", "qq", "kugou", "migu"},
		},
		Sources:  Sources{FirstConfidentWins: true, UserAgent: "NOMESS/1.1.1 (https://github.com/zglinus)"},
		AcoustID: AcoustID{Enabled: false, APIKeyFile: "", UserKeyFile: "", FPCalcPath: "", MinScore: 0.80},
		Match: Match{
			AutoScore:           0.90,
			MinMargin:           0.08,
			DurationToleranceMS: 4000,
		},
	}
}

// Load reads a TOML file over the defaults. An empty path uses defaults.
// Missing files are only tolerated for the default path when allowMissing is
// true; explicit configs must exist.
func Load(path string) (Config, error) {
	return LoadAllowMissing(path, false)
}

func LoadAllowMissing(path string, allowMissing bool) (Config, error) {
	cfg := Default()
	if path == "" {
		return cfg, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		if allowMissing && errors.Is(err, os.ErrNotExist) {
			return cfg, nil
		}
		return cfg, fmt.Errorf("read config %s: %w", path, err)
	}
	if _, err := toml.Decode(string(data), &cfg); err != nil {
		return cfg, fmt.Errorf("parse config %s: %w", path, err)
	}
	if err := cfg.Validate(); err != nil {
		return cfg, fmt.Errorf("config %s: %w", path, err)
	}
	return cfg, nil
}

func (c *Config) Validate() error {
	if strings.TrimSpace(c.Server.Listen) == "" {
		return errors.New("server.listen is empty")
	}
	if _, _, err := splitListen(c.Server.Listen); err != nil {
		return err
	}
	if c.Server.DataDir == "" {
		return errors.New("server.data_dir is empty")
	}
	if c.Server.SessionTTLHours <= 0 {
		return errors.New("server.session_ttl_hours must be > 0")
	}
	if c.Write.Mode != "fill" && c.Write.Mode != "force" {
		return fmt.Errorf("write.mode must be fill or force (got %q)", c.Write.Mode)
	}
	if c.Write.BackupKeepDays < 0 || c.Write.BackupMaxGB < 0 {
		return errors.New("write backup limits must be >= 0")
	}
	if c.Write.CoverName == "" || strings.ContainsAny(c.Write.CoverName, `/\`) {
		return errors.New("write.cover_name must be a bare file basename")
	}
	if c.Limits.GlobalRPS <= 0 || c.Limits.RequestsPerRun <= 0 || c.Limits.JSONMaxBytes <= 0 ||
		c.Limits.AssetMaxBytes <= 0 || c.Limits.MaxParallelAssets <= 0 {
		return errors.New("limits values must be > 0")
	}
	if c.SourcePriority.Routing != "fixed" && c.SourcePriority.Routing != "cjk_first" {
		return fmt.Errorf("source_priority.routing must be fixed or cjk_first (got %q)", c.SourcePriority.Routing)
	}
	if c.Match.AutoScore < 0 || c.Match.AutoScore > 1 || c.Match.MinMargin < 0 || c.Match.MinMargin > 1 {
		return errors.New("match thresholds must be within [0,1]")
	}
	if c.Match.DurationToleranceMS < 0 {
		return errors.New("match.duration_tolerance_ms must be >= 0")
	}
	if c.AcoustID.MinScore < 0 || c.AcoustID.MinScore > 1 {
		return errors.New("acoustid.min_score must be within [0,1]")
	}
	for _, r := range c.Library.Roots {
		if r == "" || !filepath.IsAbs(r) {
			return fmt.Errorf("library root %q must be an absolute path", r)
		}
	}
	return nil
}

// splitListen validates host:port without accepting a hostname-less typo.
func splitListen(listen string) (host, port string, err error) {
	i := strings.LastIndex(listen, ":")
	if i < 0 || i == len(listen)-1 {
		return "", "", fmt.Errorf("server.listen %q is not host:port", listen)
	}
	host, port = listen[:i], listen[i+1:]
	if host == "" {
		return "", "", fmt.Errorf("server.listen %q has no host", listen)
	}
	var n int
	if _, err := fmt.Sscanf(port, "%d", &n); err != nil || n < 1 || n > 65535 {
		return "", "", fmt.Errorf("server.listen %q has an invalid port", listen)
	}
	return host, port, nil
}

// DBPath is the single source of truth for the SQLite location.
func (c Config) DBPath() string   { return filepath.Join(c.Server.DataDir, "lyra.db") }
func (c Config) CacheDir() string { return filepath.Join(c.Server.DataDir, "cache") }
func (c Config) WorkLockPath() string {
	return filepath.Join(c.Server.DataDir, "work.lock")
}
func (c Config) UploadDir() string { return filepath.Join(c.Server.DataDir, "uploads") }

// SessionTTL is the web session lifetime.
func (c Config) SessionTTL() time.Duration {
	return time.Duration(c.Server.SessionTTLHours) * time.Hour
}

// SortedRoots is used where stable root ordering matters.
func (c Config) SortedRoots() []string {
	roots := append([]string(nil), c.Library.Roots...)
	sort.Strings(roots)
	return roots
}

// SourceOrder returns the configured priority order, with any provider absent
// from the configured list appended in its existing order. This prevents a
// newly added YAML source from silently being ignored due to a stale TOML.
func (c Config) SourceOrder(kind string, known []string) []string {
	return c.SourceOrderFor(kind, known, false)
}

// SourceOrderFor adds the optional cjk_first set in front when cjk is true and
// routing is cjk_first. The configured priority order is otherwise preserved.
func (c Config) SourceOrderFor(kind string, known []string, cjk bool) []string {
	var preferred []string
	switch kind {
	case "cover":
		preferred = c.SourcePriority.Cover
	case "lyrics":
		preferred = c.SourcePriority.Lyrics
	default:
		preferred = c.SourcePriority.Tags
	}
	if cjk && c.SourcePriority.Routing == "cjk_first" && len(c.SourcePriority.CJKFirst) > 0 {
		preferred = append(append([]string(nil), c.SourcePriority.CJKFirst...), preferred...)
	}
	seen := map[string]bool{}
	var out []string
	for _, id := range preferred {
		if id != "" && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	for _, id := range known {
		if id != "" && !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	return out
}
