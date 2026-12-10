// pulumi-resource-mengi is the Pulumi resource provider plugin for Mengi Cloud.
package main

import (
	"context"
	_ "embed"

	mengi "github.com/MengiCloud/pulumi-mengi/provider"
	"github.com/pulumi/pulumi-terraform-bridge/v3/pkg/pf/tfbridge"
)

//go:embed schema.json
var schema []byte

func main() {
	tfbridge.Main(context.Background(), "mengi", mengi.Provider(), tfbridge.ProviderMetadata{PackageSchema: schema})
}
