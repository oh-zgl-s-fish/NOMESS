package writer

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"os"
	"strconv"
	"strings"

	"github.com/bogem/id3v2/v2"
	"github.com/dhowden/tag"

	"lyra/internal/audio"
)

// snapshot is the writer's read-only view of the meaningful tag fields.
type snapshot struct {
	Title         string
	Artists       []string
	Album         string
	AlbumArtist   string
	Year          string
	Genre         string
	TrackNumber   string
	DiscNumber    string
	Lyrics        string
	EmbeddedCover bool
	CoverHash     string
}

func (s snapshot) values(field string) []string {
	switch field {
	case "title":
		return one(s.Title)
	case "artists":
		return append([]string(nil), s.Artists...)
	case "album":
		return one(s.Album)
	case "album_artist":
		return one(s.AlbumArtist)
	case "year":
		return one(s.Year)
	case "genre":
		return one(s.Genre)
	case "track_number":
		return one(s.TrackNumber)
	case "disc_number":
		return one(s.DiscNumber)
	}
	return nil
}

func one(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return []string{s}
}

func (s snapshot) same(o snapshot) bool {
	return s.Title == o.Title && strings.Join(s.Artists, "\x00") == strings.Join(o.Artists, "\x00") &&
		s.Album == o.Album && s.AlbumArtist == o.AlbumArtist && s.Year == o.Year && s.Genre == o.Genre &&
		s.TrackNumber == o.TrackNumber && s.DiscNumber == o.DiscNumber
}

// readSnapshot uses only the read-only tag library (plus the raw FLAC Vorbis
// comment reader for repeated ARTIST fields). It never calls writer code.
func readSnapshot(path string) (snapshot, error) {
	s := snapshot{}
	f, err := os.Open(path)
	if err != nil {
		return s, err
	}
	m, terr := tag.ReadFrom(f)
	f.Close()
	if terr == nil && m != nil {
		s.Title = strings.TrimSpace(m.Title())
		s.Album = strings.TrimSpace(m.Album())
		s.AlbumArtist = strings.TrimSpace(m.AlbumArtist())
		s.Genre = strings.TrimSpace(m.Genre())
		if y := m.Year(); y > 0 {
			s.Year = strconv.Itoa(y)
		}
		if n, _ := m.Track(); n > 0 {
			s.TrackNumber = strconv.Itoa(n)
		}
		if n, _ := m.Disc(); n > 0 {
			s.DiscNumber = strconv.Itoa(n)
		}
		if a := m.Artist(); a != "" {
			for _, part := range strings.Split(a, "\x00") {
				if part = strings.TrimSpace(part); part != "" {
					s.Artists = append(s.Artists, part)
				}
			}
		}
		s.Lyrics = strings.TrimSpace(m.Lyrics())
		if pic := m.Picture(); pic != nil {
			s.EmbeddedCover = true
			s.CoverHash = sha256Hex(pic.Data)
		}
	} else if terr != nil && !errors.Is(terr, tag.ErrNoTagsFound) {
		// Malformed metadata is a verification failure; do not guess values.
		return s, terr
	}
	// Independent raw readers cover formats/fields dhowden joins or drops.
	if vals, ok, err := audio.ID3v2TextValues(path, "TPE1"); err == nil && ok {
		s.Artists = append([]string(nil), vals...)
	}
	if isFLACFile(path) {
		if snap, err := flacSnapshot(path); err == nil {
			if len(snap.Artists) > 0 {
				s.Artists = snap.Artists
			}
			if snap.Title != "" {
				s.Title = snap.Title
			}
			if snap.Album != "" {
				s.Album = snap.Album
			}
			if snap.AlbumArtist != "" {
				s.AlbumArtist = snap.AlbumArtist
			}
			if snap.Year != "" {
				s.Year = snap.Year
			}
			if snap.Genre != "" {
				s.Genre = snap.Genre
			}
			if snap.TrackNumber != "" {
				s.TrackNumber = snap.TrackNumber
			}
			if snap.DiscNumber != "" {
				s.DiscNumber = snap.DiscNumber
			}
			if snap.Lyrics != "" {
				s.Lyrics = snap.Lyrics
			}
			if snap.EmbeddedCover {
				s.EmbeddedCover = true
			}
		}
	}
	return s, nil
}

