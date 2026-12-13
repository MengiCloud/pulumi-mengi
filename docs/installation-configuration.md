---
title: Mengi Cloud Installation & Configuration
meta_desc: Install the Mengi Cloud provider for Pulumi and give it the API key it manages your Mengi Cloud resources with.
layout: package
---

## Installation

The Mengi Cloud provider is available as a package in these Pulumi languages:

- JavaScript/TypeScript: [`@mengicloud/pulumi`](https://www.npmjs.com/package/@mengicloud/pulumi)
- Python: [`pulumi-mengi`](https://pypi.org/project/pulumi-mengi/)
- Go: [`github.com/MengiCloud/pulumi-mengi/sdk/go/mengi`](https://pkg.go.dev/github.com/MengiCloud/pulumi-mengi/sdk/go/mengi)
- .NET: [`MengiCloud.Pulumi.Mengi`](https://www.nuget.org/packages/MengiCloud.Pulumi.Mengi)

Each package names the provider plugin of its own version, and Pulumi downloads that plugin from the [pulumi-mengi releases](https://github.com/MengiCloud/pulumi-mengi/releases) on the first `pulumi preview` or `pulumi up`. To install it ahead of time, for example on a machine that runs without network access later, give the version:

```bash
pulumi plugin install resource mengi <version> --server github://api.github.com/MengiCloud/pulumi-mengi
```

## Configuration

The provider authenticates with a Mengi Cloud API key. Create one in Mengi Cloud under Settings, API Keys. The key acts as the user who created it, in the organizations that user belongs to.

The provider accepts these settings:

- `apiKey` (Required, Secret): The API key. May also be set with the `MENGI_API_KEY` environment variable; `apiKey` takes precedence when both are set.
- `apiUrl` (Optional): The base URL of the Mengi Cloud API, ending in `/api/v1`. It must use `https`, except for an API on the same machine (`localhost` or a loopback address). May also be set with the `MENGI_API_URL` environment variable. Defaults to `https://api.mengi.cloud/api/v1`.

### Stack configuration

Store the key in the stack's configuration, encrypted:

```bash
pulumi config set --secret mengi:apiKey <your-api-key>
```

### Environment variable

Or leave it out of the stack and set it in the environment that runs Pulumi, for example in a CI job's secrets:

```bash
export MENGI_API_KEY=<your-api-key>
```

### Pulumi ESC

Or keep the key in a [Pulumi ESC](https://www.pulumi.com/docs/esc/) environment, so that several stacks share it:

```yaml
values:
  pulumiConfig:
    mengi:apiKey:
      fn::secret: <your-api-key>
```

and import the environment in the stack's configuration file, `Pulumi.<stack>.yaml`:

```yaml
environment:
  - <your-environment>
```

### Several API keys in one program

The settings above configure the default provider, which every resource uses unless told otherwise. To manage resources with another API key as well, for example in an organization the first key's user does not belong to, create a provider of your own and pass it to those resources. The second key's user must belong to the organization the resources belong to, and each resource names that organization explicitly, so the write cannot land in the key holder's personal organization:

{{< chooser language "typescript,python,go,csharp" >}}
{{% choosable language typescript %}}

```typescript
import * as pulumi from "@pulumi/pulumi";
import * as mengi from "@mengicloud/pulumi";

const config = new pulumi.Config();

// A second API key, of a user in another organization.
const partner = new mengi.Provider("partner", {
    apiKey: config.requireSecret("partnerApiKey"),
});

// The organization the second key manages, found by its slug. The lookup
// runs with the second key too: the first key's user may not see that org.
const partnerOrg = mengi.getOrganizationOutput({ slug: "partner-org" }, { provider: partner });

new mengi.Secret("shared-token", {
    name: "SHARED_TOKEN",
    organizationId: partnerOrg.id,
    value: config.requireSecret("sharedToken"),
}, { provider: partner });
```

{{% /choosable %}}
{{% choosable language python %}}

```python
import pulumi
import pulumi_mengi as mengi

config = pulumi.Config()

# A second API key, of a user in another organization.
partner = mengi.Provider("partner",
    api_key=config.require_secret("partnerApiKey"))

# The organization the second key manages, found by its slug. The lookup
# runs with the second key too: the first key's user may not see that org.
partner_org = mengi.get_organization_output(slug="partner-org",
    opts=pulumi.InvokeOptions(provider=partner))

mengi.Secret("shared-token",
    name="SHARED_TOKEN",
    organization_id=partner_org.id,
    value=config.require_secret("sharedToken"),
    opts=pulumi.ResourceOptions(provider=partner))
```

{{% /choosable %}}
{{% choosable language go %}}

```go
package main

import (
	"github.com/MengiCloud/pulumi-mengi/sdk/go/mengi"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi/config"
)

func main() {
	pulumi.Run(func(ctx *pulumi.Context) error {
		cfg := config.New(ctx, "")

		// A second API key, of a user in another organization.
		partner, err := mengi.NewProvider(ctx, "partner", &mengi.ProviderArgs{
			ApiKey: cfg.RequireSecret("partnerApiKey"),
		})
		if err != nil {
			return err
		}

		// The organization the second key manages, found by its slug. The
		// lookup runs with the second key too: the first key's user may not
		// see that organization.
		partnerOrg := mengi.GetOrganizationOutput(ctx, mengi.GetOrganizationOutputArgs{
			Slug: pulumi.String("partner-org"),
		}, pulumi.Provider(partner))

		_, err = mengi.NewSecret(ctx, "shared-token", &mengi.SecretArgs{
			Name:           pulumi.String("SHARED_TOKEN"),
			OrganizationId: partnerOrg.Id(),
			Value:          cfg.RequireSecret("sharedToken"),
		}, pulumi.Provider(partner))
		return err
	})
}
```

{{% /choosable %}}
{{% choosable language csharp %}}

```csharp
using Pulumi;
using Mengi = MengiCloud.Pulumi.Mengi;

return await Deployment.RunAsync(() =>
{
    var config = new Config();

    // A second API key, of a user in another organization.
    var partner = new Mengi.Provider("partner", new()
    {
        ApiKey = config.RequireSecret("partnerApiKey"),
    });

    // The organization the second key manages, found by its slug. The lookup
    // runs with the second key too: the first key's user may not see that org.
    var partnerOrg = Mengi.GetOrganization.Invoke(
        new() { Slug = "partner-org" },
        new InvokeOptions { Provider = partner });

    new Mengi.Secret("shared-token", new()
    {
        Name = "SHARED_TOKEN",
        OrganizationId = partnerOrg.Apply(o => o.Id),
        Value = config.RequireSecret("sharedToken"),
    }, new CustomResourceOptions { Provider = partner });
});
```

{{% /choosable %}}
{{< /chooser >}}

```bash
pulumi config set --secret partnerApiKey <the-other-api-key>
pulumi config set --secret sharedToken <the-token>
```
