// Package audio contains container-level, read-only helpers. It never decodes
// audio; it reads headers/frames/metadata so the scanner and writer agree on
// where the encoded audio region begins and ends.
package audio

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type Format string

const (
	FLAC Format = "flac"
	MP3  Format = "mp3"
	OGG  Format = "ogg"
	M4A  Format = "m4a"
	APE  Format = "ape"
	WAV  Format = "wav"
)

var audioExts = map[string]Format{
	".flac": FLAC,
	".mp3":  MP3,
	".ogg":  OGG,
	".oga":  OGG,
	".opus": OGG,
	".m4a":  M4A,
	".mp4":  M4A,
	".aac":  Format("aac"),
	".wav":  WAV,
}

// FormatFromPath is intentionally ext-based; content is checked during parse.
func FormatFromPath(path string) (Format, bool) {
	f, ok := audioExts[strings.ToLower(filepath.Ext(path))]
	return f, ok
}

// IsSupportedAudio reports extensions the scanner accepts.
func IsSupportedAudio(path string) bool {
	_, ok := audioExts[strings.ToLower(filepath.Ext(path))]
	return ok
}

func syncsafe(b []byte) uint32 {
	return uint32(b[0])<<21 | uint32(b[1])<<14 | uint32(b[2])<<7 | uint32(b[3])
}

// ID3v2Size returns the total bytes occupied at the start by one or more
// consecutive ID3v2 tags. 0 means no ID3v2 header.
func ID3v2Size(f io.ReaderAt, size int64) (int64, error) {
	var off int64
	for i := 0; i < 4; i++ {
		if off+10 > size {
			break
		}
		h := make([]byte, 10)
		if _, err := f.ReadAt(h, off); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return off, err
		}
		if string(h[:3]) != "ID3" {
			break
		}
		// Version/revision sanity; the size is syncsafe in all v2.3/v2.4 tags.
		if h[3] < 2 || h[3] > 4 {
			break
		}
		n := int64(syncsafe(h[6:10]))
		if n < 0 || off+10+n > size {
			break
		}
		extra := int64(0)
		if h[3] == 4 && h[5]&0x10 != 0 {
			extra = 10 // footer
		}
		off += 10 + n + extra
	}
	return off, nil
}

// TagsAtEnd returns the number of bytes occupied by trailing ID3v1/APEv2 tags.
// The audio region is [start, size-endTags).
func TagsAtEnd(f io.ReaderAt, size int64) int64 {
	var end int64
	for i := 0; i < 3; i++ {
		changed := false
		limit := size - end
		if limit >= 128 {
			b := make([]byte, 3)
			if _, err := f.ReadAt(b, limit-128); err == nil && string(b) == "TAG" {
				end += 128
				changed = true
			}
		}
		if limit >= 32 {
			b := make([]byte, 32)
			if _, err := f.ReadAt(b, limit-32); err == nil && string(b[:8]) == "APETAGEX" {
				tagSize := int64(binary.LittleEndian.Uint32(b[12:16]))
				// The APE size field includes the footer, not an optional header.
				flags := binary.LittleEndian.Uint32(b[20:24])
				total := tagSize
				if flags&(1<<31) != 0 { // header present
					total += 32
				}
				if total > 0 && total <= limit {
					end += total
					changed = true
				}
			}
		}
		if !changed {
			break
		}
	}
	return end
}

// AudioRange returns [start,end) for the encoded audio region of FLAC/MP3.
func AudioRange(path string) (start, end int64, format Format, err error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0, "", err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return 0, 0, "", err
	}
	format, ok := FormatFromPath(path)
	if !ok {
		return 0, 0, "", fmt.Errorf("unsupported audio extension")
	}
	size := st.Size()
	switch format {
	case FLAC:
		meta, err := ParseFLAC(f, size)
		if err != nil {
			return 0, 0, format, err
		}
		return meta.AudioStart, size, format, nil
	case MP3:
		s, err := ID3v2Size(f, size)
		if err != nil {
			return 0, 0, format, err
		}
		end = size - TagsAtEnd(f, size)
		if s > end {
			s = 0
		}
		return s, end, format, nil
	default:
		return 0, 0, format, fmt.Errorf("audio-region hashing is only supported for FLAC and MP3")
	}
}

