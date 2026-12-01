package main

import (
	"cmp"
	"log"
	"net/http"
	"os"
	"os/exec"
	"time"

	"cuydown/internal/downloader"
	"cuydown/internal/server"
	"cuydown/web"
)

func main() {
	for _, tool := range []string{"yt-dlp", "ffmpeg"} {
		if _, err := exec.LookPath(tool); err != nil {
			log.Fatalf("%s não encontrado no PATH (veja o README)", tool)
		}
	}
	port := cmp.Or(os.Getenv("PORT"), "8000")
	// shortcut: local use only; public hosting needs auth, rate limits and a job queue
	srv := &http.Server{
		Addr:              "127.0.0.1:" + port,
		Handler:           server.New(web.Static, downloader.Download),
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("cuyDown em http://localhost:%s", port)
	log.Fatal(srv.ListenAndServe())
}