func flacSnapshot(path string) (snapshot, error) {
	f, err := os.Open(path)
	if err != nil {
		return snapshot{}, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return snapshot{}, err
	}
	m, err := audio.ParseFLAC(f, st.Size())
	if err != nil {
		return snapshot{}, err
	}
	cs := map[string][]string{}
	coverHash := ""
	for _, b := range m.Blocks {
		if b.Type == audio.FLACPicture {
			cs["__picture"] = append(cs["__picture"], "1")
			if data, derr := flacPictureData(b.Data); derr == nil {
				coverHash = sha256Hex(data)
			}
		}
		if b.Type != audio.FLACVorbisComment {
			continue
		}
		_, comments, err := audio.ParseVorbisComment(b.Data)
		if err != nil {
			continue
		}
		for _, c := range comments {
			k := strings.ToUpper(c.Key)
			cs[k] = append(cs[k], c.Value)
		}
	}
	s := snapshot{}
	s.Title = first(cs["TITLE"])
	s.Artists = append(s.Artists, cs["ARTIST"]...)
	s.Album = first(cs["ALBUM"])
	s.AlbumArtist = first(cs["ALBUMARTIST"])
	s.Year = yearFromDate(firstOr(cs["DATE"], cs["YEAR"]))
	s.Genre = first(cs["GENRE"])
	s.TrackNumber = first(cs["TRACKNUMBER"])
	s.DiscNumber = first(cs["DISCNUMBER"])
	s.Lyrics = firstNonEmpty(first(cs["LYRICS"]), first(cs["UNSYNCEDLYRICS"]), first(cs["SYNCEDLYRICS"]))
	s.EmbeddedCover = len(cs["__picture"]) > 0
	if coverHash != "" {
		s.CoverHash = coverHash
	}
	return s, nil
}

func first(v []string) string {
	if len(v) == 0 {
		return ""
	}
	return strings.TrimSpace(v[0])
}
func firstOr(v []string, alt []string) string {
	if x := first(v); x != "" {
		return x
	}
	return first(alt)
}
func firstNonEmpty(vs ...string) string {
	for _, v := range vs {
		if strings.TrimSpace(v) != "" {
			return strings.TrimSpace(v)
		}
	}
	return ""
}
func yearFromDate(v string) string {
	v = strings.TrimSpace(v)
	if len(v) >= 4 {
		if _, err := strconv.Atoi(v[:4]); err == nil {
			return v[:4]
		}
	}
	return v
}

var flacFieldKeys = map[string][]string{
	"title":        {"TITLE"},
	"artists":      {"ARTIST"},
	"album":        {"ALBUM"},
	"album_artist": {"ALBUMARTIST"},
	"year":         {"DATE", "YEAR"},
	"genre":        {"GENRE"},
	"track_number": {"TRACKNUMBER"},
	"disc_number":  {"DISCNUMBER"},
}

