// Package scanner is read-only with respect to the library. It walks configured
// roots, hashes file facts (file_sig), reads tags/container duration, and derives
// external/embedded cover and lyrics state.
package scanner

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/dhowden/tag"

	"lyra/internal/audio"
	"lyra/internal/catalog"
	"lyra/internal/match"
)

type Scanner struct {
	Roots          []string
	FollowSymlinks bool
}

type Result struct {
	Roots       int      `json:"roots"`
	Files       int      `json:"files"`
	Scanned     int      `json:"scanned"`
	Unchanged   int      `json:"unchanged"`
	Errors      int      `json:"errors"`
	Incremental bool     `json:"incremental"`
	Warnings    []string `json:"warnings,omitempty"`
}

var lrcTimestamp = regexp.MustCompile(`\[\d{1,3}:\d{2}(?:[.:]\d{1,3})?\]`)

// HasTimeline reports whether text contains at least one LRC time tag.
func HasTimeline(text string) bool { return lrcTimestamp.MatchString(text) }

// FileSig is the scan-time fact signature. Writer compares it before writing.
func FileSig(relPath string, inode, size, mtimeNS int64) string {
	h := sha256.Sum256([]byte(fmt.Sprintf("%s|%d|%d|%d", relPath, inode, size, mtimeNS)))
	return hex.EncodeToString(h[:])
}

func (s *Scanner) Scan(ctx context.Context, store *catalog.Store, incremental bool) (Result, error) {
	res := Result{Roots: len(s.Roots), Incremental: incremental}
	if len(s.Roots) == 0 {
		return res, errors.New("no library roots configured")
	}
	startNS := time.Now().UnixNano()
	rootIDs, err := store.SyncRoots(ctx, s.Roots)
	if err != nil {
		return res, err
	}
	for _, root := range s.Roots {
		if err := ctx.Err(); err != nil {
			return res, err
		}
		rootID := rootIDs[root]
		st, err := os.Stat(root)
		if err != nil {
			res.Errors++
			res.Warnings = append(res.Warnings, fmt.Sprintf("%s: %v", root, err))
			continue
		}
		if !st.IsDir() {
			res.Errors++
			res.Warnings = append(res.Warnings, fmt.Sprintf("%s: not a directory", root))
			continue
		}
		realRoot, err := filepath.EvalSymlinks(root)
		if err != nil {
			realRoot = filepath.Clean(root)
		}
		w := &walker{s: s, store: store, root: filepath.Clean(root), realRoot: filepath.Clean(realRoot), rootID: rootID,
			visited: map[dirID]bool{}, dirs: map[string][]string{}, incremental: incremental, res: &res}
		w.walk(ctx, "")
		if len(res.Warnings) > 100 {
			res.Warnings = res.Warnings[:100]
		}
	}
	if err := ctx.Err(); err != nil {
		return res, err
	}
	// Pruning is deliberately all-or-nothing per scan: any walk/permission
	// error could otherwise make a still-existing track look deleted.
	if res.Errors == 0 {
		for _, root := range s.Roots {
			if _, err := store.PruneMissingTracks(ctx, rootIDs[root], startNS); err != nil {
				return res, err
			}
		}
	}
	if err := store.RecalcAlbums(ctx); err != nil {
		return res, err
	}
	return res, nil
}

type dirID struct{ dev, ino uint64 }

type walker struct {
	s           *Scanner
	store       *catalog.Store
	root        string
	realRoot    string
	rootID      int64
	visited     map[dirID]bool
	dirs        map[string][]string // abs dir -> lowercased entry names
	incremental bool
	res         *Result
}

