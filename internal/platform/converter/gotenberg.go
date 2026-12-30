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
	"strings"
	"time"
)

// Converter mengubah dokumen DOCX menjadi PDF.
type Converter interface {
	ConvertDOCXToPDF(ctx context.Context, filename string, docx []byte) ([]byte, error)
}

type Gotenberg struct {
	endpoint string
	client   *http.Client
}

func NewGotenberg(baseURL string, timeout time.Duration) *Gotenberg {
	if timeout <= 0 {
		timeout = 30 * time.Second
	}
	return &Gotenberg{
		endpoint: strings.TrimRight(baseURL, "/") + "/forms/libreoffice/convert",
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
	pdf, err := io.ReadAll(io.LimitReader(resp.Body, 50<<20))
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
