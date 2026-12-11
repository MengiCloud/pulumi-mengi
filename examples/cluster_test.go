package examples

import (
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/pulumi/pulumi/sdk/v3/go/auto/optpreview"
	"github.com/pulumi/pulumi/sdk/v3/go/common/apitype"
)

// The cluster programs make a Hetzner cluster, in nbg1 unless the
// configuration names another region, which the stack
// offers offline with Kubernetes 1.35, 1.36 and 1.37. The fake worker
// provisions a cluster named tfacc-* in some seconds and applies a change
// as soon; a name containing -fail fails to provision and -lost never
// applies a change. A change fails while the server type starts with
// "fail".

const clusterType = "mengi:index/cluster:Cluster"

var clusterLanguages = []language{
	{name: "typescript", dir: "cluster-ts", link: linkNodePackage},
	{name: "python", dir: "cluster-python", link: linkPythonPackage},
}

// clusterConfig is the configuration the cluster programs read besides
// the cluster's name and organization: region, kubernetesMinor,
// serverType, minNodes, maxNodes, maintenanceWeekday and updateTimeout. A key it lacks
// is left out of the stack's configuration.
type clusterConfig map[string]string

var clusterConfigKeys = []string{"region", "kubernetesMinor", "serverType", "minNodes", "maxNodes", "maintenanceWeekday",
	"updateTimeout"}

// newClusterProgram is newProgram for a cluster program, with a cluster
// named tfacc-<random><suffix>.
func newClusterProgram(t *testing.T, lang language, suffix string) (*program, string) {
	t.Helper()
	p := newProgram(t, lang, "", "")
	name := "tfacc-" + randomID(t) + suffix
	p.SetConfig(t, "clusterName", name)
	return p, name
}

func (p *program) setCluster(t *testing.T, config clusterConfig) {
	t.Helper()
	for _, key := range clusterConfigKeys {
		if value, ok := config[key]; ok {
			p.SetConfig(t, key, value)
		} else if err := p.CurrentStack().RemoveConfig(p.Context(), key); err != nil {
			t.Fatal(err)
		}
	}
}

// TestAccClusterLifecycle runs each SDK's cluster program through create, a
// change of its settings, an upgrade, an import of what it created and a
// destroy, checking each step against the API.
func TestAccClusterLifecycle(t *testing.T) {
	for _, lang := range clusterLanguages {
		t.Run(lang.name, func(t *testing.T) {
			t.Parallel()
			p, name := newClusterProgram(t, lang, "")
			config := clusterConfig{"kubernetesMinor": "1.36", "serverType": "cx23", "minNodes": "1", "maxNodes": "3",
				"maintenanceWeekday": "5"}
			p.setCluster(t, config)

			up := p.Up(t)
			id := outputString(t, up.Outputs, "clusterId")
			if got := outputString(t, up.Outputs, "status"); got != "running" {
				t.Errorf("status = %q, want running", got)
			}
			if got := outputString(t, up.Outputs, "kubernetesVersion"); !strings.HasPrefix(got, "v1.36.") {
				t.Errorf("kubernetesVersion = %q, want v1.36.x", got)
			}
			endpoint := "https://" + id + ".tfacc.invalid:6443"
			if v := up.Outputs["endpoint"]; !v.Secret || v.Value != endpoint {
				t.Errorf("output endpoint = %v (secret %t), want %q as a secret", v.Value, v.Secret, endpoint)
			}
			if v := up.Outputs["kubeconfig"]; !v.Secret || !strings.Contains(fmt.Sprint(v.Value), endpoint) {
				t.Errorf("output kubeconfig (secret %t) is not a secret kubeconfig for %s", v.Secret, endpoint)
			}
			wantCluster(t, id, config)
			p.Preview(t, optpreview.Refresh(), optpreview.ExpectNoChanges())

			config = clusterConfig{"kubernetesMinor": "1.36", "serverType": "cx33", "minNodes": "2", "maxNodes": "4",
				"maintenanceWeekday": "6"}
			p.setCluster(t, config)
			p.Up(t)
			wantCluster(t, id, config)
			p.Preview(t, optpreview.Refresh(), optpreview.ExpectNoChanges())

			config["kubernetesMinor"] = "1.37"
			p.setCluster(t, config)
			up = p.Up(t)
			if got := outputString(t, up.Outputs, "kubernetesVersion"); !strings.HasPrefix(got, "v1.37.") {
				t.Errorf("kubernetesVersion after the upgrade = %q, want v1.37.x", got)
			}
			wantCluster(t, id, config)
			p.Preview(t, optpreview.Refresh(), optpreview.ExpectNoChanges())
			p.wantNoPlaintext(t, map[string]string{"the cluster's endpoint": id + ".tfacc.invalid"})

			// Forget the cluster, then import it: the next up changes
			// nothing.
			res := p.resource(t, clusterType, "cluster")
			if res == nil {
				t.Fatalf("%s cluster is not in the state", clusterType)
			}
			p.pulumi(t, "state", "delete", string(res.URN), "--yes")
			p.Import(t, clusterType, "cluster", id, "")
			up = p.Up(t)
			for op, n := range *up.Summary.ResourceChanges {
				if op != "same" {
					t.Errorf("up after the import: %d %s, want only same", n, op)
				}
			}
			p.Preview(t, optpreview.Refresh(), optpreview.ExpectNoChanges())

			p.Destroy(t)
			if _, status := clusterStatus(t, id); status != http.StatusNotFound {
				t.Errorf("cluster %s (%s) after destroy: HTTP %d, want 404", name, id, status)
			}
		})
	}
}

