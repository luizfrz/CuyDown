// Package server exposes the web page and the download API.
package server

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"cuydown/internal/downloader"
)

// DownloadFunc saves the video at link into dir and returns the file path.
type DownloadFunc func(ctx context.Context, link, dir string) (string, error)

// New returns the application handler.
func New(static fs.FS, download DownloadFunc) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(static))
	mux.HandleFunc("POST /api/download", handleDownload(download))
	return mux
}

func handleDownload(download DownloadFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// JSON content type forces a CORS preflight, so other websites can't call this
		if t, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type")); t != "application/json" {
			fail(w, http.StatusUnsupportedMediaType, "Envie JSON.")
			return
		}
		var body struct {
			URL string `json:"url"`
		}
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&body); err != nil {
			fail(w, http.StatusBadRequest, "Pedido inválido.")
			return
		}
		if !downloader.Allowed(body.URL) {
			fail(w, http.StatusBadRequest, "Use um link do YouTube, TikTok, Instagram ou X.")
			return
		}

		dir, err := os.MkdirTemp("", "cuydown-*")
		if err != nil {
			internalError(w, err)
			return
		}
		defer os.RemoveAll(dir)

		path, err := download(r.Context(), body.URL, dir)
		if err != nil {
			var userErr downloader.Error
			if errors.As(err, &userErr) {
				fail(w, http.StatusBadGateway, userErr.Error())
				return
			}
			internalError(w, err)
			return
		}
		file, err := os.Open(path)
		if err != nil {
			internalError(w, err)
			return
		}
		defer file.Close()

		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(filepath.Base(path)))
		w.Header().Set("X-Content-Type-Options", "nosniff")
		http.ServeContent(w, r, "", time.Time{}, file)
	}
}

func internalError(w http.ResponseWriter, err error) {
	log.Printf("download: %v", err)
	fail(w, http.StatusInternalServerError, "Erro inesperado ao baixar.")
}

func fail(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}
