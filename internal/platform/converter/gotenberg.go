package converter

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	maxConvertResponseBytes = int64(50 << 20)
	maxMergeResponseBytes   = int64(100 << 20)
	mergeTimeout            = 60 * time.Second
)

// Converter mengubah dokumen DOCX menjadi PDF.
type Converter interface {
	ConvertDOCXToPDF(ctx context.Context, filename string, docx []byte) ([]byte, error)
}

// PDFMerger menggabungkan beberapa berkas PDF menjadi satu PDF.
type PDFMerger interface {
	MergePDFs(ctx context.Context, pdfPaths []string, out io.Writer) error
}

// BundleConverter dipakai layanan bundel PDF SPJ.
type BundleConverter interface {
	Converter
	PDFMerger
}

type Gotenberg struct {
	baseURL  string
	endpoint string
	client   *http.Client
}

func NewGotenberg(baseURL string, timeout time.Duration) *Gotenberg {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	base := strings.TrimRight(baseURL, "/")
	return &Gotenberg{
		baseURL:  base,
		endpoint: base + "/forms/libreoffice/convert",
		client:   &http.Client{Timeout: timeout},
	}
}

func (g *Gotenberg) ConvertDOCXToPDF(ctx context.Context, filename string, docx []byte) ([]byte, error) {
	if strings.TrimSpace(g.endpoint) == "" {
		return nil, fmt.Errorf("GOTENBERG_URL belum dikonfigurasi")
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("files", filename)
	if err != nil {
		return nil, fmt.Errorf("gagal membuat multipart: %w", err)
	}
	if _, err := part.Write(docx); err != nil {
		return nil, fmt.Errorf("gagal menulis dokumen: %w", err)
	}
	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("gagal menutup multipart: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.endpoint, &body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("gagal menghubungi layanan konversi: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		payload, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, fmt.Errorf("layanan konversi mengembalikan HTTP %d: %s", resp.StatusCode, summarizeError(payload))
	}
	pdf, err := io.ReadAll(io.LimitReader(resp.Body, maxConvertResponseBytes))
	if err != nil {
		return nil, fmt.Errorf("gagal membaca PDF: %w", err)
	}
	if len(pdf) == 0 {
		return nil, fmt.Errorf("layanan konversi mengembalikan file kosong")
	}
	return pdf, nil
}

func summarizeError(payload []byte) string {
	var parsed map[string]any
	if json.Unmarshal(payload, &parsed) == nil {
		if msg, ok := parsed["message"].(string); ok {
			return msg
		}
	}
	u, err := url.Parse(string(payload))
	if err == nil && u.String() != "" {
		return u.String()
	}
	return strings.TrimSpace(string(payload))
}

// MergePDFs menggabungkan PDF berurutan via Gotenberg 8 PDF Engines
// (/forms/pdfengines/merge) dan menulis hasilnya streaming ke out.
func (g *Gotenberg) MergePDFs(ctx context.Context, pdfPaths []string, out io.Writer) error {
	if strings.TrimSpace(g.baseURL) == "" {
		return fmt.Errorf("GOTENBERG_URL belum dikonfigurasi")
	}
	if len(pdfPaths) == 0 {
		return fmt.Errorf("tidak ada PDF untuk digabung")
	}
	ctx, cancel := context.WithTimeout(ctx, mergeTimeout)
	defer cancel()

	tmp, err := os.CreateTemp("", "gotenberg-merge-*.multipart")
	if err != nil {
		return fmt.Errorf("gagal membuat temp multipart: %w", err)
	}
	tmpName := tmp.Name()
	defer func() {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
	}()

	writer := multipart.NewWriter(tmp)
	for i, path := range pdfPaths {
		f, err := os.Open(path)
		if err != nil {
			return fmt.Errorf("gagal membuka PDF %s: %w", filepath.Base(path), err)
		}
		name := filepath.Base(path)
		if !strings.HasSuffix(strings.ToLower(name), ".pdf") {
			name = fmt.Sprintf("dokumen-%d.pdf", i+1)
		}
		part, err := writer.CreateFormFile("files", name)
		if err != nil {
			_ = f.Close()
			return fmt.Errorf("gagal membuat multipart: %w", err)
		}
		if _, err := io.Copy(part, f); err != nil {
			_ = f.Close()
			return fmt.Errorf("gagal menulis PDF ke multipart: %w", err)
		}
		_ = f.Close()
	}
	if err := writer.Close(); err != nil {
		return fmt.Errorf("gagal menutup multipart: %w", err)
	}
	stat, err := tmp.Stat()
	if err != nil {
		return err
	}
	if _, err := tmp.Seek(0, io.SeekStart); err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, g.baseURL+"/forms/pdfengines/merge", tmp)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.ContentLength = stat.Size()

	resp, err := g.client.Do(req)
	if err != nil {
		return fmt.Errorf("gagal menghubungi layanan merge PDF: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		payload, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return fmt.Errorf("layanan merge PDF mengembalikan HTTP %d: %s", resp.StatusCode, summarizeError(payload))
	}
	written, err := io.Copy(out, io.LimitReader(resp.Body, maxMergeResponseBytes+1))
	if err != nil {
		return fmt.Errorf("gagal menerima PDF hasil merge: %w", err)
	}
	if written == 0 {
		return fmt.Errorf("layanan merge PDF mengembalikan file kosong")
	}
	if written > maxMergeResponseBytes {
		return fmt.Errorf("hasil merge PDF melebihi batas %d MB", maxMergeResponseBytes>>20)
	}
	return nil
}
