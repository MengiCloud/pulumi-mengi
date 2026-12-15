package mengi

import (
	"slices"
	"strings"
	"testing"

	tfprovider "github.com/MengiCloud/terraform-provider-mengi/provider"
	pfbridge "github.com/pulumi/pulumi-terraform-bridge/v3/pkg/pf/tfbridge"
	"github.com/pulumi/pulumi-terraform-bridge/v3/pkg/tfbridge"
)

// required is the sorted required list of the schema object at path.
func required(t *testing.T, s map[string]any, path ...string) []string {
	t.Helper()
	list, _ := lookup(s, append(path, "required")...).([]any)
	var names []string
	for _, name := range list {
		names = append(names, name.(string))
	}
	slices.Sort(names)
	return names
}

// A lookup result's types promise only what the API always returns: a
// program the types let through must not fail on a deployment without
// health checks or with an environment variable that reads a secret.
func TestLookupResultsTypeWhatMayBeMissingOptional(t *testing.T) {
	s := schema(t)
	const fn = "mengi:index/getDeployment:getDeployment"
	for _, tc := range []struct {
		path []string
		want []string
	}{
		{[]string{"functions", fn, "outputs"}, []string{
			// Top-level scalars keep the bridge's typing.
			"clusterId", "containerPort", "cpuRequest", "customDomain", "customDomainTarget", "customValuesYaml", "deploymentType",
			"dockerImage", "endpointUrl", "failoverHealthRoute", "helmChartName", "helmChartVersion",
			"helmIngressValues", "helmRepoUrl", "httpsRedirect", "id", "imageAllowTags", "imageIgnoreTags",
			"imageUpdateConstraint", "imageUpdateStrategy", "memoryRequestMb", "name", "organizationId",
			"replicas", "runAsUid", "status", "storageSizeGb",
		}},
		{[]string{"functions", fn, "inputs"}, []string{"id"}},
		{[]string{"types", "mengi:index/getDeploymentEnvironmentVariable:getDeploymentEnvironmentVariable"},
			[]string{"name"}},
		{[]string{"types", "mengi:index/getDeploymentHealthChecks:getDeploymentHealthChecks"}, nil},
		{[]string{"types", "mengi:index/getDeploymentHealthChecksReadiness:getDeploymentHealthChecksReadiness"},
			[]string{"enabled"}},
		{[]string{"types", "mengi:index/getDeploymentVolume:getDeploymentVolume"}, []string{"path", "sizeGb"}},
		{[]string{"types", "mengi:index/getDeploymentBackups:getDeploymentBackups"},
			[]string{"enabled", "retentionDays", "schedule"}},
		// The resource's own types are the bridge's.
		{[]string{"types", "mengi:index/DeploymentEnvironmentVariable:DeploymentEnvironmentVariable"},
			[]string{"name"}},
	} {
		if got := required(t, s, tc.path...); !slices.Equal(got, tc.want) {
			t.Errorf("%s: required %v, want %v", strings.Join(tc.path, "."), got, tc.want)
		}
	}
	if got := required(t, s, "functions", "mengi:index/getDatabase:getDatabase", "outputs"); slices.Contains(got, "extensions") {
		t.Errorf("getDatabase requires extensions, which the API leaves out when there are none")
	}
}

// A new data source, or a renamed or removed attribute, fails generation
// instead of leaving a lookup typed by guesswork.
func TestLookupAlwaysSetFollowsTheDataSources(t *testing.T) {
	saved := lookupAlwaysSet
	t.Cleanup(func() { lookupAlwaysSet = saved })
	lookupAlwaysSet = map[string][]string{
		"mengi_cluster":      {},
		"mengi_database":     {"name"},
		"mengi_deployment":   {"volumes.path", "volumes.no_such_attribute"},
		"mengi_organization": {},
	}
	p := tfbridge.ProviderInfo{P: pfbridge.ShimProvider(tfprovider.New(Version)())}
	err := markNullableLookupResults(&p)
	if err == nil {
		t.Fatal("no error")
	}
	for _, want := range []string{"mengi_database.name in lookupAlwaysSet", "mengi_deployment.volumes.no_such_attribute"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error %q does not name %s", err, want)
		}
	}
	if strings.Contains(err.Error(), "volumes.path") {
		t.Errorf("error %q names volumes.path, which is a nested attribute always set", err)
	}

	delete(lookupAlwaysSet, "mengi_organization")
	if err := markNullableLookupResults(&tfbridge.ProviderInfo{P: p.P}); err == nil ||
		!strings.Contains(err.Error(), "data source mengi_organization is missing") {
		t.Errorf("a data source missing from lookupAlwaysSet: error %v", err)
	}
}
