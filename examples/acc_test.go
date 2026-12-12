package examples

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/pulumi/providertest/pulumitest"
	"github.com/pulumi/providertest/pulumitest/opttest"
	"github.com/pulumi/pulumi/sdk/v3/go/auto"
	"github.com/pulumi/pulumi/sdk/v3/go/common/apitype"
)

// Acceptance tests (make testacc) run the programs in ts/ and python/ with
// the provider plugin and the SDK packages that make build leaves in bin/
// and dist/, against the local Mengi Cloud stack that the Terraform
// provider's scripts/acc-stack.sh starts. Its fake worker drives every
// deployment and database named tfacc-*: running after about 2 s, error
// when the name contains -fail, and gone some seconds after a delete.
//
// With MENGI_ACC_INSTALLED_PLUGIN set, the programs leave the plugin to
// Pulumi, as a user's do: it runs the one that pulumi plugin install put in
// its plugin cache at the version the SDK packages ask for, and bin/ is not
// used. The release workflow tests a release's packages and plugin archive
// this way.

// The stack's settings and fixtures, from its .acc/env.
const (
	envAPIURL              = "MENGI_API_URL"
	envAPIKey              = "MENGI_API_KEY"
	envAccOrganizationID   = "MENGI_ACC_ORGANIZATION_ID"
	envAccOrganizationSlug = "MENGI_ACC_ORGANIZATION_SLUG"
	envAccClusterID        = "MENGI_ACC_CLUSTER_ID"
	envAccClusterName      = "MENGI_ACC_CLUSTER_NAME"
	envInstalledPlugin     = "MENGI_ACC_INSTALLED_PLUGIN"
)

// language is an SDK under test: the program written in it and how to point
// that program at the package make build made.
type language struct {
	name string
	dir  string
	link func(t *testing.T, programDir string)
}

var languages = []language{
	{name: "typescript", dir: "ts", link: linkNodePackage},
	{name: "python", dir: "python", link: linkPythonPackage},
}

// repoPath is a path from the repository root; tests run in examples/.
func repoPath(t *testing.T, elem ...string) string {
	t.Helper()
	p, err := filepath.Abs(filepath.Join(append([]string{".."}, elem...)...))
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// built is the one file make build left in dist/ that matches pattern.
func built(t *testing.T, pattern string) string {
	t.Helper()
	matches, err := filepath.Glob(repoPath(t, "dist", pattern))
	if err != nil || len(matches) != 1 {
		t.Fatalf("want one dist/%s, found %v (%v): run make build first", pattern, matches, err)
	}
	return matches[0]
}

func linkNodePackage(t *testing.T, dir string) {
	t.Helper()
	path := filepath.Join(dir, "package.json")
	var pkg map[string]any
	readJSON(t, path, &pkg)
	pkg["dependencies"].(map[string]any)["@mengicloud/pulumi"] = "file:" + built(t, "mengicloud-pulumi-*.tgz")
	raw, err := json.MarshalIndent(pkg, "", "    ")
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, path, string(raw))
}

func linkPythonPackage(t *testing.T, dir string) {
	t.Helper()
	path := filepath.Join(dir, "requirements.txt")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	requirements := strings.Replace(string(raw), "pulumi_mengi\n", built(t, "pulumi_mengi-*.whl")+"\n", 1)
	writeFile(t, path, requirements)
}

