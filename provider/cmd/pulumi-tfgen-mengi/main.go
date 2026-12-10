// pulumi-tfgen-mengi writes the Pulumi schema and the SDKs from the Terraform provider's schema.
package main

import (
	mengi "github.com/MengiCloud/pulumi-mengi/provider"
	"github.com/pulumi/pulumi-terraform-bridge/v3/pkg/pf/tfgen"
)

func main() { tfgen.Main("mengi", mengi.Provider()) }