func (w *walker) walk(ctx context.Context, relDir string) {
	if err := ctx.Err(); err != nil {
		return
	}
	absDir := filepath.Join(w.root, filepath.FromSlash(relDir))
	entries := w.entries(absDir)
	// Sort for deterministic output/error order.
	sort.Slice(entries, func(i, j int) bool { return entries[i] < entries[j] })
	for _, name := range entries {
		if err := ctx.Err(); err != nil {
			return
		}
		if strings.HasPrefix(name, ".") {
			continue
		}
		rel := name
		if relDir != "" {
			rel = relDir + "/" + name
		}
		abs := filepath.Join(w.root, filepath.FromSlash(rel))
		info, err := os.Lstat(abs)
		if err != nil {
			w.addErr(abs, err)
			continue
		}
		if info.Mode()&os.ModeSymlink != 0 {
			if !w.s.FollowSymlinks {
				continue
			}
			real, err := filepath.EvalSymlinks(abs)
			if err != nil {
				w.addErr(abs, err)
				continue
			}
			if !within(w.realRoot, real) {
				w.res.Errors++
				w.res.Warnings = append(w.res.Warnings, fmt.Sprintf("%s: symlink escapes root", rel))
				continue
			}
			info, err = os.Stat(real)
			if err != nil {
				w.addErr(abs, err)
				continue
			}
			abs = real
		}
		if info.IsDir() {
			id := statID(info)
			if id.ino != 0 && w.visited[id] {
				continue
			}
			w.visited[id] = true
			w.walk(ctx, rel)
			continue
		}
		if !info.Mode().IsRegular() {
			continue
		}
		if !audio.IsSupportedAudio(name) {
			continue
		}
		w.res.Files++
		if err := w.handleFile(ctx, rel, abs, info); err != nil {
			w.addErr(abs, err)
			continue
		}
	}
}

// RefreshTrack re-reads one library file and its sidecars. It is used for a
// stale track page after an external edit, so embedded cover/lyrics and tags
// are reflected immediately instead of waiting for the next full scan.
func RefreshTrack(ctx context.Context, store *catalog.Store, t catalog.Track) error {
	if t.Root == "" || t.RelPath == "" {
		return errors.New("track has no root/path")
	}
	root := filepath.Clean(t.Root)
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		realRoot = root
	}
	w := &walker{s: &Scanner{Roots: []string{root}}, store: store, root: root, realRoot: filepath.Clean(realRoot),
		rootID: t.RootID, visited: map[dirID]bool{}, dirs: map[string][]string{}, res: &Result{}}
	rel := filepath.FromSlash(t.RelPath)
	abs := filepath.Join(root, rel)
	info, err := os.Lstat(abs)
	if err != nil {
		return err
	}
	if info.IsDir() || info.Mode()&os.ModeSymlink != 0 || !info.Mode().IsRegular() {
		return errors.New("library file is not a regular file")
	}
	return w.handleFile(ctx, rel, abs, info)
}

func (w *walker) entries(absDir string) []string {
	if e, ok := w.dirs[absDir]; ok {
		return e
	}
	ents, err := os.ReadDir(absDir)
	if err != nil {
		w.addErr(absDir, err)
		w.dirs[absDir] = nil
		return nil
	}
	names := make([]string, 0, len(ents))
	for _, e := range ents {
		names = append(names, e.Name())
	}
	w.dirs[absDir] = names
	return names
}

func (w *walker) handleFile(ctx context.Context, rel, abs string, info os.FileInfo) error {
	st, _ := info.Sys().(*syscall.Stat_t)
	var inode int64
	if st != nil {
		inode = int64(st.Ino)
	}
	size := info.Size()
	mtimeNS := info.ModTime().UnixNano()
	relSlash := filepath.ToSlash(rel)
	sig := FileSig(relSlash, inode, size, mtimeNS)
	dirRel := filepath.ToSlash(filepath.Dir(relSlash))
	if dirRel == "." {
		dirRel = ""
	}
	dirAbs := filepath.Dir(abs)
	baseNoExt := strings.TrimSuffix(filepath.Base(rel), filepath.Ext(rel))
	coverExt, extCover, extLyrics := w.sidecars(dirAbs, baseNoExt)
	if w.incremental {
		if old, err := w.store.GetTrackByRootRel(ctx, w.rootID, relSlash); err == nil {
			if old.FileSig == sig && old.Size == size && old.MtimeNS == mtimeNS && old.Inode == inode {
				if err := w.store.UpdateExternalSidecars(ctx, old.ID, extCover, extLyrics); err != nil {
					return err
				}
				if err := w.store.TouchTrack(ctx, old.ID, time.Now().UnixNano()); err != nil {
					return err
				}
				w.res.Unchanged++
				return nil
			}
		}
	}
	_ = coverExt
	t, err := readFile(abs, relSlash, inode, size, mtimeNS, dirRel, w.rootID, sig, coverExt, extCover, extLyrics)
	if err != nil {
		return err
	}
	_, err = w.store.SaveScannedTrack(ctx, t)
	if err != nil {
		return err
	}
	w.res.Scanned++
	return nil
}

