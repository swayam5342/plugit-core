package core

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// The site's reference pages follow the code: the API index names every
// export, the errors page every sentinel, and the limits page the exported
// limits' values. Names count only in code spans or fences.

func sitePage(t *testing.T, rel string) string {
	t.Helper()
	return filepath.Join(moduleRootDir(t), "site", "src", "content", "docs", filepath.FromSlash(rel))
}

func TestSiteAPIIndexMentionsExports(t *testing.T) {
	doc := docCode(t, sitePage(t, "reference/api.mdx"))
	names := exports(t, ".")
	for _, n := range exports(t, "model") {
		names = append(names, "model."+n)
	}
	for _, name := range names {
		if !regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + `\b`).MatchString(doc) {
			t.Errorf("reference/api.mdx doesn't name %s in code", name)
		}
	}
}

func TestSiteErrorsPageMentionsSentinels(t *testing.T) {
	doc := docCode(t, sitePage(t, "reference/errors.mdx"))
	for _, name := range exports(t, ".") {
		if strings.HasPrefix(name, "Err") && !regexp.MustCompile(`\b`+name+`\b`).MatchString(doc) {
			t.Errorf("reference/errors.mdx doesn't name %s in code", name)
		}
	}
}

func TestSiteLimitsPageMatchesCode(t *testing.T) {
	b, err := os.ReadFile(sitePage(t, "reference/limits.mdx")) // #nosec G304 -- the module's own doc
	if err != nil {
		t.Fatal(err)
	}
	page := string(b)
	mib := func(n int64) string { return fmt.Sprintf("%d MiB", n>>20) }
	for name, want := range map[string]string{
		"MaxNameLen":           strconv.Itoa(MaxNameLen),
		"MaxDescription":       strconv.Itoa(MaxDescription),
		"MaxHARShapesBytes":    mib(MaxHARShapesBytes),
		"MaxSpecBytes default": mib(MaxSpecBytes("", "")),
		"MaxSpecBytes HAR":     mib(MaxSpecBytes("", "har")),
	} {
		if !strings.Contains(page, want) {
			t.Errorf("reference/limits.mdx doesn't state %s = %q", name, want)
		}
	}
}
