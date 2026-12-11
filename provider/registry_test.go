package mengi

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The Pulumi Registry lists the package from the schema of a release. These
// tests fail on what makes it refuse the package, render it wrongly, or flag
// it in its checks.

const (
	registryRepo = "MengiCloud/pulumi-mengi"
	// logoUrl points at a file of this repository's main branch.
	rawMainPrefix = "https://raw.githubusercontent.com/" + registryRepo + "/main/"
)

// The registry's categories, which it reads from a category/ keyword.
var registryCategories = []string{"cloud", "database", "infrastructure", "monitoring", "network", "utility", "vcs"}

func TestSchemaHasRegistryMetadata(t *testing.T) {
	s := schema(t)
	str := func(keys ...string) string { v, _ := lookup(s, keys...).(string); return v }

	// The registry names the package after the repository, pulumi-<name>,
	// and refuses a schema whose name differs.
	if got := str("name"); got != strings.TrimPrefix(filepath.Base(registryRepo), "pulumi-") {
		t.Errorf("name is %q", got)
	}
	for _, key := range []string{"displayName", "description", "publisher", "homepage", "license", "logoUrl"} {
		if str(key) == "" {
			t.Errorf("%s is empty", key)
		}
	}
	if got := str("repository"); got != "https://github.com/"+registryRepo {
		t.Errorf("repository is %q", got)
	}
	if got := str("pluginDownloadURL"); got != "github://api.github.com/"+registryRepo {
		t.Errorf("pluginDownloadURL is %q: Pulumi downloads the plugin from there", got)
	}
	// The plugin serves the same metadata the schema declares, so the two
	// cannot drift apart.
	info := Provider()
	for _, pair := range []struct{ key, want string }{
		{"publisher", info.Publisher},
		{"logoUrl", info.LogoURL},
		{"pluginDownloadURL", info.PluginDownloadURL},
	} {
		if got := str(pair.key); got != pair.want {
			t.Errorf("schema %s %q is not the provider's %q", pair.key, got, pair.want)
		}
	}
	// The registry fails a release whose schema names another version than
	// its tag; the committed schema has none, the plugin serves its own.
	if v, ok := s["version"]; ok {
		t.Errorf("schema.json has version %v", v)
	}

	var categories []string
	for _, k := range lookup(s, "keywords").([]any) {
		if c, ok := strings.CutPrefix(k.(string), "category/"); ok {
			categories = append(categories, c)
		}
	}
	if len(categories) != 1 || !slices.Contains(registryCategories, categories[0]) {
		t.Errorf("category keywords are %q, want one of %q", categories, registryCategories)
	}

	// The fact sheet of the registry's checks installs the packages these
	// name.
	for _, path := range [][]string{
		{"language", "nodejs", "packageName"},
		{"language", "python", "packageName"},
		{"language", "go", "importBasePath"},
		{"language", "csharp", "rootNamespace"},
	} {
		if str(path...) == "" {
			t.Errorf("%s is empty", strings.Join(path, "."))
		}
	}
}

func TestLogoIsAnSVGInThisRepository(t *testing.T) {
	url, _ := schema(t)["logoUrl"].(string)
	file, ok := strings.CutPrefix(url, rawMainPrefix)
	if !ok {
		t.Fatalf("logoUrl %q is not a file of %s", url, rawMainPrefix)
	}
	logo, err := os.ReadFile(filepath.Join("..", filepath.FromSlash(file)))
	if err != nil {
		t.Fatalf("logoUrl names %s: %v", file, err)
	}
	if !bytes.HasPrefix(bytes.TrimSpace(logo), []byte("<svg")) {
		t.Errorf("%s is not an SVG", file)
	}
	// NuGet takes only a PNG or JPEG icon: make sdks puts this one in.
	icon, err := os.ReadFile("../sdk/dotnet/logo.png")
	if err != nil || !bytes.HasPrefix(icon, []byte("\x89PNG\r\n\x1a\n")) {
		t.Errorf("sdk/dotnet/logo.png is not a PNG (%v)", err)
	}
}
