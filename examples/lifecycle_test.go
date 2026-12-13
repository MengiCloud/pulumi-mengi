package examples

import (
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/pulumi/pulumi/sdk/v3/go/auto"
	"github.com/pulumi/pulumi/sdk/v3/go/auto/optpreview"
)

const (
	databaseType   = "mengi:index/database:Database"
	deploymentType = "mengi:index/deployment:Deployment"
	secretType     = "mengi:index/secret:Secret"
)

// TestAccLifecycle runs each SDK's program through create, a refresh that
// finds nothing to change, an update, a replacement of the database, an
// import of what it created, and a destroy, checking each step against the
// API.
func TestAccLifecycle(t *testing.T) {
	// Both SDKs write to the same test organization's secret store. Run the
	// programs one at a time and serialize writes within each Pulumi update
	// to avoid intermittent 502s when secrets are created concurrently.
	t.Setenv("PULUMI_PARALLEL", "1")
	for _, lang := range languages {
		t.Run(lang.name, func(t *testing.T) {
			p := newProgram(t, lang, "", "")

			up := p.Up(t)
			deploymentID := outputString(t, up.Outputs, "deploymentId")
			passwordID := outputString(t, up.Outputs, "passwordId")
			databaseID := outputString(t, up.Outputs, "databaseId")
			for key, want := range map[string]string{
				"clusterName":      os.Getenv(envAccClusterName),
				"organizationSlug": os.Getenv(envAccOrganizationSlug),
				"runningImage":     "nginx:1.27",
				"databaseStatus":   "running",
			} {
				if got := outputString(t, up.Outputs, key); got != want {
					t.Errorf("output %s = %q, want %q", key, got, want)
				}
			}
			p.wantDeployment(t, deploymentID, "nginx:1.27")
			p.wantDatabase(t, databaseID, 10)
			p.wantDatabaseCredentialUrlSecret(t, up.Outputs, databaseID)
			p.wantSecretValue(t, p.passwordName, p.password)
			p.wantSecretValue(t, p.tokenName, p.token)
			p.Preview(t, optpreview.Refresh(), optpreview.ExpectNoChanges())

			// A new token is sent only once its version changes: the
			// provider never reads it back, so it cannot see the change.
			p.SetConfig(t, "image", "nginx:1.28")
			newToken := "token-" + randomID(t)
			p.setSecretConfig(t, "token", newToken)
			p.SetConfig(t, "tokenVersion", "2")
			p.SetConfig(t, "databaseStorage", "20")
			up = p.Up(t)
			if got := outputString(t, up.Outputs, "runningImage"); got != "nginx:1.28" {
				t.Errorf("runningImage after the update = %q, want nginx:1.28", got)
			}
			p.wantDeployment(t, deploymentID, "nginx:1.28")
			p.wantDatabase(t, databaseID, 20)
			p.wantSecretValue(t, p.tokenName, newToken)
			p.Preview(t, optpreview.Refresh(), optpreview.ExpectNoChanges())
			// engineVersion replaces the database, which keeps its name: the
			// API allows a name once per organization, so the old database
			// must be gone before the new one is created.
			p.SetConfig(t, "databaseEngineVersion", "16")
			up = p.Up(t)
			replacedID := outputString(t, up.Outputs, "databaseId")
			if replacedID == databaseID {
				t.Errorf("databaseId after changing engineVersion is still %s, want a new database", databaseID)
			}
			if _, status := databaseStatus(t, databaseID); status != http.StatusNotFound {
				t.Errorf("replaced database %s: HTTP %d, want 404", databaseID, status)
			}
			databaseID = replacedID
			p.wantDatabase(t, databaseID, 20)
			if d, _ := databaseStatus(t, databaseID); d.Name != p.databaseName || d.EngineVersion != "16" {
				t.Errorf("database %s is %q on version %q, want %q on 16", databaseID, d.Name, d.EngineVersion, p.databaseName)
			}
			p.Preview(t, optpreview.Refresh(), optpreview.ExpectNoChanges())
			p.wantNoPlaintext(t, map[string]string{
				"the password": p.password, "the first token": p.token, "the second token": newToken,
				"the API key": os.Getenv(envAPIKey),
			})

			// Forget the deployment, the database and the password, then
			// import them. An import does not read a secret's value, so the
			// next up sends it once; nothing is created or replaced.
			for _, r := range []struct{ typ, name string }{
				{deploymentType, "web"}, {databaseType, "database"}, {secretType, "password"},
			} {
				res := p.resource(t, r.typ, r.name)
				if res == nil {
					t.Fatalf("%s %s is not in the state", r.typ, r.name)
				}
				p.pulumi(t, "state", "delete", string(res.URN), "--yes")
			}
			p.Import(t, secretType, "password", passwordID, "")
			p.Import(t, deploymentType, "web", deploymentID, "")
			p.Import(t, databaseType, "database", databaseID, "")
			up = p.Up(t)
			changes := *up.Summary.ResourceChanges
			for op, n := range changes {
				if op != "same" && op != "update" {
					t.Errorf("up after the import: %d %s, want only same and update", n, op)
				}
			}
			if n := changes["update"]; n != 1 {
				t.Errorf("up after the import updated %d resources, want 1: the password's value", n)
			}
			p.Preview(t, optpreview.Refresh(), optpreview.ExpectNoChanges())
			p.wantDeployment(t, deploymentID, "nginx:1.28")
			p.wantDatabase(t, databaseID, 20)

			p.Destroy(t)
			if _, status := deploymentStatus(t, deploymentID); status != http.StatusNotFound {
				t.Errorf("deployment %s after destroy: HTTP %d, want 404", deploymentID, status)
			}
			if _, status := databaseStatus(t, databaseID); status != http.StatusNotFound {
				t.Errorf("database %s after destroy: HTTP %d, want 404", databaseID, status)
			}
			for _, name := range []string{p.passwordName, p.tokenName} {
				if status := api(t, secretPath(name), nil); status != http.StatusNotFound {
					t.Errorf("secret %s after destroy: HTTP %d, want 404", name, status)
				}
			}
		})
	}
}