// AudioHash is the SHA-256 of the encoded audio region (FLAC frames / MP3 audio
// excluding ID3v2, ID3v1, APEv2). Verification compares this before/after.
func AudioHash(path string) (string, error) {
	format, ok := FormatFromPath(path)
	if !ok {
		return "", fmt.Errorf("unsupported audio extension")
	}
	return AudioHashFormat(path, format)
}

// AudioHashFormat is AudioHash with an explicit container format. It exists so
// the writer can hash extensionless temporary files without naming them with a
// media extension (hidden temp files must not be picked up as library media).
func AudioHashFormat(path string, format Format) (string, error) {
	if format != FLAC && format != MP3 {
		return "", fmt.Errorf("audio-region hash unsupported for %s", format)
	}
	start, end, _, err := audioRangeFormat(path, format)
	if err != nil {
		return "", err
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	if _, err := f.Seek(start, io.SeekStart); err != nil {
		return "", err
	}
	return hashReader(io.LimitReader(f, end-start))
}

func audioRangeFormat(path string, format Format) (start, end int64, f Format, err error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, 0, "", err
	}
	defer file.Close()
	st, err := file.Stat()
	if err != nil {
		return 0, 0, "", err
	}
	size := st.Size()
	switch format {
	case FLAC:
		meta, err := ParseFLAC(file, size)
		if err != nil {
			return 0, 0, format, err
		}
		return meta.AudioStart, size, format, nil
	case MP3:
		s, err := ID3v2Size(file, size)
		if err != nil {
			return 0, 0, format, err
		}
		end = size - TagsAtEnd(file, size)
		if s > end {
			s = 0
		}
		return s, end, format, nil
	}
	return 0, 0, format, fmt.Errorf("unsupported audio format")
}

// --- FLAC metadata -------------------------------------------------------

const (
	FLACStreamInfo    = 0
	FLACPadding       = 1
	FLACApplication   = 2
	FLACSeekTable     = 3
	FLACVorbisComment = 4
	FLACCueSheet      = 5
	FLACPicture       = 6
)

type FLACBlock struct {
	Type byte
	Data []byte
}

type FLACMeta struct {
	Blocks       []FLACBlock
	AudioStart   int64
	SampleRate   int
	Channels     int
	Bits         int
	TotalSamples uint64
	DurationMS   int64
}

// ParseFLAC reads all metadata blocks up to the first audio frame.
func ParseFLAC(r io.ReaderAt, size int64) (*FLACMeta, error) {
	h := make([]byte, 4)
	if _, err := r.ReadAt(h, 0); err != nil {
		return nil, err
	}
	if string(h) != "fLaC" {
		return nil, errors.New("not a FLAC stream (missing fLaC magic)")
	}
	m := &FLACMeta{}
	off := int64(4)
	for i := 0; i < 1024; i++ {
		if off+4 > size {
			return nil, errors.New("truncated FLAC metadata")
		}
		bh := make([]byte, 4)
		if _, err := r.ReadAt(bh, off); err != nil {
			return nil, err
		}
		last := bh[0]&0x80 != 0
		typ := bh[0] & 0x7f
		n := int64(bh[1])<<16 | int64(bh[2])<<8 | int64(bh[3])
		off += 4
		if n < 0 || off+n > size {
			return nil, errors.New("truncated FLAC metadata block")
		}
		data := make([]byte, n)
		if _, err := r.ReadAt(data, off); err != nil {
			return nil, err
		}
		m.Blocks = append(m.Blocks, FLACBlock{Type: typ, Data: data})
		off += n
		if typ == FLACStreamInfo {
			if len(data) < 34 {
				return nil, errors.New("invalid FLAC STREAMINFO")
			}
			m.SampleRate = int(data[10])<<12 | int(data[11])<<4 | int(data[12])>>4
			m.Channels = int((data[12]>>1)&0x7) + 1
			m.Bits = (int((data[12]&1)<<4) | int(data[13]>>4)) + 1
			m.TotalSamples = uint64(data[13]&0x0f)<<32 | uint64(data[14])<<24 | uint64(data[15])<<16 | uint64(data[16])<<8 | uint64(data[17])
			if m.SampleRate > 0 {
				m.DurationMS = int64(m.TotalSamples) * 1000 / int64(m.SampleRate)
			}
		}
		if last {
			m.AudioStart = off
			return m, nil
		}
	}
	return nil, errors.New("too many FLAC metadata blocks")
}

// VorbisComment is one KEY=value entry, preserving order and duplicates.
type VorbisComment struct {
	Key   string
	Value string
}

func (c VorbisComment) UpperKey() string { return strings.ToUpper(c.Key) }

