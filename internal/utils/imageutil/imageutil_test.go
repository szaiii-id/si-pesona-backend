package imageutil

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"testing"

	"github.com/stretchr/testify/require"
)

func jpegDenganOrientasi(t *testing.T, orientation uint16) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 2, 1))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	img.Set(1, 0, color.RGBA{B: 255, A: 255})
	var buf bytes.Buffer
	require.NoError(t, jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90}))
	raw := buf.Bytes()

	var tiff bytes.Buffer
	tiff.WriteString("II")
	_ = binary.Write(&tiff, binary.LittleEndian, uint16(42))
	_ = binary.Write(&tiff, binary.LittleEndian, uint32(8))
	_ = binary.Write(&tiff, binary.LittleEndian, uint16(1))
	_ = binary.Write(&tiff, binary.LittleEndian, uint16(0x0112))
	_ = binary.Write(&tiff, binary.LittleEndian, uint16(3))
	_ = binary.Write(&tiff, binary.LittleEndian, uint32(1))
	_ = binary.Write(&tiff, binary.LittleEndian, orientation)
	_ = binary.Write(&tiff, binary.LittleEndian, uint16(0))
	_ = binary.Write(&tiff, binary.LittleEndian, uint32(0))

	payload := append([]byte("Exif\x00\x00"), tiff.Bytes()...)
	app1 := []byte{0xFF, 0xE1, 0, 0}
	binary.BigEndian.PutUint16(app1[2:4], uint16(len(payload)+2))
	out := make([]byte, 0, len(raw)+len(app1)+len(payload))
	out = append(out, raw[:2]...)
	out = append(out, app1...)
	out = append(out, payload...)
	out = append(out, raw[2:]...)
	return out
}

func TestNormalizeOrientationEXIF6(t *testing.T) {
	orig := jpegDenganOrientasi(t, 6)
	normalized, mime, err := NormalizeOrientation(orig)
	require.NoError(t, err)
	require.Equal(t, "image/jpeg", mime)
	cfg, err := jpeg.DecodeConfig(bytes.NewReader(normalized))
	require.NoError(t, err)
	require.Equal(t, 1, cfg.Width)
	require.Equal(t, 2, cfg.Height)
}

func TestNormalizeOrientationTanpaRotasiTidakMengubahBytes(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 2, 2))
	var buf bytes.Buffer
	require.NoError(t, jpeg.Encode(&buf, img, nil))
	normalized, mime, err := NormalizeOrientation(buf.Bytes())
	require.NoError(t, err)
	require.Equal(t, "image/jpeg", mime)
	require.Equal(t, buf.Bytes(), normalized)
}

func TestIsPDFValid(t *testing.T) {
	require.True(t, IsPDFValid([]byte("%PDF-1.7\n...")))
	require.False(t, IsPDFValid([]byte("bukan pdf")))
	require.False(t, IsPDFValid([]byte("%PDF-1.7 /Encrypt 1 0 R")))
}
