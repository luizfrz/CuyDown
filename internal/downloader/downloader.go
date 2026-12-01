// Package downloader runs yt-dlp for the supported platforms.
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

// Error is a failure whose message is safe and useful to show to the user.
type Error string

func (e Error) Error() string { return string(e) }

// Allowed reports whether raw is a web link to a supported platform.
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

// Download saves the video at link into dir and returns the file path.
func Download(ctx context.Context, link, dir string) (string, error) {
	cmd := exec.CommandContext(ctx, "yt-dlp",
		"--ignore-config",
		"--paths", dir,
		"--output", "%(title).80B [%(id)s].%(ext)s",
		"--format", "bv*+ba/b",
		// H.264/AAC first so the file plays anywhere (caps YouTube at 1080p)
		"--format-sort", "vcodec:h264,lang,quality,res,fps,hdr:12,acodec:aac",
		"--merge-output-format", "mp4",
		"--js-runtimes", "node", // YouTube needs one; deno is enabled by default
		// no generic extractor: the server must never fetch arbitrary sites
		"--use-extractors", `youtube.*,(vm\.)?tiktok.*,instagram.*,twitter.*`,
		"--no-playlist",
		"--playlist-items", "1", // shortcut: first video only of carousels/multi-video posts
		"--max-filesize", "2G",
		"--match-filters", "!is_live",
		"--socket-timeout", "30",
		"--quiet", "--no-progress",
		"--print", "after_move:filepath",
		"--", link,
	)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	cmd.WaitDelay = 5 * time.Second // don't hang on an orphaned ffmpeg after cancel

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

// lastError extracts the last "ERROR: ..." line printed by yt-dlp.
func lastError(output string) string {
	var msg string
	for _, line := range strings.Split(output, "\n") {
		if rest, ok := strings.CutPrefix(line, "ERROR: "); ok {
			msg = rest
		}
	}
	return msg
}
