package mengi

import (
	"bytes"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Every rewording in pulumiWording still finds its text in the pinned
// Terraform provider's docs: one that no longer does would leave the
// Terraform wording, or an example that does not compile, without a test
// failing for most of them.
func TestPulumiWordingStillApplies(t *testing.T) {
	out, err := exec.Command("go", "list", "-m", "-f", "{{.Dir}}",
		"github.com/MengiCloud/terraform-provider-mengi").Output()
	if err != nil {
		t.Fatal(err)
	}
	var docs bytes.Buffer
	root := filepath.Join(strings.TrimSpace(string(out)), "docs")
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".md" {
			return err
		}
		content, err := os.ReadFile(path)
		docs.Write(content)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range pulumiWording {
		if !bytes.Contains(docs.Bytes(), []byte(r.from)) {
			t.Errorf("the docs no longer contain %q", r.from)
		}
	}
}
