package imageutil

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"
)

// DetectMime mendeteksi MIME gambar JPG/PNG dari magic bytes.
func DetectMime(data []byte) string {
	if len(data) >= 3 && data[0] == 0xFF && data[1] == 0xD8 && data[2] == 0xFF {
		return "image/jpeg"
	}
	if len(data) >= 8 && string(data[:8]) == "\x89PNG\r\n\x1a\n" {
		return "image/png"
	}
	return ""
}

// NormalizeOrientation menerapkan EXIF orientation (tag 0x0112) secara
// pure-Go. Jika orientasi normal/tidak ada EXIF, bytes asli dikembalikan
// tanpa re-encode. Mengembalikan bytes hasil dan MIME hasil.
func NormalizeOrientation(data []byte) ([]byte, string, error) {
	mime := DetectMime(data)
	if mime == "" {
		return nil, "", fmt.Errorf("format gambar tidak didukung")
	}
	if mime != "image/jpeg" {
		return data, mime, nil
	}
	orientation := jpegOrientation(data)
	if orientation <= 1 || orientation > 8 {
		return data, mime, nil
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, "", fmt.Errorf("gagal decode gambar: %w", err)
	}
	out := applyOrientation(img, orientation)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, out, &jpeg.Options{Quality: 90}); err != nil {
		return nil, "", fmt.Errorf("gagal encode gambar: %w", err)
	}
	return buf.Bytes(), "image/jpeg", nil
}

// EncodePNG dipakai helper test/utility bila diperlukan.
func EncodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func jpegOrientation(data []byte) int {
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		return 0
	}
	i := 2
	for i+4 <= len(data) {
		if data[i] != 0xFF {
			i++
			continue
		}
		for i < len(data) && data[i] == 0xFF {
			i++
		}
		if i >= len(data) {
			break
		}
		marker := data[i]
		i++
		if marker == 0xD9 || marker == 0xDA {
			break
		}
		if i+2 > len(data) {
			break
		}
		segLen := int(binary.BigEndian.Uint16(data[i : i+2]))
		if segLen < 2 || i+segLen > len(data) {
			break
		}
		payload := data[i+2 : i+segLen]
		if marker == 0xE1 && len(payload) >= 6 && string(payload[:6]) == "Exif\x00\x00" {
			if v := parseTIFFOrientation(payload[6:]); v > 0 {
				return v
			}
		}
		i += segLen
	}
	return 0
}

func parseTIFFOrientation(tiff []byte) int {
	if len(tiff) < 8 {
		return 0
	}
	var order binary.ByteOrder
	switch string(tiff[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return 0
	}
	if order.Uint16(tiff[2:4]) != 42 {
		return 0
	}
	ifdOffset := int(order.Uint32(tiff[4:8]))
	if ifdOffset < 0 || ifdOffset+2 > len(tiff) {
		return 0
	}
	count := int(order.Uint16(tiff[ifdOffset : ifdOffset+2]))
	pos := ifdOffset + 2
	for n := 0; n < count; n++ {
		if pos+12 > len(tiff) {
			return 0
		}
		tag := order.Uint16(tiff[pos : pos+2])
		typ := order.Uint16(tiff[pos+2 : pos+4])
		valCount := order.Uint32(tiff[pos+4 : pos+8])
		if tag == 0x0112 {
			if typ == 3 && valCount >= 1 {
				return int(order.Uint16(tiff[pos+8 : pos+10]))
			}
			if typ == 4 && valCount >= 1 {
				return int(order.Uint32(tiff[pos+8 : pos+12]))
			}
			return 0
		}
		pos += 12
	}
	return 0
}

func applyOrientation(src image.Image, orientation int) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	switch orientation {
	case 5, 6, 7, 8:
		dst := image.NewRGBA(image.Rect(0, 0, h, w))
		for y := 0; y < w; y++ {
			for x := 0; x < h; x++ {
				var sx, sy int
				switch orientation {
				case 5:
					sx, sy = y, x
				case 6:
					sx, sy = y, h-1-x
				case 7:
					sx, sy = w-1-y, h-1-x
				case 8:
					sx, sy = w-1-y, x
				}
				dst.Set(x, y, toRGBA(src.At(b.Min.X+sx, b.Min.Y+sy)))
			}
		}
		return dst
	default:
		dst := image.NewRGBA(image.Rect(0, 0, w, h))
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				sx, sy := x, y
				switch orientation {
				case 2:
					sx = w - 1 - x
				case 3:
					sx, sy = w-1-x, h-1-y
				case 4:
					sy = h - 1 - y
				}
				dst.Set(x, y, toRGBA(src.At(b.Min.X+sx, b.Min.Y+sy)))
			}
		}
		return dst
	}
}

func toRGBA(c color.Color) color.RGBA {
	r, g, b, a := c.RGBA()
	return color.RGBA{R: uint8(r >> 8), G: uint8(g >> 8), B: uint8(b >> 8), A: uint8(a >> 8)}
}

// IsPDFValid memeriksa magic bytes dan penanda enkripsi sederhana.
func IsPDFValid(data []byte) bool {
	if len(data) < 5 || !strings.HasPrefix(string(data), "%PDF-") {
		return false
	}
	if bytes.Contains(data, []byte("/Encrypt")) {
		return false
	}
	return true
}