// TestAccClusterFailedCreateLeavesNothing has the fake worker fail the
// cluster while its create waits: the up must fail with the reason, and
// neither the state nor the API may keep the cluster.
func TestAccClusterFailedCreateLeavesNothing(t *testing.T) {
	for _, lang := range clusterLanguages {
		t.Run(lang.name, func(t *testing.T) {
			t.Parallel()
			p, name := newClusterProgram(t, lang, "-fail")
			p.setCluster(t, clusterConfig{"minNodes": "1", "maxNodes": "3"})

			_, err := p.UpErr(t)
			if err == nil {
				t.Fatal("up succeeded; the fake worker fails every cluster whose name contains -fail")
			}
			for _, want := range []string{"Cluster failed and was deleted", `status "error"`,
				"The cluster was deleted, so nothing is left behind"} {
				if !strings.Contains(err.Error(), want) {
					t.Errorf("up failed without %q: %v", want, err)
				}
			}
			if r := p.resource(t, clusterType, "cluster"); r != nil {
				t.Errorf("the failed cluster is in the state as %s", r.ID)
			}
			if c := clusterNamed(t, name); c != nil {
				t.Errorf("the failed cluster is left in the API: %+v", *c)
			}
		})
	}
}

// TestAccClusterFailedChange has the fake worker fail a change of the
// server type: the up must fail, and the next preview still show the
// change, also after a refresh. A server type that works then applies.
func TestAccClusterFailedChange(t *testing.T) {
	for _, lang := range clusterLanguages {
		t.Run(lang.name, func(t *testing.T) {
			t.Parallel()
			p, _ := newClusterProgram(t, lang, "")
			config := clusterConfig{"serverType": "cx23", "minNodes": "1", "maxNodes": "3"}
			p.setCluster(t, config)
			id := outputString(t, p.Up(t).Outputs, "clusterId")

			config["serverType"] = "fail-x"
			p.setCluster(t, config)
			_, err := p.UpErr(t)
			if err == nil || !strings.Contains(err.Error(), "change could not be completed") ||
				!strings.Contains(err.Error(), "apply again to retry") {
				t.Fatalf("up with server type fail-x: %v; want the failed change's error", err)
			}
			p.wantPendingUpdate(t)

			config["serverType"] = "cx33"
			p.setCluster(t, config)
			p.Up(t)
			wantCluster(t, id, config)
			p.Preview(t, optpreview.Refresh(), optpreview.ExpectNoChanges())
		})
	}
}

// TestAccClusterReplace changes the region, which replaces the cluster: the
// old one must go first, as the new one takes its name.
func TestAccClusterReplace(t *testing.T) {
	for _, lang := range clusterLanguages {
		t.Run(lang.name, func(t *testing.T) {
			t.Parallel()
			p, name := newClusterProgram(t, lang, "")
			config := clusterConfig{"minNodes": "1", "maxNodes": "3"}
			p.setCluster(t, config)
			oldID := outputString(t, p.Up(t).Outputs, "clusterId")

			config["region"] = "fsn1"
			p.setCluster(t, config)
			newID := outputString(t, p.Up(t).Outputs, "clusterId")
			if newID == oldID {
				t.Fatalf("cluster %s kept its ID %s; want it replaced", name, oldID)
			}
			if _, status := clusterStatus(t, oldID); status != http.StatusNotFound {
				t.Errorf("the replaced cluster %s: HTTP %d, want 404", oldID, status)
			}
			wantCluster(t, newID, config)
			p.Preview(t, optpreview.Refresh(), optpreview.ExpectNoChanges())
		})
	}
}

