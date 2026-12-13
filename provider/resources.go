// Package mengi bridges the Mengi Cloud Terraform provider to Pulumi.
package mengi

import (
	_ "embed"

	tfprovider "github.com/MengiCloud/terraform-provider-mengi/provider"
	pfbridge "github.com/pulumi/pulumi-terraform-bridge/v3/pkg/pf/tfbridge"
	"github.com/pulumi/pulumi-terraform-bridge/v3/pkg/tfbridge"
	"github.com/pulumi/pulumi-terraform-bridge/v3/pkg/tfbridge/tokens"
)

//go:embed cmd/pulumi-resource-mengi/bridge-metadata.json
var metadata []byte

// Version is the provider's release version, set at link time.
var Version = "0.0.0-alpha.0+dev"

// deploymentFields keeps command singular, as in the Terraform provider and
// the container spec: the bridge would otherwise name the list "commands".
// Each caller gets its own map: markNullableLookupResults adds to the data
// source's.
func deploymentFields() map[string]*tfbridge.SchemaInfo {
	return map[string]*tfbridge.SchemaInfo{"command": {Name: "command"}}
}

// clusterInfo replaces a cluster delete-first, as Terraform does: the new
// cluster keeps the name, which the API allows only once per organization.
// Its kubeconfig and endpoint are null for a key without administrator
// rights, its egress IP for a cluster without a fixed one.
func clusterInfo() *tfbridge.ResourceInfo {
	return &tfbridge.ResourceInfo{
		DeleteBeforeReplace: true,
		Fields: map[string]*tfbridge.SchemaInfo{
			"kubeconfig": {MarkAsOptional: tfbridge.True()},
			"endpoint":   {MarkAsOptional: tfbridge.True()},
			"egress_ip":  {MarkAsOptional: tfbridge.True()},
		},
	}
}

// databaseInfo replaces a database delete-first, like a cluster: the new
// database keeps the name, which the API allows only once per organization,
// and Pulumi replaces create-first by default.
func databaseInfo() *tfbridge.ResourceInfo {
	return &tfbridge.ResourceInfo{DeleteBeforeReplace: true}
}

// Provider maps the Terraform provider to the Pulumi package mengi: each
// mengi_<name> resource becomes mengi:index:<Name>, each data source
// mengi:index:get<Name>.
func Provider() tfbridge.ProviderInfo {
	p := tfbridge.ProviderInfo{
		P:                 pfbridge.ShimProvider(tfprovider.New(Version, tfprovider.WithUserAgent("pulumi-mengi/"+Version))()),
		Name:              "mengi",
		DisplayName:       "Mengi Cloud",
		Publisher:         "Mengi Cloud",
		Version:           Version,
		Description:       "Manage Mengi Cloud clusters, deployments, databases and secrets.",
		Keywords:          []string{"mengi", "kubernetes", "containers", "databases", "paas", "category/cloud"},
		LogoURL:           "https://raw.githubusercontent.com/MengiCloud/pulumi-mengi/main/assets/logo.svg",
		License:           "MPL-2.0",
		Homepage:          "https://mengi.cloud",
		Repository:        "https://github.com/MengiCloud/pulumi-mengi",
		GitHubOrg:         "MengiCloud",
		PluginDownloadURL: "github://api.github.com/MengiCloud/pulumi-mengi",
		MetadataInfo:      tfbridge.NewProviderMetadata(metadata),
		DocRules: &tfbridge.DocRuleInfo{EditRules: func(defaults []tfbridge.DocsEdit) []tfbridge.DocsEdit {
			// First, while the Terraform wording is still whole: the
			// defaults replace every "Terraform" with "Pulumi".
			return append([]tfbridge.DocsEdit{pulumiWordingEdit()}, defaults...)
		}},
		Resources: map[string]*tfbridge.ResourceInfo{
			"mengi_deployment": {Fields: deploymentFields()},
			"mengi_cluster":    clusterInfo(),
			"mengi_database":   databaseInfo(),
		},
		DataSources: map[string]*tfbridge.DataSourceInfo{
			"mengi_deployment": {Fields: deploymentFields()},
		},
		JavaScript: &tfbridge.JavaScriptInfo{
			PackageName: "@mengicloud/pulumi",
		},
		Python: &tfbridge.PythonInfo{
			PackageName: "pulumi_mengi",
			PyProject:   struct{ Enabled bool }{Enabled: true},
			// The oldest Python the pulumi package the SDK needs supports.
			PythonRequires: ">=3.10",
		},
		Golang: &tfbridge.GolangInfo{
			ImportBasePath:                 "github.com/MengiCloud/pulumi-mengi/sdk/go/mengi",
			GenerateResourceContainerTypes: true,
		},
		CSharp: &tfbridge.CSharpInfo{
			// nuget.org reserves the Pulumi.* prefix to Pulumi, so the .NET
			// package cannot be Pulumi.Mengi: it is MengiCloud.Pulumi.Mengi.
			RootNamespace:     "MengiCloud.Pulumi",
			PackageReferences: map[string]string{"Pulumi": "3.*"},
		},
	}
	p.MustComputeTokens(tokens.SingleModule("mengi_", "index", tokens.MakeStandard("mengi")))
	if err := markNullableLookupResults(&p); err != nil {
		panic(err)
	}
	return p
}
