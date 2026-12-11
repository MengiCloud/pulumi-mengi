package mengi

import (
	"bytes"

	"github.com/pulumi/pulumi-terraform-bridge/v3/pkg/tfbridge"
)

// pulumiWording rewrites the Terraform provider's docs where they describe
// Terraform's behaviour rather than the resource's, before the bridge turns
// them into the SDKs' descriptions and examples. TestSchemaSpeaksPulumi
// fails when a rewording upstream leaves a Terraform phrase behind.
var pulumiWording = []struct{ from, to string }{
	// mengi_secret
	{
		"Set its value with either `value`, which Terraform keeps in the state so that a change made outside " +
			"Terraform shows in the next plan, or `value_wo`, which Terraform never stores (Terraform 1.11 or later, " +
			"OpenTofu 1.11 or later).",
		"Set its value with either `value`, which Pulumi keeps in the state as a secret so that " +
			"`pulumi preview --refresh` shows a change made outside Pulumi, or `value_wo`, which the provider " +
			"never reads back.",
	},
	{
		"The secret value. Terraform stores it in the state, and a change made outside Terraform shows in the " +
			"next plan. An import does not read it, so the first apply after an import sends it again.",
		"The secret value. Pulumi stores it in the state as a secret, and `pulumi preview --refresh` shows a " +
			"change made outside Pulumi. An import does not read it, so the first `pulumi up` after an import " +
			"sends it again.",
	},
	{
		"The secret value, write-only: Terraform sends it to the API but never stores it in the plan or the " +
			"state. Needs Terraform 1.11 or later, or OpenTofu 1.11 or later. Terraform cannot see a change to it, " +
			"so change `value_wo_version` to send a new value.",
		"The secret value, write-only: the provider sends it to the API and never reads it back, so a change " +
			"made outside Pulumi does not show. Pulumi keeps it in the state's inputs, encrypted as a secret. " +
			"Pulumi cannot see a change to it, so change `value_wo_version` to send a new value.",
	},
	{
		"> **NOTE**: [Write-only arguments](https://developer.hashicorp.com/terraform/language/resources/" +
			"ephemeral#write-only-arguments) are supported in Terraform 1.11 and later.\n",
		"",
	},
	{
		"# The value is kept in the state, so changes made outside Terraform show up\n# in the next plan.",
		"# The value is kept in the state as a secret, so a refresh shows a change\n# made outside Pulumi.",
	},
	{
		"# Write-only (Terraform 1.11 or OpenTofu 1.11 and later): the value never\n# reaches the state. " +
			"Raise value_wo_version to send a new value.",
		"# Write-only: the provider never reads the value back. Raise\n# value_wo_version to send a new value.",
	},
	{
		"reads it into an environment variable through `environment_variables.secret_ref`",
		"reads it into an environment variable through the variable's `secret_ref`",
	},
	{
		"The key a deployment's `environment_variables.secret_ref` reads the secret by.",
		"The key the `secret_ref` of a deployment's environment variable reads the secret by.",
	},
	// mengi_deployment and mengi_database, resource and data source
	{"such as `mengi_secret.example.key`.", "such as the `key` of a secret."},
	// The bridge drops the state of a create that fails, so a deployment,
	// database or cluster whose delete failed too is no longer in the stack.
	{
		"A create that fails deletes what it created and reports the reason.",
		"A create that fails deletes what it created and reports the reason. If that delete fails too, the " +
			"error says so and the stack keeps nothing of it: find it in Mengi Cloud and import or delete it " +
			"before running `pulumi up` again.",
	},
	{
		"a create that fails deletes the cluster and reports the reason.",
		"a create that fails deletes the cluster and reports the reason. If that delete fails too, the error " +
			"says so and the stack keeps nothing of it: find the cluster in Mengi Cloud and import or delete it " +
			"before running `pulumi up` again.",
	},
	// The example reads var.db_password without declaring it, which the
	// converted examples then use undeclared.
	{
		"data \"mengi_cluster\" \"prod\" {\n  name = \"prod-eu\"\n}\n\nresource \"mengi_secret\" \"db_password\" {",
		"variable \"db_password\" {\n  type      = string\n  sensitive = true\n}\n\n" +
			"data \"mengi_cluster\" \"prod\" {\n  name = \"prod-eu\"\n}\n\nresource \"mengi_secret\" \"db_password\" {",
	},
	// mengi_database: the example converter has no tostring, and turns an
	// interpolation into a number or, in C#, into a string of the output
	// object rather than its value.
	{"    { name = \"DB_PORT\", value = tostring(data.mengi_database.main.connection_port) },\n", ""},
	{"    { name = \"DB_PORT\", value = tostring(mengi_database.main.connection_port) },\n", ""},
	{"`lifecycle { prevent_destroy = true }` guards against that.", "the `protect` resource option guards against that."},
	// Without a refresh, the stack does not see that a change failed.
	{"gets the change again on the next apply, which retries it.",
		"gets the change again on the next `pulumi up --refresh`, which retries it."},
	// The bridge would write the extension's name in each language's case.
	{"such as `pg_stat_statements`. MySQL ignores them.", "such as pg\\_stat\\_statements. MySQL ignores them."},
	{"A destroy reads it from the state, so a new value needs an apply first.",
		"A destroy reads it from the state, so a new value needs a `pulumi up` first."},
}

func pulumiWordingEdit() tfbridge.DocsEdit {
	return tfbridge.DocsEdit{
		Path: "*",
		Edit: func(_ string, content []byte) ([]byte, error) {
			for _, r := range pulumiWording {
				content = bytes.ReplaceAll(content, []byte(r.from), []byte(r.to))
			}
			return content, nil
		},
	}
}
