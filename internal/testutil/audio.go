// Package testutil builds tiny synthetic FLAC/MP3 files for tests. It is never
// used by the server binary and never downloads audio.
package testutil

import (
	"encoding/base64"
	"encoding/binary"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/bogem/id3v2/v2"
)

// PNG1x1 is a real 1x1 transparent PNG used only for image-validation tests.
const PNG1x1B64 = "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mP8z8BQDwAFgwJ/l9M1WQAAAABJRU5ErkJggg=="

func PNG1x1() []byte {
	b, err := base64.StdEncoding.DecodeString(PNG1x1B64)
	if err != nil {
		panic(err)
	}
	return b
}

type Options struct {
	Comments   map[string][]string
	Picture    bool
	Lyrics     string
	DurationMS int64
}

func appendU32(b []byte, n uint32) []byte {
	var x [4]byte
	binary.BigEndian.PutUint32(x[:], n)
	return append(b, x[:]...)
}

func appendLE32(b []byte, n uint32) []byte {
	var x [4]byte
	binary.LittleEndian.PutUint32(x[:], n)
	return append(b, x[:]...)
}

type flacBlock struct {
	typ  byte
	data []byte
}

func pictureBlock(data []byte, mime string) []byte {
	var b []byte
	b = appendU32(b, 3)
	b = appendU32(b, uint32(len(mime)))
	b = append(b, mime...)
	b = appendU32(b, 0)
	b = appendU32(b, 1)
	b = appendU32(b, 1)
	b = appendU32(b, 8)
	b = appendU32(b, 0)
	b = appendU32(b, uint32(len(data)))
	b = append(b, data...)
	return b
}

// WriteFLACBytes is the actual writer.
func WriteFLACBytes(path string, opt Options) error {
	if opt.DurationMS <= 0 {
		opt.DurationMS = 10000
	}
	rate := 44100
	samples := uint64(opt.DurationMS) * uint64(rate) / 1000
	si := make([]byte, 34)
	binary.BigEndian.PutUint16(si[0:2], 4096)
	binary.BigEndian.PutUint16(si[2:4], 4096)
	si[10] = byte(rate >> 12)
	si[11] = byte(rate >> 4)
	si[12] = byte((rate&0x0f)<<4) | byte(((16-1)>>4)&1)
	si[13] = byte(((16-1)&0x0f)<<4) | byte((samples>>32)&0x0f)
	si[14] = byte(samples >> 24)
	si[15] = byte(samples >> 16)
	si[16] = byte(samples >> 8)
	si[17] = byte(samples)
	blocks := []flacBlock{{typ: 0, data: si}}
	if len(opt.Comments) > 0 || opt.Lyrics != "" {
		comments := map[string][]string{}
		for k, vs := range opt.Comments {
			comments[strings.ToUpper(k)] = append([]string(nil), vs...)
		}
		if opt.Lyrics != "" {
			comments["LYRICS"] = []string{opt.Lyrics}
		}
		var keys []string
		for k := range comments {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		var body []byte
		vendor := "lyra-test"
		body = appendLE32(body, uint32(len(vendor)))
		body = append(body, vendor...)
		count := 0
		for _, k := range keys {
			count += len(comments[k])
		}
		body = appendLE32(body, uint32(count))
		for _, k := range keys {
			for _, v := range comments[k] {
				entry := k + "=" + v
				body = appendLE32(body, uint32(len(entry)))
				body = append(body, entry...)
			}
		}
		blocks = append(blocks, flacBlock{typ: 4, data: body})
	}
	if opt.Picture {
		blocks = append(blocks, flacBlock{typ: 6, data: pictureBlock(PNG1x1(), "image/png")})
	}
	var out []byte
	out = append(out, []byte("fLaC")...)
	for i, b := range blocks {
		last := byte(0)
		if i == len(blocks)-1 {
			last = 0x80
		}
		out = append(out, last|(b.typ&0x7f), byte(len(b.data)>>16), byte(len(b.data)>>8), byte(len(b.data)))
		out = append(out, b.data...)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, out, 0o644)
}

// WriteMP3 writes one valid MPEG1 Layer III 128kbps 44.1kHz frame (with zero
// payload). Real decoding is not needed for tag/container verification tests.
func WriteMP3(path string, opt Options) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	// 417-byte frame, 128 kbps, 44.1 kHz, stereo.
	frame := make([]byte, 417)
	frame[0], frame[1], frame[2], frame[3] = 0xff, 0xfb, 0x90, 0x00
	if err := os.WriteFile(path, frame, 0o644); err != nil {
		return err
	}
	if len(opt.Comments) == 0 && opt.Lyrics == "" && !opt.Picture {
		return nil
	}
	t, err := id3v2.Open(path, id3v2.Options{Parse: true})
	if err != nil {
		return err
	}
	defer t.Close()
	t.SetVersion(4)
	if vs := opt.Comments["title"]; len(vs) > 0 {
		t.SetTitle(vs[0])
	}
	if vs := opt.Comments["artist"]; len(vs) > 0 {
		t.DeleteFrames("TPE1")
		t.AddTextFrame("TPE1", id3v2.EncodingUTF8, strings.Join(vs, "\x00"))
	}
	if vs := opt.Comments["album"]; len(vs) > 0 {
		t.SetAlbum(vs[0])
	}
	if opt.Lyrics != "" {
		t.AddUnsynchronisedLyricsFrame(id3v2.UnsynchronisedLyricsFrame{Encoding: id3v2.EncodingUTF8, Language: "eng", Lyrics: opt.Lyrics})
	}
	if opt.Picture {
		t.AddAttachedPicture(id3v2.PictureFrame{Encoding: id3v2.EncodingUTF8, MimeType: "image/png", PictureType: 3, Description: "cover", Picture: PNG1x1()})
	}
	if err := t.Save(); err != nil {
		return err
	}
	return nil
}

// PNGBytes returns a real PNG for sidecar/cover tests.
func PNGBytes() []byte { return PNG1x1() }
