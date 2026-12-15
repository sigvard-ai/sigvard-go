package sigvard

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The module's comments are read by its users (pkg.go.dev, the generated reference): they never cite the platform's
// internal planning, its roadmap items, its design sections or its product owner's decisions.

// docCommentInternal matches an internal reference in a comment.
var docCommentInternal = regexp.MustCompile(`F\d+\.\d+|(?i:roadmap)|(?i:design [0-9GSQ])|(?i:\(design)`)

// docCommentOwner matches "owner"; only the organization's owner (owner-only, the organization's owner) may be named.
var docCommentOwner = regexp.MustCompile(`\bowner\b`)

func TestCommentsCiteNoInternalPlanning(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ParseComments)
		if err != nil {
			return err
		}
		for _, group := range file.Comments {
			for _, comment := range group.List {
				text := comment.Text
				if found := docCommentInternal.FindString(text); found != "" {
					t.Errorf("%s: a comment cites internal planning (%q): %s", path, found, text)
				}
				allowed := strings.NewReplacer("owner-only", "", "organization's owner", "").Replace(text)
				if docCommentOwner.MatchString(allowed) {
					t.Errorf("%s: a comment names an owner other than the organization's: %s", path, text)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
