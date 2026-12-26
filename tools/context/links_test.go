package context_test

import (
	"io/fs"
	"os"
	"path"
	"regexp"
	"strings"
	"testing"
)

// The design index points to the working tree, including untracked fixtures.
// Walk only documentation roots so nested worktrees never enter the results.
func documents(t *testing.T, repo fs.FS) []string {
	t.Helper()
	var files []string
	for _, pattern := range []string{"*.md", "docs/*.md", "docs/look/*.md", "assets/content/*.md", "tools/context/*.md"} {
		matches, err := fs.Glob(repo, pattern)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, matches...)
	}
	return files
}

var (
	link        = regexp.MustCompile(`\]\(([^ )]+)\)`)
	heading     = regexp.MustCompile(`(?m)^#+ (.+)$`)
	punctuation = regexp.MustCompile(`[^\pL\pN _-]`)
)

// Collect GitHub-style anchors for the ATX headings used in this repo.
func anchors(text string) map[string]bool {
	result := map[string]bool{}
	for _, match := range heading.FindAllStringSubmatch(text, -1) {
		slug := punctuation.ReplaceAllString(strings.ToLower(match[1]), "")
		result[strings.ReplaceAll(slug, " ", "-")] = true
	}
	return result
}

// A stale link to a rule or scenario now fails the same task as its code.
func TestLocalLinks(t *testing.T) {
	repo := os.DirFS("../..")
	pages := map[string]string{}
	headings := map[string]map[string]bool{}
	for _, file := range documents(t, repo) {
		data, err := fs.ReadFile(repo, file)
		if err != nil {
			t.Fatal(err)
		}
		pages[file] = string(data)
		headings[file] = anchors(string(data))
	}
	for file, page := range pages {
		for _, match := range link.FindAllStringSubmatch(page, -1) {
			checkLink(t, repo, headings, file, match[1])
		}
	}
}

// Skip web URLs and code line fragments. Neither is a Markdown heading.
func checkLink(t *testing.T, repo fs.FS, headings map[string]map[string]bool, file, href string) {
	t.Helper()
	if strings.Contains(href, "://") {
		return
	}
	name, fragment, _ := strings.Cut(href, "#")
	target := file
	if name != "" {
		target = path.Join(path.Dir(file), name)
	}
	if _, err := fs.Stat(repo, target); err != nil {
		t.Errorf("%s: broken link %s", file, href)
	} else if fragment != "" && strings.HasSuffix(target, ".md") && !headings[target][fragment] {
		t.Errorf("%s: missing heading %s", file, href)
	}
}