// ParseVorbisComment parses a FLAC VORBIS_COMMENT block (without the 4-byte
// block header). It preserves repeated keys such as ARTIST.
func ParseVorbisComment(data []byte) (vendor string, comments []VorbisComment, err error) {
	if len(data) < 8 {
		return "", nil, errors.New("truncated Vorbis comment")
	}
	off := 0
	readStr := func() (string, error) {
		if off+4 > len(data) {
			return "", errors.New("truncated Vorbis comment length")
		}
		n := int(binary.LittleEndian.Uint32(data[off : off+4]))
		off += 4
		if n < 0 || off+n > len(data) {
			return "", errors.New("truncated Vorbis comment string")
		}
		s := string(data[off : off+n])
		off += n
		return s, nil
	}
	vendor, err = readStr()
	if err != nil {
		return "", nil, err
	}
	if off+4 > len(data) {
		return "", nil, errors.New("truncated Vorbis comment count")
	}
	n := int(binary.LittleEndian.Uint32(data[off : off+4]))
	off += 4
	if n < 0 || n > 1<<20 {
		return "", nil, errors.New("invalid Vorbis comment count")
	}
	for i := 0; i < n; i++ {
		s, err := readStr()
		if err != nil {
			return "", nil, err
		}
		k, v, ok := strings.Cut(s, "=")
		if !ok {
			continue
		}
		comments = append(comments, VorbisComment{Key: k, Value: v})
	}
	return vendor, comments, nil
}

// EncodeVorbisComment builds a VORBIS_COMMENT block body.
func EncodeVorbisComment(vendor string, comments []VorbisComment) []byte {
	var b bytes.Buffer
	_ = binary.Write(&b, binary.LittleEndian, uint32(len(vendor)))
	b.WriteString(vendor)
	_ = binary.Write(&b, binary.LittleEndian, uint32(len(comments)))
	for _, c := range comments {
		s := c.Key + "=" + c.Value
		_ = binary.Write(&b, binary.LittleEndian, uint32(len(s)))
		b.WriteString(s)
	}
	return b.Bytes()
}

// --- duration -------------------------------------------------------------

// DurationMS reads container/header timing without decoding audio. Returns 0
// with an error when it cannot determine duration; callers must not invent one.
func DurationMS(path string, format Format) (int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return 0, err
	}
	switch format {
	case FLAC:
		m, err := ParseFLAC(f, st.Size())
		if err != nil {
			return 0, err
		}
		return m.DurationMS, nil
	case MP3:
		return mp3Duration(f, st.Size())
	case OGG:
		return oggDuration(f, st.Size())
	case M4A:
		return m4aDuration(f, st.Size())
	default:
		return 0, fmt.Errorf("duration unsupported for %s", format)
	}
}

func mp3Duration(f *os.File, size int64) (int64, error) {
	start, _ := ID3v2Size(f, size)
	end := size - TagsAtEnd(f, size)
	if start < 0 || start >= end {
		return 0, errors.New("no MP3 audio")
	}
	// Find the first valid MPEG frame within 64 KiB; leading garbage is common.
	pos := start
	limit := start + 64*1024
	if limit > end {
		limit = end
	}
	var h mp3Header
	found := false
	for pos+4 <= limit {
		b := make([]byte, 4)
		if _, err := f.ReadAt(b, pos); err != nil {
			return 0, err
		}
		if hh, ok := parseMP3Header(b); ok {
			h = hh
			found = true
			break
		}
		pos++
	}
	if !found {
		return 0, errors.New("no valid MPEG audio frame")
	}
	// Xing/Info/VBRI: a frame count is cheaper and more accurate than a scan.
	if n, ok := mp3HeaderFrameCount(f, pos, h); ok && n > 0 {
		return n * int64(h.samplesPerFrame) * 1000 / int64(h.sampleRate), nil
	}
	// Scan frame headers. This reads headers only, never audio payloads.
	var samples int64
	frames := 0
	for pos+4 <= end && frames < 4_000_000 {
		b := make([]byte, 4)
		if _, err := f.ReadAt(b, pos); err != nil {
			break
		}
		hh, ok := parseMP3Header(b)
		if !ok {
			// If a few stray bytes appear, resync forward conservatively.
			if frames == 0 {
				pos++
				continue
			}
			break
		}
		if hh.sampleRate != h.sampleRate || hh.version != h.version || hh.layer != h.layer {
			break
		}
		samples += int64(hh.samplesPerFrame)
		frames++
		pos += int64(hh.frameLen)
	}
	if samples == 0 {
		return 0, errors.New("MP3 has no frames")
	}
	return samples * 1000 / int64(h.sampleRate), nil
}

