package converter_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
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
