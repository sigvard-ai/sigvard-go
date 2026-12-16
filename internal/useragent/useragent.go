// Package useragent builds the User-Agent every request of the SDK sends: the SDK, the Go runtime and the operating
// system, nothing that names a machine or a person.
package useragent

import (
	"runtime"
	"strings"
)

// Build answers `sigvard-go/<version> go/<go version> <os>/<arch>`, e.g. `sigvard-go/0.1.0 go/1.23.4 windows/amd64`,
// for the program's own Go runtime.
func Build(version string) string {
	return build(version, runtime.Version(), runtime.GOOS, runtime.GOARCH)
}

// build answers the User-Agent of the given SDK version, Go version (as runtime.Version reports it), GOOS and GOARCH.
func build(version, goVersion, goos, goarch string) string {
	return "sigvard-go/" + version + " go/" + token(strings.TrimPrefix(goVersion, "go")) + " " + operatingSystem(goos) +
		"/" + token(goarch)
}

// operatingSystem answers linux, windows, darwin, freebsd or other.
func operatingSystem(goos string) string {
	switch goos {
	case "linux", "windows", "darwin", "freebsd":
		return goos
	default:
		return "other"
	}
}

// token answers a value as one lowercase product token: spaces and slashes become dashes, an empty value unknown.
func token(value string) string {
	fields := strings.FieldsFunc(strings.ToLower(value), func(r rune) bool { return r == ' ' || r == '/' || r == '\t' })
	if len(fields) == 0 {
		return "unknown"
	}
	return strings.Join(fields, "-")
}
