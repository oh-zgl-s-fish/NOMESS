// Package providers holds the canonical candidate model and the generic HTTP
// client used by the YAML rule engine. Site knowledge lives in YAML only.
package providers

import (
	"fmt"
	"time"
)

// SearchInput is the whitelisted input available to rule templates.
type SearchInput struct {
	Title      string `json:"title"`
	Artist     string `json:"artist"`
	Album      string `json:"album,omitempty"`
	DurationMS int64  `json:"duration_ms"`
	TrackID    int64  `json:"track_id,omitempty"`
}

// Candidate is the normalized result of a YAML mapping. Fields not known to
// the engine are kept in Extra but are not written implicitly.
type Candidate struct {
	Provider    string         `json:"provider"`
	ProviderID  string         `json:"provider_id"`
	ProviderURL string         `json:"provider_url,omitempty"`
	RuleSHA     string         `json:"rule_sha,omitempty"`
	Title       string         `json:"title"`
	Artists     []string       `json:"artists"`
	Album       string         `json:"album,omitempty"`
	AlbumID     string         `json:"album_id,omitempty"`
	AlbumArtist string         `json:"album_artist,omitempty"`
	ReleaseDate string         `json:"release_date,omitempty"`
	ReleaseMS   int64          `json:"release_ms,omitempty"`
	Year        string         `json:"year,omitempty"`
	Genre       string         `json:"genre,omitempty"`
	TrackNumber int            `json:"track_number,omitempty"`
	DiscNumber  int            `json:"disc_number,omitempty"`
	DurationMS  int64          `json:"duration_ms"`
	CoverURL    string         `json:"cover_url,omitempty"`
	LyricURL    string         `json:"lyric_url,omitempty"`
	Extra       map[string]any `json:"extra,omitempty"`
}

// Lyrics is the normalized output of a lyrics section.
type Lyrics struct {
	LRC      string `json:"lrc,omitempty"`
	Format   string `json:"format,omitempty"`
	Timeline bool   `json:"timeline"`
}

// ErrorClass is the shared classification for provider failures. It is used in
// DB health, job errors, and HTTP responses; never collapse these into
// "no match".
type ErrorClass string

const (
	ClassSchema     ErrorClass = "schema_error"
	ClassRisk       ErrorClass = "risk_control"
	ClassHeader     ErrorClass = "header_error"
	ClassPaywall    ErrorClass = "paywalled"
	ClassBlocked    ErrorClass = "blocked"
	ClassNoResult   ErrorClass = "no_result"
	ClassRule       ErrorClass = "rule_error"
	ClassConfig     ErrorClass = "config_error"
	ClassNetwork    ErrorClass = "network_error"
	ClassRateLimit  ErrorClass = "rate_limited"
	ClassNotAllowed ErrorClass = "not_allowed"
)

type Error struct {
	Class      ErrorClass    `json:"class"`
	Provider   string        `json:"provider,omitempty"`
	Message    string        `json:"message"`
	HTTPStatus int           `json:"http_status,omitempty"`
	Body       string        `json:"body,omitempty"`
	RetryAfter time.Duration `json:"retry_after,omitempty"`
}

func (e *Error) Error() string {
	if e == nil {
		return ""
	}
	if e.Provider != "" {
		return fmt.Sprintf("provider %s: %s: %s", e.Provider, e.Class, e.Message)
	}
	return fmt.Sprintf("%s: %s", e.Class, e.Message)
}

// IsNoResult reports the one class that means the upstream answered correctly
// and simply had no rows.
func (e *Error) IsNoResult() bool { return e != nil && e.Class == ClassNoResult }

func IsClass(err error, c ErrorClass) bool {
	if pe, ok := err.(*Error); ok {
		return pe.Class == c
	}
	return false
}

// RequestStats is per-provider accounting returned to the worker.
type RequestStats struct {
	Requests int
	Errors   int
	Schema   int
}
