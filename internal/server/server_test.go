package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"cuydown/internal/downloader"
)

func TestDownload(t *testing.T) {
	var tempDir string
	handler := New(fstest.MapFS{}, func(_ context.Context, link, dir string) (string, error) {
		tempDir = dir
		if strings.Contains(link, "fail") {
			return "", downloader.Error("falhou")
		}
		path := filepath.Join(dir, "meu vídeo.mp4")
		return path, os.WriteFile(path, []byte("data"), 0o600)
	})

	cases := []struct {
		contentType, body string
		status            int
		want              string
	}{
		{"text/plain", `{"url":"https://x.com/a"}`, 415, "JSON"},
		{"application/json", `nope`, 400, "inválido"},
		{"application/json", `{"url":"http://127.0.0.1/"}`, 400, "YouTube"},
		{"application/json", `{"url":"` + strings.Repeat("a", 5000) + `"}`, 400, "inválido"},
		{"application/json", `{"url":"https://x.com/fail"}`, 502, "falhou"},
		{"application/json", `{"url":"https://x.com/ok"}`, 200, "data"},
	}
	for _, c := range cases {
		req := httptest.NewRequest(http.MethodPost, "/api/download", strings.NewReader(c.body))
		req.Header.Set("Content-Type", c.contentType)
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, req)
		if res.Code != c.status || !strings.Contains(res.Body.String(), c.want) {
			t.Errorf("%.60s: got %d %q", c.body, res.Code, res.Body)
		}
		if c.status == 200 {
			want := "attachment; filename*=UTF-8''meu%20v%C3%ADdeo.mp4"
			if got := res.Header().Get("Content-Disposition"); got != want {
				t.Errorf("disposition %q", got)
			}
		}
	}
	if _, err := os.Stat(tempDir); !os.IsNotExist(err) {
		t.Errorf("temp dir not removed: %v", err)
	}
}