func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(raw, v)
	}
	if err != nil {
		t.Fatal(err)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func testAccPreCheck(t *testing.T) {
	t.Helper()
	var missing []string
	for _, name := range []string{envAPIURL, envAPIKey, envAccOrganizationID, envAccOrganizationSlug,
		envAccClusterID, envAccClusterName} {
		if os.Getenv(name) == "" {
			missing = append(missing, name)
		}
	}
	if len(missing) > 0 {
		t.Skipf("acceptance tests need %s: run them with make testacc, which reads the stack's .acc/env",
			strings.Join(missing, ", "))
	}
}

// program is a run of one example program: its stack, and the names and
// values its configuration gives, unique to the run.
type program struct {
	*pulumitest.PulumiTest
	deploymentName string
	databaseName   string
	passwordName   string
	tokenName      string
	password       string
	token          string
}

// newProgram copies the program of lang to a temporary directory, installs
// it against the local packages and plugin, and creates a stack, in a
// temporary local backend, that the test's end destroys. The names of the
// deployment and the database end in suffix.
// newProgram builds a program whose deployment and database names end in
// deploymentSuffix and databaseSuffix: the fake worker fails every resource
// whose name contains "-fail".
func newProgram(t *testing.T, lang language, deploymentSuffix, databaseSuffix string) *program {
	t.Helper()
	testAccPreCheck(t)
	pt := pulumitest.NewPulumiTest(t, lang.dir,
		opttest.SkipInstall(), opttest.SkipStackCreate(), opttest.RequireYarnLinks(false))
	lang.link(t, pt.WorkingDir())
	if os.Getenv(envInstalledPlugin) == "" {
		projectFile := filepath.Join(pt.WorkingDir(), "Pulumi.yaml")
		project, err := os.ReadFile(projectFile)
		if err != nil {
			t.Fatal(err)
		}
		writeFile(t, projectFile, string(project)+fmt.Sprintf(
			"plugins:\n  providers:\n    - name: mengi\n      path: %s\n", repoPath(t, "bin")))
	}
	// Dependencies only: pulumi install would also fetch the plugin from
	// the release page, where no release is yet.
	install := exec.Command("pulumi", "install", "--no-plugins")
	install.Dir = pt.WorkingDir()
	if out, err := install.CombinedOutput(); err != nil {
		t.Fatalf("pulumi install: %v\n%s", err, out)
	}
	pt.NewStack(t, "acc")

	id := randomID(t)
	p := &program{
		PulumiTest:     pt,
		deploymentName: "tfacc-" + id + deploymentSuffix,
		databaseName:   "tfacc-" + id + "-db" + databaseSuffix,
		passwordName:   "TFACC_" + strings.ToUpper(id) + "_PASSWORD",
		tokenName:      "TFACC_" + strings.ToUpper(id) + "_TOKEN",
		password:       "password-" + randomID(t),
		token:          "token-" + randomID(t),
	}
	for key, value := range map[string]string{
		"clusterId":             os.Getenv(envAccClusterID),
		"organizationId":        os.Getenv(envAccOrganizationID),
		"deploymentName":        p.deploymentName,
		"databaseName":          p.databaseName,
		"databaseStorage":       "10",
		"databaseEngineVersion": "17",
		"passwordName":          p.passwordName,
		"tokenName":             p.tokenName,
		"image":                 "nginx:1.27",
		"tokenVersion":          "1",
	} {
		p.SetConfig(t, key, value)
	}
	p.setSecretConfig(t, "password", p.password)
	p.setSecretConfig(t, "token", p.token)
	return p
}

func (p *program) setSecretConfig(t *testing.T, key, value string) {
	t.Helper()
	if err := p.CurrentStack().SetConfig(p.Context(), key, auto.ConfigValue{Value: value, Secret: true}); err != nil {
		t.Fatal(err)
	}
}

// pulumi runs the Pulumi CLI on the program's stack.
func (p *program) pulumi(t *testing.T, args ...string) string {
	t.Helper()
	workspace := p.CurrentStack().Workspace()
	var env []string
	for k, v := range workspace.GetEnvVars() {
		env = append(env, k+"="+v)
	}
	args = append(args, "--stack", p.CurrentStack().Name(), "--non-interactive")
	stdout, stderr, code, err := workspace.PulumiCommand().Run(p.Context(), workspace.WorkDir(),
		strings.NewReader(""), nil, nil, env, args...)
	if err != nil || code != 0 {
		t.Fatalf("pulumi %s: exit %d, %v\n%s\n%s", strings.Join(args, " "), code, err, stdout, stderr)
	}
	return stdout
}

// resources returns the stack's state.
func (p *program) resources(t *testing.T) []apitype.ResourceV3 {
	t.Helper()
	var deployment apitype.DeploymentV3
	if err := json.Unmarshal(p.ExportStack(t).Deployment, &deployment); err != nil {
		t.Fatal(err)
	}
	return deployment.Resources
}

// resource is the resource named name in the state, or nil.
func (p *program) resource(t *testing.T, typ, name string) *apitype.ResourceV3 {
	t.Helper()
	for _, r := range p.resources(t) {
		if string(r.Type) == typ && r.URN.Name() == name {
			return &r
		}
	}
	return nil
}

func randomID(t *testing.T) string {
	t.Helper()
	b := make([]byte, 4)
	if _, err := rand.Read(b); err != nil {
		t.Fatal(err)
	}
	return hex.EncodeToString(b)
}

// api asks the stack's API directly and decodes a 200 answer into out; it
// returns the status.
func api(t *testing.T, path string, out any) int {
	t.Helper()
	req, err := http.NewRequest(http.MethodGet, strings.TrimRight(os.Getenv(envAPIURL), "/")+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer "+os.Getenv(envAPIKey))
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode == http.StatusOK && out != nil {
		if err := json.Unmarshal(body, out); err != nil {
			t.Fatalf("GET %s: %v: %s", path, err, body)
		}
	}
	return resp.StatusCode
}

type apiDeployment struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Status      string `json:"status"`
	DockerImage string `json:"docker_image"`
}

func deploymentStatus(t *testing.T, id string) (apiDeployment, int) {
	t.Helper()
	var d apiDeployment
	status := api(t, "/deployments/"+url.PathEscape(id), &d)
	return d, status
}

// deploymentsNamed lists every deployment the API key's user can see with
// that name.
func deploymentsNamed(t *testing.T, name string) []apiDeployment {
	t.Helper()
	var named []apiDeployment
	for skip := 0; ; {
		var page struct {
			Deployments []apiDeployment `json:"deployments"`
			Total       int             `json:"total"`
		}
		if status := api(t, fmt.Sprintf("/deployments?skip=%d&limit=100", skip), &page); status != http.StatusOK {
			t.Fatalf("list deployments: HTTP %d", status)
		}
		for _, d := range page.Deployments {
			if d.Name == name {
				named = append(named, d)
			}
		}
		skip += len(page.Deployments)
		if len(page.Deployments) == 0 || skip >= page.Total {
			return named
		}
	}
}

type apiDatabase struct {
	ID                string                `json:"id"`
	Name              string                `json:"name"`
	Status            string                `json:"status"`
	EngineVersion     string                `json:"engine_version"`
	StorageSizeGB     int                   `json:"storage_size_gb"`
	CredentialSecrets *apiCredentialSecrets `json:"credential_secrets"`
}

type apiCredentialSecrets struct {
	URL string `json:"url"`
}

func databaseStatus(t *testing.T, id string) (apiDatabase, int) {
	t.Helper()
	var d apiDatabase
	status := api(t, "/databases/"+url.PathEscape(id), &d)
	return d, status
}

// databasesNamed lists every database the API key's user can see with that
// name.
func databasesNamed(t *testing.T, name string) []apiDatabase {
	t.Helper()
	var named []apiDatabase
	for skip := 0; ; {
		var page struct {
			Databases []apiDatabase `json:"databases"`
			Total     int           `json:"total"`
		}
		if status := api(t, fmt.Sprintf("/databases?skip=%d&limit=100", skip), &page); status != http.StatusOK {
			t.Fatalf("list databases: HTTP %d", status)
		}
		for _, d := range page.Databases {
			if d.Name == name {
				named = append(named, d)
			}
		}
		skip += len(page.Databases)
		if len(page.Databases) == 0 || skip >= page.Total {
			return named
		}
	}
}

func secretPath(name string) string {
	return "/secrets/" + url.PathEscape(name) + "?organization_id=" + url.QueryEscape(os.Getenv(envAccOrganizationID))
}

// secretValue is the value the API holds for the secret name, or "" with
// the status when it holds none.
func secretValue(t *testing.T, name string) (string, int) {
	t.Helper()
	var v struct {
		Value string `json:"value"`
	}
	path := "/secrets/" + url.PathEscape(name) + "/value?organization_id=" +
		url.QueryEscape(os.Getenv(envAccOrganizationID))
	status := api(t, path, &v)
	return v.Value, status
}

func outputString(t *testing.T, outputs auto.OutputMap, key string) string {
	t.Helper()
	v, ok := outputs[key]
	if !ok {
		t.Fatalf("no output %q in %v", key, outputs)
	}
	s, ok := v.Value.(string)
	if !ok {
		t.Fatalf("output %q is %T, not a string", key, v.Value)
	}
	return s
}