// TestAccClusterLostChange has the fake worker never apply a change: the up
// must fail when the update timeout the program sets runs out, and the
// next preview still show the change.
func TestAccClusterLostChange(t *testing.T) {
	for _, lang := range clusterLanguages {
		t.Run(lang.name, func(t *testing.T) {
			t.Parallel()
			p, _ := newClusterProgram(t, lang, "-lost")
			p.setCluster(t, clusterConfig{"minNodes": "1", "maxNodes": "3"})
			p.Up(t)

			p.setCluster(t, clusterConfig{"minNodes": "2", "maxNodes": "4", "updateTimeout": "15s"})
			_, err := p.UpErr(t)
			if err == nil || !strings.Contains(err.Error(), "has not finished applying the change") ||
				!strings.Contains(err.Error(), "within 15s") {
				t.Fatalf("up with a change the fake worker never applies: %v; want the update timeout's error", err)
			}
			p.wantPendingUpdate(t)
		})
	}
}

// wantPendingUpdate checks that a preview, after a refresh, would update
// the cluster.
func (p *program) wantPendingUpdate(t *testing.T) {
	t.Helper()
	preview := p.Preview(t, optpreview.Refresh())
	if n := preview.ChangeSummary[apitype.OpUpdate]; n != 1 {
		t.Errorf("preview after the failed change: %v; want the cluster's update", preview.ChangeSummary)
	}
}

type apiCluster struct {
	ID                 string  `json:"id"`
	Name               string  `json:"name"`
	Status             string  `json:"status"`
	Region             string  `json:"region"`
	KubernetesMinor    *string `json:"kubernetes_minor"`
	ServerType         *string `json:"server_type"`
	MinNodes           *int    `json:"min_nodes"`
	MaxNodes           *int    `json:"max_nodes"`
	MaintenanceWeekday *int    `json:"maintenance_weekday"`
	Generation         int     `json:"generation"`
	ObservedGeneration int     `json:"observed_generation"`
	UpdateError        *string `json:"update_error"`
}

func clusterStatus(t *testing.T, id string) (apiCluster, int) {
	t.Helper()
	var c apiCluster
	status := api(t, "/clusters/"+url.PathEscape(id), &c)
	return c, status
}

// clusterNamed is the cluster the API key's user sees by that name, or nil.
// The list has no pages.
func clusterNamed(t *testing.T, name string) *apiCluster {
	t.Helper()
	var list struct {
		Clusters []apiCluster `json:"clusters"`
	}
	if status := api(t, "/clusters", &list); status != http.StatusOK {
		t.Fatalf("list clusters: HTTP %d", status)
	}
	for _, c := range list.Clusters {
		if c.Name == name {
			return &c
		}
	}
	return nil
}

// wantCluster checks that the cluster runs with every change applied and
// holds the settings in config.
func wantCluster(t *testing.T, id string, config clusterConfig) {
	t.Helper()
	c, status := clusterStatus(t, id)
	str := func(s *string) string {
		if s == nil {
			return ""
		}
		return *s
	}
	num := func(n *int) string {
		if n == nil {
			return ""
		}
		return strconv.Itoa(*n)
	}
	held := map[string]string{
		"region":             c.Region,
		"kubernetesMinor":    str(c.KubernetesMinor),
		"serverType":         str(c.ServerType),
		"minNodes":           num(c.MinNodes),
		"maxNodes":           num(c.MaxNodes),
		"maintenanceWeekday": num(c.MaintenanceWeekday),
	}
	got := fmt.Sprintf("HTTP %d, %s, applied %t", status, c.Status,
		c.ObservedGeneration >= c.Generation && str(c.UpdateError) == "")
	var want []string
	for _, key := range clusterConfigKeys {
		if value, ok := config[key]; ok && key != "updateTimeout" {
			got += fmt.Sprintf(", %s %s", key, held[key])
			want = append(want, fmt.Sprintf("%s %s", key, value))
		}
	}
	if w := "HTTP 200, running, applied true, " + strings.Join(want, ", "); got != w {
		t.Errorf("cluster %s: %s; want %s", id, got, w)
	}
}
