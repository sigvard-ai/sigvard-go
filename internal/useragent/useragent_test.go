package useragent

import (
	"regexp"
	"testing"
)

func TestBuildNamesTheSDKTheRuntimeAndTheOperatingSystemInOneFormat(t *testing.T) {
	got := Build("0.1.0")
	pattern := regexp.MustCompile(`^sigvard-go/0\.1\.0 go/[^ /A-Z]+ (linux|windows|darwin|freebsd|other)/[^ /A-Z]+$`)
	t.Logf("User-Agent on this machine: %s", got)
	if !pattern.MatchString(got) {
		t.Fatalf("User-Agent %q", got)
	}
}

func TestBuildTakesEachPartFromWhatTheRuntimeReports(t *testing.T) {
	cases := []struct{ goVersion, goos, goarch, want string }{
		{"go1.23.4", "windows", "amd64", "sigvard-go/0.1.0 go/1.23.4 windows/amd64"},
		{"go1.24.0", "linux", "arm64", "sigvard-go/0.1.0 go/1.24.0 linux/arm64"},
		{"go1.24.0", "darwin", "arm64", "sigvard-go/0.1.0 go/1.24.0 darwin/arm64"},
		{"go1.24.0", "freebsd", "386", "sigvard-go/0.1.0 go/1.24.0 freebsd/386"},
		{"go1.24.0", "openbsd", "amd64", "sigvard-go/0.1.0 go/1.24.0 other/amd64"},
		{"devel go1.25-abc Tue", "linux", "", "sigvard-go/0.1.0 go/devel-go1.25-abc-tue linux/unknown"},
	}
	for _, c := range cases {
		if got := build("0.1.0", c.goVersion, c.goos, c.goarch); got != c.want {
			t.Errorf("build(%q, %q, %q) = %q, want %q", c.goVersion, c.goos, c.goarch, got, c.want)
		}
	}
}