func (w *walker) sidecars(absDir, base string) (coverName string, cover bool, lyrics bool) {
	names := w.entries(absDir)
	lower := make(map[string]bool, len(names))
	for _, n := range names {
		lower[strings.ToLower(n)] = true
	}
	for _, prefix := range []string{"cover", "folder", "front"} {
		for _, ext := range []string{".jpg", ".jpeg", ".png", ".webp"} {
			if lower[prefix+ext] {
				cover = true
				coverName = prefix + ext
				break
			}
		}
		if cover {
			break
		}
	}
	if lower[strings.ToLower(base)+".lrc"] {
		lyrics = true
	}
	return
}

func readFile(abs, rel string, inode, size, mtimeNS int64, dirRel string, rootID int64, sig string, coverName string, extCover, extLyrics bool) (catalog.ScannedTrack, error) {
	format, _ := audio.FormatFromPath(abs)
	t := catalog.ScannedTrack{
		RootID: rootID, RelPath: rel, Inode: inode, Size: size, MtimeNS: mtimeNS,
		Format: string(format), FileSig: sig, CoverExternal: extCover, LyricsExternal: extLyrics,
	}
	dur, derr := audio.DurationMS(abs, format)
	if derr != nil {
		// A readable file with an unknown duration is still cataloged; the
		// matcher refuses automatic writes when either side lacks duration.
		t.DurationMS = 0
	}
	if dur > 0 {
		t.DurationMS = dur
	}
	var artists []string
	var title, album, albumArtist, year, genre, trackNo, discNo string
	var embeddedCover, embeddedLyrics, lyricsPlain bool
	var lyricsText string

	f, err := os.Open(abs)
	if err != nil {
		return t, err
	}
	m, terr := tag.ReadFrom(f)
	if terr == nil && m != nil {
		title = strings.TrimSpace(m.Title())
		album = strings.TrimSpace(m.Album())
		albumArtist = strings.TrimSpace(m.AlbumArtist())
		genre = strings.TrimSpace(m.Genre())
		if y := m.Year(); y > 0 {
			year = strconv.Itoa(y)
		}
		if n, _ := m.Track(); n > 0 {
			trackNo = strconv.Itoa(n)
		}
		if n, _ := m.Disc(); n > 0 {
			discNo = strconv.Itoa(n)
		}
		if a := strings.TrimSpace(m.Artist()); a != "" {
			artists = []string{a}
		}
		embeddedCover = m.Picture() != nil
		lyricsText = strings.TrimSpace(m.Lyrics())
		embeddedLyrics = lyricsText != ""
	} else if terr != nil && !errors.Is(terr, tag.ErrNoTagsFound) {
		// Malformed/unknown metadata is not fatal for scanning; it is recorded
		// by the caller's warning path only when audio itself is unreadable.
		// Keep zero tags; do not invent values.
	}
	f.Close()

	// dhowden joins the NUL-separated ID3v2.4 TPE1 values; read the frame
	// independently so multi-artist MP3s are not silently collapsed.
	if format == audio.MP3 {
		if vals, ok, ierr := audio.ID3v2TextValues(abs, "TPE1"); ierr == nil && ok && len(vals) > 0 {
			artists = vals
		}
	}

	if format == audio.FLAC {
		if mf, err := os.Open(abs); err == nil {
			if meta, perr := audio.ParseFLAC(mf, size); perr == nil {
				for _, b := range meta.Blocks {
					if b.Type != audio.FLACVorbisComment {
						continue
					}
					_, comments, err := audio.ParseVorbisComment(b.Data)
					if err != nil {
						continue
					}
					var raws []string
					for _, c := range comments {
						switch strings.ToUpper(c.Key) {
						case "ARTIST":
							raws = append(raws, c.Value)
						case "LYRICS", "UNSYNCEDLYRICS", "SYNCEDLYRICS":
							if strings.TrimSpace(c.Value) != "" && lyricsText == "" {
								lyricsText = c.Value
								embeddedLyrics = true
							}
						}
					}
					if len(raws) > 0 {
						artists = raws
					}
					if title == "" {
						title = firstComment(comments, "TITLE")
					}
					if album == "" {
						album = firstComment(comments, "ALBUM")
					}
					if albumArtist == "" {
						albumArtist = firstComment(comments, "ALBUMARTIST")
					}
					if year == "" {
						year = firstDateYear(firstComment(comments, "DATE"))
					}
					if genre == "" {
						genre = firstComment(comments, "GENRE")
					}
					if trackNo == "" {
						trackNo = firstComment(comments, "TRACKNUMBER")
					}
					if discNo == "" {
						discNo = firstComment(comments, "DISCNUMBER")
					}
					if embeddedLyrics {
						lyricsPlain = !HasTimeline(lyricsText)
					}
				}
			}
			mf.Close()
		}
		if embeddedLyrics {
			lyricsPlain = !HasTimeline(lyricsText)
		}
	} else if embeddedLyrics {
		lyricsPlain = !HasTimeline(lyricsText)
	}

	t.Album = album
	t.AlbumArtist = albumArtist
	if len(artists) == 0 && albumArtist != "" {
		// Do not invent an artist from albumartist; keep it strictly separate.
	}
	if album != "" {
		aa := albumArtist
		if aa == "" && len(artists) > 0 {
			aa = artists[0]
		}
		t.AlbumKey = fmt.Sprintf("%d|%s|%s", rootID, match.Normalize(aa), match.Normalize(album))
		t.AlbumDir = dirRel
	} else {
		t.AlbumKey = fmt.Sprintf("%d|dir|%s", rootID, dirRel)
		t.AlbumDir = dirRel
	}
	if title == "" && album == "" && len(artists) == 0 {
		// Directory fallback grouping still happens above; album display stays empty.
		t.Album = ""
	}

	if len(artists) > 0 {
		for _, a := range artists {
			if strings.TrimSpace(a) != "" {
				t.Tags = append(t.Tags, catalog.Tag{Field: "artist", Value: strings.TrimSpace(a), Source: "embedded"})
			}
		}
	}
	add := func(field, val string) {
		if strings.TrimSpace(val) != "" {
			t.Tags = append(t.Tags, catalog.Tag{Field: field, Value: strings.TrimSpace(val), Source: "embedded"})
		}
	}
	add("title", title)
	add("album", album)
	add("album_artist", albumArtist)
	add("year", year)
	add("genre", genre)
	add("track_number", trackNo)
	add("disc_number", discNo)

	t.CoverEmbedded = embeddedCover
	t.CoverState = "missing"
	if t.CoverExternal {
		t.CoverState = "external"
	} else if embeddedCover {
		t.CoverState = "embedded"
	}
	t.LyricsEmbedded = embeddedLyrics
	t.LyricsPlain = lyricsPlain
	t.LyricsState = "missing"
	if t.LyricsExternal {
		t.LyricsState = "external"
	} else if embeddedLyrics && !lyricsPlain {
		t.LyricsState = "embedded"
	} else if embeddedLyrics && lyricsPlain {
		t.LyricsState = "plain_only"
	}
	return t, nil
}

func firstComment(cs []audio.VorbisComment, key string) string {
	for _, c := range cs {
		if strings.EqualFold(c.Key, key) {
			return c.Value
		}
	}
	return ""
}

func firstDateYear(v string) string {
	v = strings.TrimSpace(v)
	if len(v) >= 4 {
		if _, err := strconv.Atoi(v[:4]); err == nil {
			return v[:4]
		}
	}
	if y := regexp.MustCompile(`\d{4}`).FindString(v); y != "" {
		return y
	}
	return ""
}

func (w *walker) addErr(path string, err error) {
	w.res.Errors++
	if len(w.res.Warnings) < 100 {
		w.res.Warnings = append(w.res.Warnings, fmt.Sprintf("%s: %v", path, err))
	}
}

func within(root, p string) bool {
	if p == root {
		return true
	}
	return strings.HasPrefix(p, root+string(filepath.Separator))
}

func statID(info os.FileInfo) dirID {
	st, _ := info.Sys().(*syscall.Stat_t)
	if st == nil {
		return dirID{}
	}
	return dirID{dev: uint64(st.Dev), ino: uint64(st.Ino)}
}