type mp3Header struct {
	version         int // 1, 2, 25
	layer           int // 1, 2, 3
	bitrate         int // kbps
	sampleRate      int
	channels        int
	samplesPerFrame int
	frameLen        int
	hasCRC          bool
}

var bitrateTable = map[int]map[int][]int{
	1: {
		1: {0, 32, 64, 96, 128, 160, 192, 224, 256, 288, 320, 352, 384, 416, 448},
		2: {0, 32, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320, 384},
		3: {0, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320},
	},
	2: {
		1: {0, 32, 48, 56, 64, 80, 96, 112, 128, 144, 160, 176, 192, 224, 256},
		2: {0, 8, 16, 24, 32, 40, 48, 56, 64, 80, 96, 112, 128, 144, 160},
		3: {0, 8, 16, 24, 32, 40, 48, 56, 64, 80, 96, 112, 128, 144, 160},
	},
	25: {
		1: {0, 32, 48, 56, 64, 80, 96, 112, 128, 144, 160, 176, 192, 224, 256},
		2: {0, 8, 16, 24, 32, 40, 48, 56, 64, 80, 96, 112, 128, 144, 160},
		3: {0, 8, 16, 24, 32, 40, 48, 56, 64, 80, 96, 112, 128, 144, 160},
	},
}

var sampleRateTable = map[int][]int{
	1:  {44100, 48000, 32000},
	2:  {22050, 24000, 16000},
	25: {11025, 12000, 8000},
}

func parseMP3Header(b []byte) (mp3Header, bool) {
	if len(b) < 4 {
		return mp3Header{}, false
	}
	if b[0] != 0xff || b[1]&0xe0 != 0xe0 {
		return mp3Header{}, false
	}
	h := mp3Header{}
	verBits := (b[1] >> 3) & 0x03
	switch verBits {
	case 0:
		h.version = 25
	case 2:
		h.version = 2
	case 3:
		h.version = 1
	default:
		return mp3Header{}, false
	}
	layerBits := (b[1] >> 1) & 0x03
	switch layerBits {
	case 1:
		h.layer = 3
	case 2:
		h.layer = 2
	case 3:
		h.layer = 1
	default:
		return mp3Header{}, false
	}
	brIdx := int((b[2] >> 4) & 0x0f)
	srIdx := int((b[2] >> 2) & 0x03)
	if brIdx == 0 || brIdx == 15 || srIdx == 3 {
		return mp3Header{}, false
	}
	tblVer := 1
	if h.version != 1 {
		tblVer = 2
	}
	if h.version == 25 {
		tblVer = 25
	}
	bt := bitrateTable[tblVer][h.layer]
	if brIdx >= len(bt) {
		return mp3Header{}, false
	}
	h.bitrate = bt[brIdx]
	h.sampleRate = sampleRateTable[h.version][srIdx]
	h.channels = 2
	if (b[3]>>6)&0x03 == 3 {
		h.channels = 1
	}
	h.samplesPerFrame = 1152
	switch h.layer {
	case 1:
		h.samplesPerFrame = 384
	case 2:
		h.samplesPerFrame = 1152
	case 3:
		if h.version == 1 {
			h.samplesPerFrame = 1152
		} else {
			h.samplesPerFrame = 576
		}
	}
	h.hasCRC = b[1]&0x01 == 0
	if h.bitrate <= 0 || h.sampleRate <= 0 {
		return mp3Header{}, false
	}
	pad := int((b[2] >> 1) & 0x01)
	if h.layer == 1 {
		h.frameLen = (12*h.bitrate*1000/h.sampleRate + pad) * 4
	} else {
		h.frameLen = h.samplesPerFrame/8*h.bitrate*1000/h.sampleRate + pad
	}
	if h.frameLen < 24 {
		return mp3Header{}, false
	}
	return h, true
}

