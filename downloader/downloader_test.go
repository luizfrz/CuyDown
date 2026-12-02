package downloader

import "testing"

func TestAllowed(t *testing.T) {
	for _, link := range []string{
		"https://www.youtube.com/watch?v=jNQXAC9IVRw", "https://youtu.be/jNQXAC9IVRw",
		"https://vm.tiktok.com/abc/", "https://www.instagram.com/reel/abc/",
		"https://x.com/a/status/1", "https://MOBILE.Twitter.com/a/status/1",
	} {
		if !Allowed(link) {
			t.Errorf("should allow %q", link)
		}
	}
	for _, link := range []string{
		"", "youtube.com/x", "file:///etc/passwd", "ftp://youtube.com/x", "--exec=id",
		"http://127.0.0.1/", "https://evilyoutube.com/", "https://youtube.com.evil.com/",
		"https://youtube.com@evil.com/", "https://netflix.com/", "http://[broken",
	} {
		if Allowed(link) {
			t.Errorf("should reject %q", link)
		}
	}
}

func TestLastError(t *testing.T) {
	got := lastError("WARNING: x\nERROR: first\nERROR: last\n")
	if got != "last" {
		t.Errorf("got %q", got)
	}
}
