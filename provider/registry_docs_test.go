package mengi

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// The registry publishes docs/_index.md, the package's front page, and
// docs/installation-configuration.md from the release's tag. These tests
// fail on what makes it refuse a page or render it wrongly.

var (
	frontMatter = regexp.MustCompile(`(?s)\A---\n(.*?)\n---\n`)
	// The registry lints docs pages for relative images and links, which do
	// not resolve once the page is published, and for links to .md files.
	relativeLink = regexp.MustCompile(`<img[^>]+src=["'][^hH]|!\[[^\]]*\]\([./]|<a[^>]+href="[./]`)
	linkTarget   = regexp.MustCompile(`\]\(([^)]*)\)`)
	// Hugo shortcodes: chooser takes angle brackets, choosable percent signs.
	shortcode = regexp.MustCompile(`\{\{([<%]) (/?)(chooser|choosable)\b[^}]*?([>%])\}\}`)
)

// fenceRun counts the run of c at the start of s.
func fenceRun(s string, c byte) int {
	n := 0
	for n < len(s) && s[n] == c {
		n++
	}
	return n
}

// stripCodeFences removes complete Markdown fenced code blocks, backtick or
// tilde, per CommonMark: an opening fence is a run of at least three fence
// characters indented at most three spaces, and the closing fence is a run
// of the same character at least as long, followed by only whitespace. A
// longer fence can hold a shorter one, so a regex cannot do this.
func stripCodeFences(body string) string {
	var out []string
	var open byte
	openLen := 0
	for _, line := range strings.Split(body, "\n") {
		indent := len(line) - len(strings.TrimLeft(line, " "))
		rest := strings.TrimLeft(line, " ")
		if open == 0 {
			if indent < 4 && rest != "" && (rest[0] == '`' || rest[0] == '~') && fenceRun(rest, rest[0]) >= 3 {
				// A backtick fence's info string cannot hold a backtick.
				if rest[0] != '`' || !strings.Contains(rest[fenceRun(rest, '`'):], "`") {
					open, openLen = rest[0], fenceRun(rest, rest[0])
					continue
				}
			}
			out = append(out, line)
			continue
		}
		if n := fenceRun(rest, open); indent < 4 && rest != "" && rest[0] == open && n >= openLen && strings.TrimSpace(rest[n:]) == "" {
			open, openLen = 0, 0
			continue
		}
	}
	return strings.Join(out, "\n")
}

// page reads a docs page and returns its front matter and its body.
func page(t *testing.T, name string) (map[string]string, string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "docs", name))
	if err != nil {
		t.Fatal(err)
	}
	m := frontMatter.FindSubmatch(raw)
	if m == nil {
		t.Fatalf("docs/%s does not start with YAML front matter", name)
	}
	fields := map[string]string{}
	for _, line := range strings.Split(string(m[1]), "\n") {
		if k, v, ok := strings.Cut(line, ":"); ok {
			fields[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return fields, string(raw[len(m[0]):])
}

func TestDocsPagesMeetRegistryRules(t *testing.T) {
	for _, name := range []string{"_index.md", "installation-configuration.md"} {
		t.Run(name, func(t *testing.T) {
			fields, body := page(t, name)
			for _, key := range []string{"title", "meta_desc"} {
				if fields[key] == "" {
					t.Errorf("front matter has no %s", key)
				}
			}
			if fields["layout"] != "package" {
				t.Errorf("layout is %q, want package", fields["layout"])
			}

			prose := stripCodeFences(body)
			for _, line := range strings.Split(prose, "\n") {
				// The page's heading comes from the title.
				if strings.HasPrefix(line, "# ") {
					t.Errorf("level-1 heading %q", line)
				}
				if relativeLink.MatchString(line) {
					t.Errorf("relative link or image: %q", line)
				}
				for _, m := range linkTarget.FindAllStringSubmatch(line, -1) {
					target, _, _ := strings.Cut(m[1], "#")
					if !strings.HasPrefix(target, "http") && strings.HasSuffix(target, ".md") {
						t.Errorf("link to a .md file: %q", line)
					}
				}
			}

			open := map[string]int{}
			for _, m := range shortcode.FindAllStringSubmatch(prose, -1) {
				delim, closing, kind, end := m[1], m[2], m[3], m[4]
				want := map[string]string{"chooser": "<", "choosable": "%"}[kind]
				if delim != want || end != map[string]string{"<": ">", "%": "%"}[want] {
					t.Errorf("%s with the wrong delimiters: %q", kind, m[0])
				}
				if closing == "" {
					open[kind]++
				} else {
					open[kind]--
				}
			}
			for kind, n := range open {
				if n != 0 {
					t.Errorf("%d unclosed %s", n, kind)
				}
			}
		})
	}
}

func TestOverviewPageCoversThePackage(t *testing.T) {
	s := schema(t)
	fields, body := page(t, "_index.md")
	if fields["title"] != s["displayName"] {
		t.Errorf("title %q is not the schema's displayName %q", fields["title"], s["displayName"])
	}
	for _, section := range []string{"## Installation", "## Example Usage", "## Configuration"} {
		if !strings.Contains(body, "\n"+section+"\n") {
			t.Errorf("no %s section", section)
		}
	}
	_, configuration, _ := strings.Cut(body, "\n## Configuration\n")
	for name := range lookup(s, "config", "variables").(map[string]any) {
		if !strings.Contains(configuration, "- `"+name+"` (") {
			t.Errorf("Configuration does not describe %s", name)
		}
	}
	// One example per resource.
	for token := range lookup(s, "resources").(map[string]any) {
		resource := token[strings.LastIndex(token, ":")+1:]
		if !strings.Contains(body, "new mengi."+resource+"(") {
			t.Errorf("no example creates a %s", resource)
		}
	}
}