func mp3HeaderFrameCount(f *os.File, pos int64, h mp3Header) (int64, bool) {
	frame := make([]byte, h.frameLen)
	if _, err := f.ReadAt(frame, pos); err != nil {
		return 0, false
	}
	side := 32
	if h.version != 1 {
		side = 17
	}
	if h.channels == 1 {
		side = 17
		if h.version != 1 {
			side = 9
		}
	}
	off := 4 + side
	if h.hasCRC {
		off += 2
	}
	if off+8 <= len(frame) && (string(frame[off:off+4]) == "Xing" || string(frame[off:off+4]) == "Info") {
		flags := binary.BigEndian.Uint32(frame[off+4 : off+8])
		if flags&1 != 0 && off+12 <= len(frame) {
			return int64(binary.BigEndian.Uint32(frame[off+8 : off+12])), true
		}
	}
	if 36+18 <= len(frame) && string(frame[36:40]) == "VBRI" {
		return int64(binary.BigEndian.Uint32(frame[36+14 : 36+18])), true
	}
	return 0, false
}

func oggDuration(f *os.File, size int64) (int64, error) {
	head := make([]byte, 64*1024)
	n, _ := f.ReadAt(head, 0)
	head = head[:n]
	rate := 0
	preSkip := int64(0)
	if i := bytes.Index(head, []byte("\x01vorbis")); i >= 0 && i+16 <= len(head) {
		rate = int(binary.LittleEndian.Uint32(head[i+12 : i+16]))
	}
	if i := bytes.Index(head, []byte("OpusHead")); i >= 0 && i+12 <= len(head) {
		rate = 48000
		preSkip = int64(binary.LittleEndian.Uint16(head[i+10 : i+12]))
	}
	if rate == 0 {
		return 0, errors.New("unknown Ogg codec")
	}
	tailSize := int64(256 * 1024)
	if tailSize > size {
		tailSize = size
	}
	tail := make([]byte, tailSize)
	if _, err := f.ReadAt(tail, size-tailSize); err != nil {
		return 0, err
	}
	// Last page with a valid granule and EOS-ish content. Search backwards.
	granule := int64(-1)
	for i := len(tail) - 27; i >= 0; i-- {
		if string(tail[i:i+4]) != "OggS" {
			continue
		}
		g := int64(binary.LittleEndian.Uint64(tail[i+6 : i+14]))
		if g < 0 {
			continue
		}
		granule = g
		break
	}
	if granule < 0 {
		return 0, errors.New("Ogg duration not found")
	}
	granule -= preSkip
	if granule < 0 {
		granule = 0
	}
	return granule * 1000 / int64(rate), nil
}

func m4aDuration(f *os.File, size int64) (int64, error) {
	// Walk atoms recursively, looking for mvhd. Metadata boxes are tiny
	// relative to audio; a recursive reader avoids loading the file.
	var find func(off, limit int64) (int64, bool)
	find = func(off, limit int64) (int64, bool) {
		for off+8 <= limit {
			h := make([]byte, 8)
			if _, err := f.ReadAt(h, off); err != nil {
				return 0, false
			}
			sz := int64(binary.BigEndian.Uint32(h[:4]))
			typ := string(h[4:8])
			header := int64(8)
			if sz == 1 {
				ext := make([]byte, 8)
				if _, err := f.ReadAt(ext, off+8); err != nil {
					return 0, false
				}
				sz = int64(binary.BigEndian.Uint64(ext))
				header = 16
			} else if sz == 0 {
				sz = limit - off
			}
			if sz < header || off+sz > limit {
				return 0, false
			}
			payload := off + header
			payloadLen := sz - header
			if typ == "mvhd" {
				b := make([]byte, 32)
				if _, err := f.ReadAt(b, payload); err != nil {
					return 0, false
				}
				if b[0] == 1 {
					if len(b) < 32 {
						return 0, false
					}
					timescale := int64(binary.BigEndian.Uint32(b[20:24]))
					duration := int64(binary.BigEndian.Uint64(b[24:32]))
					if timescale > 0 {
						return duration * 1000 / timescale, true
					}
				} else {
					timescale := int64(binary.BigEndian.Uint32(b[12:16]))
					duration := int64(binary.BigEndian.Uint32(b[16:20]))
					if timescale > 0 {
						return duration * 1000 / timescale, true
					}
				}
				return 0, false
			}
			// Recurse only into container boxes that can hold moov/mvhd.
			if typ == "moov" || typ == "trak" || typ == "mdia" {
				if v, ok := find(payload, payload+payloadLen); ok {
					return v, true
				}
			}
			off += sz
		}
		return 0, false
	}
	d, ok := find(0, size)
	if !ok {
		return 0, errors.New("mvhd duration not found")
	}
	return d, nil
}

var _ = hashReader
