// Package acoustid implements the optional AcoustID fingerprint stage. It is
// deliberately not a YAML source: identifying an untagged file requires the
// local fpcalc binary, then AcoustID's MusicBrainz-linked metadata. The stage
// only supplies local identity evidence; the normal tag chain remains the
// writer and still has to pass its own gates.
package acoustid

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"time"

	"lyra/internal/providers"
)

// LookupURL is the AcoustID web-service endpoint. This is the optional core
// fingerprint stage, not a YAML source rule.
const LookupURL = "https://api.acoustid.org/v2/lookup"

const maxFPCalcOutput = 1 << 20

// Options configures one lookup client. UserKey is optional before
// 2027-01-01 and required by AcoustID after that date.
type Options struct {
	AppKey    string
	UserKey   string
	UserAgent string
	MinScore  float64
	Timeout   time.Duration
}

// Fingerprint is what fpcalc returns for one audio file.
type Fingerprint struct {
	DurationMS  int64
	Fingerprint string
}

// Runner abstracts fpcalc so the lookup can be tested without an audio file.
type Runner interface {
	Run(ctx context.Context, audioPath string) (Fingerprint, error)
}

// FPCalc runs the local fpcalc executable with an argument array (never a
// shell) and parses its small JSON result.
type FPCalc struct {
	Path    string
	Timeout time.Duration
}

func (f FPCalc) Run(ctx context.Context, audioPath string) (Fingerprint, error) {
	if strings.TrimSpace(f.Path) == "" {
		return Fingerprint{}, errors.New("acoustid: fpcalc_path is empty")
	}
	timeout := f.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	cctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cmd := exec.CommandContext(cctx, f.Path, "-json", audioPath)
	out, err := cmd.Output()
	if err != nil {
		msg := ""
		var ee *exec.ExitError
		if errors.As(err, &ee) {
			msg = strings.TrimSpace(string(ee.Stderr))
		}
		if msg != "" {
			return Fingerprint{}, fmt.Errorf("fpcalc: %w: %s", err, msg)
		}
		return Fingerprint{}, fmt.Errorf("fpcalc: %w", err)
	}
	if len(out) > maxFPCalcOutput {
		return Fingerprint{}, errors.New("fpcalc output exceeds 1 MiB")
	}
	var raw struct {
		Duration    float64 `json:"duration"`
		Fingerprint string  `json:"fingerprint"`
	}
	if err := json.Unmarshal(out, &raw); err != nil {
		return Fingerprint{}, fmt.Errorf("fpcalc JSON: %w", err)
	}
	if raw.Duration <= 0 || strings.TrimSpace(raw.Fingerprint) == "" {
		return Fingerprint{}, errors.New("fpcalc returned no duration or fingerprint")
	}
	return Fingerprint{DurationMS: int64(math.Round(raw.Duration * 1000)), Fingerprint: strings.TrimSpace(raw.Fingerprint)}, nil
}

// Result is the subset of AcoustID's MusicBrainz metadata needed to fill
// missing local identity evidence. It is not a direct write candidate.
type Result struct {
	Score       float64  `json:"score"`
	RecordingID string   `json:"recording_id"`
	Title       string   `json:"title"`
	Artists     []string `json:"artists"`
	Album       string   `json:"album,omitempty"`
	AlbumID     string   `json:"album_id,omitempty"`
	AlbumType   string   `json:"album_type,omitempty"`
	DurationMS  int64    `json:"duration_ms,omitempty"`
}

// Client performs one optional fingerprint lookup. Doer is normally a
// providers.HTTPClient limited to api.acoustid.org.
type Client struct {
	Doer   providers.Doer
	Runner Runner
	Opt    Options
}

// Identify fingerprints the audio file, then resolves its AcoustID metadata.
func (c *Client) Identify(ctx context.Context, audioPath string) ([]Result, error) {
	if c == nil || c.Runner == nil {
		return nil, errors.New("acoustid: no fingerprint runner")
	}
	fp, err := c.Runner.Run(ctx, audioPath)
	if err != nil {
		return nil, err
	}
	return c.Lookup(ctx, fp.DurationMS, fp.Fingerprint)
}

