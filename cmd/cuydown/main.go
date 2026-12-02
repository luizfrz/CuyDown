package main

import (
	"cmp"
	"log"
	"net/http"
	"os"
	"os/exec"
	"time"

	"cuydown"
	"cuydown/downloader"
	"cuydown/server"
)

func main() {
	for _, tool := range []string{"yt-dlp", "ffmpeg"} {
		if _, err := exec.LookPath(tool); err != nil {
			log.Fatalf("%s não encontrado no PATH (veja o README)", tool)
		}
	}
	port := cmp.Or(os.Getenv("PORT"), "8000")
	srv := &http.Server{
		Addr:              "127.0.0.1:" + port,
		Handler:           server.New(cuydown.Static, downloader.Download),
		ReadHeaderTimeout: 10 * time.Second,
	}
	log.Printf("cuyDown em http://localhost:%s", port)
	log.Fatal(srv.ListenAndServe())
}