// writeFLACTemp builds a new FLAC file at temp from the original + desired tag
// values. Only the VORBIS_COMMENT block is replaced; other metadata blocks
// (including PICTURE and all audio frames) are preserved byte-for-byte.
func writeFLACTemp(original, temp string, changes map[string][]string, mode os.FileMode, embed embeddedMedia) error {
	f, err := os.Open(original)
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	meta, err := audio.ParseFLAC(f, st.Size())
	if err != nil {
		return err
	}
	var oldComments []audio.VorbisComment
	vendor := "reference libFLAC"
	for _, b := range meta.Blocks {
		if b.Type == audio.FLACVorbisComment {
			v, cs, err := audio.ParseVorbisComment(b.Data)
			if err != nil {
				return err
			}
			if v != "" {
				vendor = v
			}
			oldComments = cs
			break
		}
	}
	drop := map[string]bool{}
	for field := range changes {
		for _, k := range flacFieldKeys[field] {
			drop[strings.ToUpper(k)] = true
		}
	}
	if embed.lyricsSet {
		for _, k := range []string{"LYRICS", "UNSYNCEDLYRICS", "SYNCEDLYRICS"} {
			drop[k] = true
		}
	}
	var comments []audio.VorbisComment
	for _, c := range oldComments {
		if drop[strings.ToUpper(c.Key)] {
			continue
		}
		comments = append(comments, c)
	}
	for field, vals := range changes {
		keys := flacFieldKeys[field]
		if len(keys) == 0 {
			continue
		}
		for _, v := range vals {
			if strings.TrimSpace(v) == "" {
				continue
			}
			comments = append(comments, audio.VorbisComment{Key: keys[0], Value: v})
		}
	}
	if embed.lyricsSet && strings.TrimSpace(embed.lyrics) != "" {
		comments = append(comments, audio.VorbisComment{Key: "LYRICS", Value: embed.lyrics})
	}
	commentData := audio.EncodeVorbisComment(vendor, comments)
	// Rebuild metadata; replace the first comment block in place, or insert
	// directly after STREAMINFO when there was none.
	out := make([]audio.FLACBlock, 0, len(meta.Blocks)+1)
	replaced := false
	inserted := false
	for _, b := range meta.Blocks {
		if b.Type == audio.FLACVorbisComment {
			if !replaced {
				out = append(out, audio.FLACBlock{Type: audio.FLACVorbisComment, Data: commentData})
				replaced = true
			}
			continue
		}
		if b.Type == audio.FLACPicture && embed.cover != nil {
			continue
		}
		out = append(out, b)
		if b.Type == audio.FLACStreamInfo && !replaced && !inserted {
			// Insert lazily only if no existing comment was found later: this
			// keeps the comment block immediately after STREAMINFO.
			// We still let a later existing comment replace it.
			out = append(out, audio.FLACBlock{Type: audio.FLACVorbisComment, Data: commentData})
			replaced = true
			inserted = true
		}
	}
	if !replaced {
		out = append(out, audio.FLACBlock{Type: audio.FLACVorbisComment, Data: commentData})
	}
	if embed.cover != nil {
		pic, err := flacPictureBlock(embed.cover, embed.coverMIME)
		if err != nil {
			return err
		}
		out = append(out, audio.FLACBlock{Type: audio.FLACPicture, Data: pic})
	}
	_ = inserted
	of, err := os.OpenFile(temp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	defer of.Close()
	if _, err := of.Write([]byte("fLaC")); err != nil {
		return err
	}
	for i, b := range out {
		last := byte(0)
		if i == len(out)-1 {
			last = 0x80
		}
		h := []byte{last | (b.Type & 0x7f), byte(len(b.Data) >> 16), byte(len(b.Data) >> 8), byte(len(b.Data))}
		if _, err := of.Write(h); err != nil {
			return err
		}
		if _, err := of.Write(b.Data); err != nil {
			return err
		}
	}
	if _, err := f.Seek(meta.AudioStart, 0); err != nil {
		return err
	}
	if _, err := copyAll(of, f); err != nil {
		return err
	}
	if err := of.Sync(); err != nil {
		return err
	}
	return of.Close()
}

// writeMP3Temp rewrites only the ID3v2 tag at the start, then copies the audio
// plus any trailing ID3v1/APE bytes from the original without modification.
func writeMP3Temp(original, temp string, changes map[string][]string, mode os.FileMode, embed embeddedMedia) error {
	origFile, err := os.Open(original)
	if err != nil {
		return err
	}
	t, err := id3v2.ParseReader(origFile, id3v2.Options{Parse: true})
	if err != nil {
		origFile.Close()
		return err
	}
	defer t.Close()
	t.SetVersion(4)
	t.SetDefaultEncoding(id3v2.EncodingUTF8)
	for field, vals := range changes {
		switch field {
		case "title":
			t.DeleteFrames(t.CommonID("Title"))
			t.AddTextFrame(t.CommonID("Title"), id3v2.EncodingUTF8, first(vals))
		case "artists":
			t.DeleteFrames("TPE1")
			if len(vals) > 0 {
				t.AddTextFrame("TPE1", id3v2.EncodingUTF8, strings.Join(vals, "\x00"))
			}
		case "album":
			t.DeleteFrames(t.CommonID("Album/Movie/Show title"))
			t.AddTextFrame(t.CommonID("Album/Movie/Show title"), id3v2.EncodingUTF8, first(vals))
		case "album_artist":
			t.DeleteFrames("TPE2")
			if v := first(vals); v != "" {
				t.AddTextFrame("TPE2", id3v2.EncodingUTF8, v)
			}
		case "year":
			t.DeleteFrames("TDRC")
			t.DeleteFrames("TYER")
			t.DeleteFrames("TDAT")
			t.DeleteFrames("TIME")
			if v := first(vals); v != "" {
				t.AddTextFrame("TDRC", id3v2.EncodingUTF8, v)
			}
		case "genre":
			t.DeleteFrames(t.CommonID("Content type"))
			if v := first(vals); v != "" {
				t.AddTextFrame(t.CommonID("Content type"), id3v2.EncodingUTF8, v)
			}
		case "track_number":
			t.DeleteFrames("TRCK")
			if v := first(vals); v != "" {
				t.AddTextFrame("TRCK", id3v2.EncodingUTF8, v)
			}
		case "disc_number":
			t.DeleteFrames("TPOS")
			if v := first(vals); v != "" {
				t.AddTextFrame("TPOS", id3v2.EncodingUTF8, v)
			}
		default:
			return fmt.Errorf("unsupported tag field %q", field)
		}
	}
	if embed.lyricsSet {
		t.DeleteFrames("USLT")
		if strings.TrimSpace(embed.lyrics) != "" {
			t.AddUnsynchronisedLyricsFrame(id3v2.UnsynchronisedLyricsFrame{
				Encoding: id3v2.EncodingUTF8, Language: "eng", Lyrics: embed.lyrics,
			})
		}
	}
	if embed.cover != nil {
		t.DeleteFrames("APIC")
		t.AddAttachedPicture(id3v2.PictureFrame{
			Encoding: id3v2.EncodingUTF8, MimeType: embed.coverMIME,
			PictureType: id3v2.PTFrontCover, Picture: embed.cover,
		})
	}
	start, end, _, err := audio.AudioRange(original)
	if err != nil {
		return err
	}
	of, err := os.OpenFile(temp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	defer of.Close()
	if _, err := t.WriteTo(of); err != nil {
		return err
	}
	src, err := os.Open(original)
	if err != nil {
		return err
	}
	defer src.Close()
	if _, err := src.Seek(start, 0); err != nil {
		return err
	}
	if _, err := copyAll(of, ioLimit(src, end-start)); err != nil {
		return err
	}
	if err := of.Sync(); err != nil {
		return err
	}
	return of.Close()
}

// embeddedMedia is an optional in-file media payload written with the tag
// operation. The callers that use it are the automatic cover/lyrics path.
type embeddedMedia struct {
	cover     []byte
	coverMIME string
	lyrics    string
	lyricsSet bool
}

func flacPictureData(block []byte) ([]byte, error) {
	if len(block) < 8 {
		return nil, errors.New("short FLAC picture block")
	}
	off := 0
	readU32 := func() (uint32, bool) {
		if off+4 > len(block) {
			return 0, false
		}
		v := binary.BigEndian.Uint32(block[off : off+4])
		off += 4
		return v, true
	}
	skip := func(n uint64) bool {
		if n > uint64(len(block)-off) {
			return false
		}
		off += int(n)
		return true
	}
	if _, ok := readU32(); !ok {
		return nil, errors.New("bad FLAC picture type")
	}
	mimeLen, ok := readU32()
	if !ok || !skip(uint64(mimeLen)) {
		return nil, errors.New("bad FLAC picture mime")
	}
	descLen, ok := readU32()
	if !ok || !skip(uint64(descLen)) {
		return nil, errors.New("bad FLAC picture description")
	}
	for i := 0; i < 4; i++ {
		if _, ok := readU32(); !ok {
			return nil, errors.New("bad FLAC picture dimensions")
		}
	}
	dataLen, ok := readU32()
	if !ok || !skip(uint64(dataLen)) {
		return nil, errors.New("bad FLAC picture data")
	}
	if uint64(dataLen) > uint64(len(block)-off) {
		return nil, errors.New("truncated FLAC picture data")
	}
	return append([]byte(nil), block[off:off+int(dataLen)]...), nil
}

func flacPictureBlock(data []byte, mime string) ([]byte, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode embedded cover: %w", err)
	}
	if mime == "" {
		mime = "image/jpeg"
	}
	var b bytes.Buffer
	put := func(v uint32) {
		var p [4]byte
		binary.BigEndian.PutUint32(p[:], v)
		b.Write(p[:])
	}
	b.Write([]byte{0, 0, 0, 3})
	put(uint32(len(mime)))
	b.WriteString(mime)
	put(0)
	put(uint32(cfg.Width))
	put(uint32(cfg.Height))
	put(24)
	put(0)
	put(uint32(len(data)))
	b.Write(data)
	return b.Bytes(), nil
}

func isFLACFile(path string) bool {
	if strings.HasSuffix(strings.ToLower(path), ".flac") {
		return true
	}
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	var b [4]byte
	if _, err := f.Read(b[:]); err != nil {
		return false
	}
	return string(b[:]) == "fLaC"
}
