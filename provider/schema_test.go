package mengi

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
)

// schema is the generated Pulumi schema the SDKs and the plugin are built from.
func schema(t *testing.T) map[string]any {
	t.Helper()
	raw, err := os.ReadFile("cmd/pulumi-resource-mengi/schema.json")
	if err != nil {
		t.Fatal(err)
	}
	var s map[string]any
	if err := json.Unmarshal(raw, &s); err != nil {
		t.Fatal(err)
	}
	return s
}

// lookup follows keys through nested JSON objects.
func lookup(v any, keys ...string) any {
	for _, k := range keys {
		m, ok := v.(map[string]any)
		if !ok {
			return nil
		}
		v = m[k]
	}
	return v
}

// Pulumi encrypts a secret's value in the state only when the schema marks
// it secret.
func TestSecretsAreSecret(t *testing.T) {
	s := schema(t)
	for _, path := range [][]string{
		{"config", "variables", "apiKey"},
		{"provider", "inputProperties", "apiKey"},
		{"resources", "mengi:index/secret:Secret", "inputProperties", "value"},
		{"resources", "mengi:index/secret:Secret", "inputProperties", "valueWo"},
		{"resources", "mengi:index/secret:Secret", "properties", "value"},
	} {
		if lookup(s, append(path, "secret")...) != true {
			t.Errorf("%s is not marked secret", strings.Join(path, "."))
		}
	}
}

var (
	terraformWording = regexp.MustCompile(`(?i)terraform|opentofu|hashicorp|next plan|tainted`)
	codeBlock        = regexp.MustCompile("(?s)```.*?```")
	languageSpan     = regexp.MustCompile(`<span pulumi-lang-[^>]*>(.*?)</span>`)
)

// The SDKs' docs describe what Pulumi does: pulumiWording rewrites the
// Terraform provider's docs where they describe what Terraform does. Code
// examples are left out: the bridge adds one in Terraform's language.
func TestSchemaSpeaksPulumi(t *testing.T) {
	var walk func(path string, v any)
	walk = func(path string, v any) {
		switch v := v.(type) {
		case map[string]any:
			for k, child := range v {
				// The bridge's own function for Terraform modules.
				if k == "pulumi:providers:mengi/terraformConfig" {
					continue
				}
				walk(path+"/"+k, child)
			}
		case []any:
			for _, child := range v {
				walk(path+"[]", child)
			}
		case string:
			if !strings.HasSuffix(path, "/description") {
				return
			}
			prose := languageSpan.ReplaceAllString(codeBlock.ReplaceAllString(v, ""), "$1")
			if m := terraformWording.FindAllString(prose, -1); m != nil {
				t.Errorf("%s says %q; add the phrase to pulumiWording", path, m)
			}
		}
	}
	walk("", schema(t))
}