// TestAccFailedCreateLeavesNothing has the fake worker fail one resource
// while its create waits: the up must fail with that resource's error, and
// neither the state nor the API may keep it. The deployment depends on the
// database through DATABASE_URL, so the two failures are separate scenarios:
// in the database-failure one the deployment never starts.
func TestAccFailedCreateLeavesNothing(t *testing.T) {
	// These programs also create secrets in the shared test organization
	// before the database or deployment failure is checked.
	t.Setenv("PULUMI_PARALLEL", "1")
	for _, lang := range languages {
		for _, scenario := range []struct {
			name               string
			deploymentSuffix   string
			databaseSuffix     string
			reason             string
			failedResourceType string
			failedResourceName string
			leftInAPI          func(t *testing.T, name string) bool
		}{
			{
				name:               "deployment",
				deploymentSuffix:   "-fail",
				reason:             "fake worker: the image could not be pulled",
				failedResourceType: deploymentType,
				failedResourceName: "web",
				leftInAPI: func(t *testing.T, name string) bool {
					return len(deploymentsNamed(t, name)) > 0
				},
			},
			{
				name:               "database",
				databaseSuffix:     "-fail",
				reason:             "fake worker: the database did not start",
				failedResourceType: databaseType,
				failedResourceName: "database",
				leftInAPI: func(t *testing.T, name string) bool {
					return len(databasesNamed(t, name)) > 0
				},
			},
		} {
			t.Run(lang.name+"/"+scenario.name, func(t *testing.T) {
				p := newProgram(t, lang, scenario.deploymentSuffix, scenario.databaseSuffix)

				_, err := p.UpErr(t)
				if err == nil {
					t.Fatal("up succeeded; the fake worker fails every resource whose name contains -fail")
				}
				if !strings.Contains(err.Error(), scenario.reason) {
					t.Errorf("up failed without the error %q: %v", scenario.reason, err)
				}
				if r := p.resource(t, scenario.failedResourceType, scenario.failedResourceName); r != nil {
					t.Errorf("the failed resource is in the state as %s", r.ID)
				}
				name := p.deploymentName
				if scenario.failedResourceType == databaseType {
					name = p.databaseName
				}
				if scenario.leftInAPI(t, name) {
					t.Errorf("the failed resource is left in the API under %s", name)
				}
			})
		}
	}
}

func (p *program) wantDeployment(t *testing.T, id, image string) {
	t.Helper()
	d, status := deploymentStatus(t, id)
	if status != http.StatusOK || d.Status != "running" || d.DockerImage != image {
		t.Errorf("deployment %s: HTTP %d, status %q, image %q; want 200, running, %s",
			id, status, d.Status, d.DockerImage, image)
	}
}

func (p *program) wantDatabase(t *testing.T, id string, storageGB int) {
	t.Helper()
	d, status := databaseStatus(t, id)
	if status != http.StatusOK || d.Status != "running" || d.StorageSizeGB != storageGB {
		t.Errorf("database %s: HTTP %d, status %q, storage %d GB; want 200, running, %d GB",
			id, status, d.Status, d.StorageSizeGB, storageGB)
	}
}

// wantDatabaseCredentialUrlSecret checks the program's exported credential
// secret name against what the API returns for the database: the provider
// carries the API's value, it does not compute a naming rule itself.
func (p *program) wantDatabaseCredentialUrlSecret(t *testing.T, outputs auto.OutputMap, id string) {
	t.Helper()
	d, status := databaseStatus(t, id)
	if status != http.StatusOK || d.CredentialSecrets == nil || d.CredentialSecrets.URL == "" {
		t.Fatalf("database %s: HTTP %d, credential_secrets %+v; want the names the API returned", id, status, d.CredentialSecrets)
	}
	if got := outputString(t, outputs, "databaseCredentialUrlSecret"); got != d.CredentialSecrets.URL {
		t.Errorf("databaseCredentialUrlSecret = %q; want the API's %q", got, d.CredentialSecrets.URL)
	}
}

func (p *program) wantSecretValue(t *testing.T, name, want string) {
	t.Helper()
	if got, status := secretValue(t, name); status != http.StatusOK || got != want {
		t.Errorf("secret %s: HTTP %d, value %q; want 200, %q", name, status, got, want)
	}
}

// wantNoPlaintext checks that no value of secrets is in the state in plain
// text. A failure names the value, never prints it.
func (p *program) wantNoPlaintext(t *testing.T, secrets map[string]string) {
	t.Helper()
	// Not ExportStack: the Automation API exports with --show-secrets.
	state := p.pulumi(t, "stack", "export")
	for what, v := range secrets {
		if strings.Contains(state, v) {
			t.Errorf("the state holds %s in plain text", what)
		}
	}
}