// Lookup calls the AcoustID lookup endpoint. Only results at or above MinScore
// with a recording title and at least one artist are returned. Metadata is
// sorted by descending fingerprint score.
func (c *Client) Lookup(ctx context.Context, durationMS int64, fingerprint string) ([]Result, error) {
	if c == nil || c.Doer == nil {
		return nil, errors.New("acoustid: no HTTP doer")
	}
	if durationMS <= 0 {
		return nil, errors.New("acoustid: duration is empty")
	}
	if strings.TrimSpace(fingerprint) == "" {
		return nil, errors.New("acoustid: fingerprint is empty")
	}
	form := url.Values{}
	form.Set("format", "json")
	form.Set("meta", "recordings+releasegroups+compress")
	form.Set("duration", fmt.Sprint(int64(math.Round(float64(durationMS)/1000))))
	form.Set("fingerprint", fingerprint)
	headers := map[string][]string{
		"Content-Type": {"application/x-www-form-urlencoded"},
		"Accept":       {"application/json"},
	}
	if c.Opt.UserAgent != "" {
		headers["User-Agent"] = []string{c.Opt.UserAgent}
	}
	if c.Opt.AppKey != "" {
		headers["Acoustid-App-Key"] = []string{c.Opt.AppKey}
	}
	if c.Opt.UserKey != "" {
		headers["Acoustid-User-Key"] = []string{c.Opt.UserKey}
	}
	resp, err := c.Doer.Do(ctx, &providers.Request{
		Name: "acoustid", Method: "POST", URL: LookupURL, Body: []byte(form.Encode()),
		Headers: headers, Mode: "json", NoCache: true,
	})
	if err != nil {
		return nil, err
	}
	var raw struct {
		Status string `json:"status"`
		Error  struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
		Results []struct {
			Score      float64 `json:"score"`
			Recordings []struct {
				ID       string  `json:"id"`
				Title    string  `json:"title"`
				Duration float64 `json:"duration"`
				Artists  []struct {
					Name string `json:"name"`
				} `json:"artists"`
				ReleaseGroups []struct {
					ID    string `json:"id"`
					Title string `json:"title"`
					Type  string `json:"type"`
				} `json:"releasegroups"`
			} `json:"recordings"`
		} `json:"results"`
	}
	if err := json.Unmarshal(resp.Body, &raw); err != nil {
		return nil, fmt.Errorf("acoustid response: %w", err)
	}
	if raw.Status != "ok" {
		if raw.Error.Message != "" {
			return nil, fmt.Errorf("acoustid: %s (code %d)", raw.Error.Message, raw.Error.Code)
		}
		return nil, fmt.Errorf("acoustid: status %q", raw.Status)
	}
	var out []Result
	for _, rr := range raw.Results {
		if rr.Score < c.Opt.MinScore {
			continue
		}
		for _, rec := range rr.Recordings {
			if strings.TrimSpace(rec.Title) == "" {
				continue
			}
			var artists []string
			for _, a := range rec.Artists {
				if n := strings.TrimSpace(a.Name); n != "" {
					artists = append(artists, n)
				}
			}
			if len(artists) == 0 {
				continue
			}
			r := Result{Score: rr.Score, RecordingID: rec.ID, Title: rec.Title, Artists: artists,
				DurationMS: int64(math.Round(rec.Duration * 1000))}
			if len(rec.ReleaseGroups) > 0 {
				rg := rec.ReleaseGroups[0]
				r.Album, r.AlbumID, r.AlbumType = rg.Title, rg.ID, rg.Type
			}
			out = append(out, r)
		}
	}
	// Stable sort keeps the API order among equal scores.
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j].Score > out[j-1].Score; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out, nil
}

// ReadKeyFile reads a one-line secret file and trims trailing whitespace.
func ReadKeyFile(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", errors.New("path is empty")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	s := strings.TrimSpace(string(b))
	if s == "" {
		return "", errors.New("key file is empty")
	}
	return s, nil
}
