package downloader

import (
	"bytes"
	"context"
	"net/url"
	"os"
	"os/exec"
	"strings"
	"time"
)

var domains = []string{"youtube.com", "youtu.be", "tiktok.com", "instagram.com", "x.com", "twitter.com"}

type Error string

func (e Error) Error() string { return string(e) }

func Allowed(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return false
	}
	host := strings.ToLower(u.Hostname())
	for _, d := range domains {
		if host == d || strings.HasSuffix(host, "."+d) {
			return true
		}
	}
	return false
}

func Download(ctx context.Context, link, dir string) (string, error) {
	cmd := exec.CommandContext(ctx, "yt-dlp",
		"--ignore-config",
		"--paths", dir,
		"--output", "%(title).80B [%(id)s].%(ext)s",
		"--format", "bv*+ba/b",
		"--format-sort", "vcodec:h264,lang,quality,res,fps,hdr:12,acodec:aac",
		"--merge-output-format", "mp4",
		"--js-runtimes", "node", 
		"--use-extractors", `youtube.*,(vm\.)?tiktok.*,instagram.*,twitter.*`,
		"--no-playlist",
		"--playlist-items", "1", 
		"--max-filesize", "2G",
		"--match-filters", "!is_live",
		"--socket-timeout", "30",
		"--quiet", "--no-progress",
		"--print", "after_move:filepath",
		"--", link,
	)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	cmd.WaitDelay = 5 * time.Second 
	if err := cmd.Run(); err != nil {
		if msg := lastError(stderr.String()); msg != "" {
			return "", Error(msg)
		}
		return "", err
	}
	path, _, _ := strings.Cut(stdout.String(), "\n")
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
		return "", Error("Nenhum vídeo baixável (ao vivo, maior que 2 GB ou post sem vídeo).")
	}
	return path, nil
}

func lastError(output string) string {
	var msg string
	for _, line := range strings.Split(output, "\n") {
		if rest, ok := strings.CutPrefix(line, "ERROR: "); ok {
			msg = rest
		}
	}
	return msg
}
