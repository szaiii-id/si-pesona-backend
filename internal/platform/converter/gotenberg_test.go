package converter_test

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"si-pesona-backend/internal/platform/converter"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGotenbergConvertDOCXToPDF(t *testing.T) {
	t.Run("mengirim multipart dan menerima PDF", func(t *testing.T) {
		var receivedPath, receivedContentType, receivedFile string
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			receivedPath = r.URL.Path
			receivedContentType = r.Header.Get("Content-Type")
			file, _, err := r.FormFile("files")
			require.NoError(t, err)
			defer file.Close()
			body, err := io.ReadAll(file)
			require.NoError(t, err)
			receivedFile = string(body)
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = w.Write([]byte("%PDF-1.7"))
		}))
		defer server.Close()

		c := converter.NewGotenberg(server.URL, 5*time.Second)
		out, err := c.ConvertDOCXToPDF(context.Background(), "surat.docx", []byte("DOCX"))

		require.NoError(t, err)
		assert.Equal(t, "/forms/libreoffice/convert", receivedPath)
		assert.Contains(t, receivedContentType, "multipart/form-data")
		assert.Equal(t, "DOCX", receivedFile)
		assert.Equal(t, "%PDF-1.7", string(out))
	})

	t.Run("error saat Gotenberg mengembalikan non-2xx", func(t *testing.T) {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			http.Error(w, "boom", http.StatusBadGateway)
		}))
		defer server.Close()

		c := converter.NewGotenberg(server.URL, 5*time.Second)
		_, err := c.ConvertDOCXToPDF(context.Background(), "surat.docx", []byte("DOCX"))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "HTTP 502")
	})
}

func TestGotenbergMergePDFs(t *testing.T) {
	var receivedPath string
	var receivedContents []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		receivedPath = r.URL.Path
		mr, err := r.MultipartReader()
		require.NoError(t, err)
		for {
			part, err := mr.NextPart()
			if err == io.EOF {
				break
			}
			require.NoError(t, err)
			body, err := io.ReadAll(part)
			require.NoError(t, err)
			if part.FormName() == "files" {
				receivedContents = append(receivedContents, string(body))
			}
		}
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write([]byte("%PDF-merged"))
	}))
	defer server.Close()

	dir := t.TempDir()
	p1 := filepath.Join(dir, "a.pdf")
	p2 := filepath.Join(dir, "b.pdf")
	require.NoError(t, os.WriteFile(p1, []byte("%PDF-one"), 0o644))
	require.NoError(t, os.WriteFile(p2, []byte("%PDF-two"), 0o644))

	c := converter.NewGotenberg(server.URL, 5*time.Second)
	var out bytes.Buffer
	err := c.MergePDFs(context.Background(), []string{p1, p2}, &out)
	require.NoError(t, err)
	assert.Equal(t, "/forms/pdfengines/merge", receivedPath)
	assert.Equal(t, []string{"%PDF-one", "%PDF-two"}, receivedContents)
	assert.Equal(t, "%PDF-merged", out.String())
}
