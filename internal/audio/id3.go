package audio

import (
	"encoding/binary"
	"errors"
	"os"
	"strings"
	"unicode/utf16"
)

// ID3v2TextValues reads one text frame (e.g. TPE1) directly from an ID3v2.3/
// ID3v2.4 tag and preserves ID3v2.4's NUL-separated multiple values. This is a
// small independent reader used by the scanner and writer's read-back check;
// the dhowden tag library joins NUL-separated values and cannot verify them.
func ID3v2TextValues(path, frameID string) ([]string, bool, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, false, err
	}
	defer f.Close()
	h := make([]byte, 10)
	if _, err := f.ReadAt(h, 0); err != nil {
		return nil, false, err
	}
	if string(h[:3]) != "ID3" {
		return nil, false, nil
	}
	version := h[3]
	if version != 3 && version != 4 {
		return nil, false, nil
	}
	tagSize := int64(syncsafe(h[6:10]))
	if tagSize <= 0 || tagSize > 64<<20 {
		return nil, false, nil
	}
	body := make([]byte, tagSize)
	if _, err := f.ReadAt(body, 10); err != nil {
		return nil, false, err
	}
	off := int64(0)
	if h[5]&0x40 != 0 { // extended header
		if len(body) < 4 {
			return nil, false, nil
		}
		var extSize int64
		if version == 4 {
			extSize = int64(syncsafe(body[:4]))
		} else {
			extSize = int64(binary.BigEndian.Uint32(body[:4])) + 4
		}
		if extSize < 0 || extSize > int64(len(body)) {
			return nil, false, nil
		}
		off = extSize
	}
	for off+10 <= int64(len(body)) {
		fh := body[off : off+10]
		id := string(fh[:4])
		if id[0] == 0 {
			break
		}
		var size int64
		if version == 4 {
			size = int64(syncsafe(fh[4:8]))
		} else {
			size = int64(binary.BigEndian.Uint32(fh[4:8]))
		}
		off += 10
		if size <= 0 || off+size > int64(len(body)) {
			break
		}
		if id == frameID {
			vals, err := decodeID3TextFrame(body[off : off+size])
			if err != nil {
				return nil, false, err
			}
			var out []string
			for _, v := range vals {
				v = strings.TrimSpace(v)
				if v != "" {
					out = append(out, v)
				}
			}
			return out, true, nil
		}
		off += size
	}
	return nil, false, nil
}

func decodeID3TextFrame(data []byte) ([]string, error) {
	if len(data) == 0 {
		return nil, errors.New("empty ID3 text frame")
	}
	enc := data[0]
	rest := data[1:]
	// Strip the frame's trailing terminator; embedded NULs separate values.
	for len(rest) > 0 && rest[len(rest)-1] == 0 {
		rest = rest[:len(rest)-1]
	}
	var s string
	switch enc {
	case 0:
		// ISO-8859-1.
		var b strings.Builder
		for _, c := range rest {
			b.WriteRune(rune(c))
		}
		s = b.String()
	case 3:
		s = string(rest)
	case 1:
		s = decodeUTF16Values(rest, true)
	case 2:
		s = decodeUTF16Values(rest, false)
	default:
		return nil, errors.New("unsupported ID3 text encoding")
	}
	var out []string
	for _, part := range strings.Split(s, "\x00") {
		out = append(out, part)
	}
	return out, nil
}

func decodeUTF16Values(b []byte, withBOM bool) string {
	if withBOM && len(b) >= 2 {
		if b[0] == 0xff && b[1] == 0xfe {
			b = b[2:]
			return decodeUTF16(b, binary.LittleEndian)
		}
		if b[0] == 0xfe && b[1] == 0xff {
			b = b[2:]
			return decodeUTF16(b, binary.BigEndian)
		}
	}
	return decodeUTF16(b, binary.BigEndian)
}

func decodeUTF16(b []byte, order binary.ByteOrder) string {
	if len(b)%2 == 1 {
		b = b[:len(b)-1]
	}
	u := make([]uint16, 0, len(b)/2)
	for i := 0; i+1 < len(b); i += 2 {
		u = append(u, order.Uint16(b[i:i+2]))
	}
	return string(utf16.Decode(u))
}
