---
title: Mengi Cloud
meta_desc: Use the Mengi Cloud provider for Pulumi to manage Mengi Cloud clusters, deployments, databases and secrets as code.
layout: package
---

The Mengi Cloud provider for Pulumi lets you manage [Mengi Cloud](https://mengi.cloud) resources as part of your Pulumi programs: Kubernetes clusters at the cloud provider of your choice, the container and Helm deployments that run on them, managed PostgreSQL and MySQL databases, and the secrets your deployments read.

## Installation

{{< chooser language "typescript,python,go,csharp,java,yaml,hcl" >}}
{{% choosable language typescript %}}

npm:

```bash
npm install @mengicloud/pulumi
```

Yarn:

```bash
yarn add @mengicloud/pulumi
```

pnpm:

```bash
pnpm add @mengicloud/pulumi
```

Bun:

```bash
bun add @mengicloud/pulumi
```

{{% /choosable %}}
{{% choosable language python %}}

pip:

Add `pulumi-mengi` to `requirements.txt`, then run:

```bash
pip install -r requirements.txt
```

uv:

```bash
uv add pulumi-mengi
```

Poetry:

```bash
poetry add pulumi-mengi
```

{{% /choosable %}}
{{% choosable language go %}}

```bash
go get github.com/MengiCloud/pulumi-mengi/sdk/go/mengi
```

{{% /choosable %}}
{{% choosable language csharp %}}

```bash
dotnet add package MengiCloud.Pulumi.Mengi
```

{{% /choosable %}}
{{% choosable language java %}}

No Java package is published. Generate the SDK into your project from the provider plugin:

```bash
pulumi plugin install resource mengi --server github://api.github.com/MengiCloud/pulumi-mengi
pulumi package add mengi
```

{{% /choosable %}}
{{% choosable language yaml %}}

```bash
pulumi plugin install resource mengi --server github://api.github.com/MengiCloud/pulumi-mengi
pulumi package add mengi
```

{{% /choosable %}}
{{% choosable language hcl %}}

Install the provider plugin from its GitHub releases, declare the provider in your program, then run `pulumi install`:

```bash
pulumi plugin install resource mengi 0.1.0 --server github://api.github.com/MengiCloud/pulumi-mengi
```

```hcl
terraform {
  required_providers {
    mengi = {
      source  = "pulumi/mengi"
      version = "0.1.0"
    }
  }
}
```

```bash
pulumi install
```

{{% /choosable %}}
{{< /chooser >}}

Pulumi downloads the provider plugin from the [pulumi-mengi releases](https://github.com/MengiCloud/pulumi-mengi/releases) on the first `pulumi preview` or `pulumi up`.

## Example Usage

### Run a container with a database

This program finds an existing cluster by its name, stores a token as a secret, creates a PostgreSQL database and runs a container that reads both.

{{< chooser language "typescript,python,go,csharp" >}}
{{% choosable language typescript %}}

```typescript
import * as pulumi from "@pulumi/pulumi";
import * as mengi from "@mengicloud/pulumi";

const config = new pulumi.Config();

// An existing cluster, found by its name.
const cluster = mengi.getClusterOutput({ name: "prod-eu" });

const apiToken = new mengi.Secret("api-token", {
    name: "API_TOKEN",
    organizationId: cluster.organizationId,
    value: config.requireSecret("apiToken"),
});

const database = new mengi.Database("db", {
    name: "web-db",
    clusterId: cluster.id,
    engine: "postgresql",
    engineVersion: "17",
});

const web = new mengi.Deployment("web", {
    name: "web",
    clusterId: cluster.id,
    dockerImage: "ghcr.io/example/web:1.4.2",
    containerPort: 8080,
    environmentVariables: [
        { name: "API_TOKEN", secretRef: apiToken.key },
        { name: "DATABASE_HOST", value: database.connectionHost },
    ],
});

export const url = web.endpointUrl;
```

{{% /choosable %}}
{{% choosable language python %}}

```python
import pulumi
import pulumi_mengi as mengi

config = pulumi.Config()

# An existing cluster, found by its name.
cluster = mengi.get_cluster_output(name="prod-eu")

api_token = mengi.Secret("api-token",
    name="API_TOKEN",
    organization_id=cluster.organization_id,
    value=config.require_secret("apiToken"))

database = mengi.Database("db",
    name="web-db",
    cluster_id=cluster.id,
    engine="postgresql",
    engine_version="17")

web = mengi.Deployment("web",
    name="web",
    cluster_id=cluster.id,
    docker_image="ghcr.io/example/web:1.4.2",
    container_port=8080,
    environment_variables=[
        {"name": "API_TOKEN", "secret_ref": api_token.key},
        {"name": "DATABASE_HOST", "value": database.connection_host},
    ])

pulumi.export("url", web.endpoint_url)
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

		// An existing cluster, found by its name.
		cluster := mengi.LookupClusterOutput(ctx, mengi.LookupClusterOutputArgs{
			Name: pulumi.String("prod-eu"),
		})

		apiToken, err := mengi.NewSecret(ctx, "api-token", &mengi.SecretArgs{
			Name:           pulumi.String("API_TOKEN"),
			OrganizationId: cluster.OrganizationId(),
			Value:          cfg.RequireSecret("apiToken"),
		})
		if err != nil {
			return err
		}

		database, err := mengi.NewDatabase(ctx, "db", &mengi.DatabaseArgs{
			Name:          pulumi.String("web-db"),
			ClusterId:     cluster.Id(),
			Engine:        pulumi.String("postgresql"),
			EngineVersion: pulumi.String("17"),
		})
		if err != nil {
			return err
		}

		web, err := mengi.NewDeployment(ctx, "web", &mengi.DeploymentArgs{
			Name:          pulumi.String("web"),
			ClusterId:     cluster.Id(),
			DockerImage:   pulumi.String("ghcr.io/example/web:1.4.2"),
			ContainerPort: pulumi.Int(8080),
			EnvironmentVariables: mengi.DeploymentEnvironmentVariableArray{
				&mengi.DeploymentEnvironmentVariableArgs{
					Name:      pulumi.String("API_TOKEN"),
					SecretRef: apiToken.Key,
				},
				&mengi.DeploymentEnvironmentVariableArgs{
					Name:  pulumi.String("DATABASE_HOST"),
					Value: database.ConnectionHost,
				},
			},
		})
		if err != nil {
			return err
		}

		ctx.Export("url", web.EndpointUrl)
		return nil
	})
}
```

{{% /choosable %}}
{{% choosable language csharp %}}

```csharp
using System.Collections.Generic;
using Pulumi;
using Mengi = MengiCloud.Pulumi.Mengi;

return await Deployment.RunAsync(() =>
{
    var config = new Config();

    // An existing cluster, found by its name.
    var cluster = Mengi.GetCluster.Invoke(new() { Name = "prod-eu" });

    var apiToken = new Mengi.Secret("api-token", new()
    {
        Name = "API_TOKEN",
        OrganizationId = cluster.Apply(c => c.OrganizationId),
        Value = config.RequireSecret("apiToken"),
    });

    var database = new Mengi.Database("db", new()
    {
        Name = "web-db",
        ClusterId = cluster.Apply(c => c.Id),
        Engine = "postgresql",
        EngineVersion = "17",
    });

    var web = new Mengi.Deployment("web", new()
    {
        Name = "web",
        ClusterId = cluster.Apply(c => c.Id),
        DockerImage = "ghcr.io/example/web:1.4.2",
        ContainerPort = 8080,
        EnvironmentVariables = new[]
        {
            new Mengi.Inputs.DeploymentEnvironmentVariableArgs { Name = "API_TOKEN", SecretRef = apiToken.Key },
            new Mengi.Inputs.DeploymentEnvironmentVariableArgs { Name = "DATABASE_HOST", Value = database.ConnectionHost },
        },
    });

    return new Dictionary<string, object?>
    {
        ["url"] = web.EndpointUrl,
    };
});
```

{{% /choosable %}}
{{< /chooser >}}

Set the API key and the token before you run `pulumi up`:

```bash
pulumi config set --secret mengi:apiKey <your-api-key>
pulumi config set --secret apiToken <the-token>
```

### Create a cluster

This program creates a cluster at Hetzner in Nuremberg whose worker nodes scale between one and three with the load.

{{< chooser language "typescript,python,go,csharp" >}}
{{% choosable language typescript %}}

```typescript
import * as mengi from "@mengicloud/pulumi";

const cluster = new mengi.Cluster("prod", {
    name: "prod-eu",
    cloudProvider: "hetzner",
    region: "nbg1",
    autoscalingEnabled: true,
    minNodes: 1,
    maxNodes: 3,
});

export const clusterId = cluster.id;
export const kubeconfig = cluster.kubeconfig;
```

{{% /choosable %}}
{{% choosable language python %}}

```python
import pulumi
import pulumi_mengi as mengi

cluster = mengi.Cluster("prod",
    name="prod-eu",
    cloud_provider="hetzner",
    region="nbg1",
    autoscaling_enabled=True,
    min_nodes=1,
    max_nodes=3)

pulumi.export("clusterId", cluster.id)
pulumi.export("kubeconfig", cluster.kubeconfig)
```

{{% /choosable %}}
{{% choosable language go %}}

```go
package main

import (
	"github.com/MengiCloud/pulumi-mengi/sdk/go/mengi"
	"github.com/pulumi/pulumi/sdk/v3/go/pulumi"
)

func main() {
	pulumi.Run(func(ctx *pulumi.Context) error {
		cluster, err := mengi.NewCluster(ctx, "prod", &mengi.ClusterArgs{
			Name:               pulumi.String("prod-eu"),
			CloudProvider:      pulumi.String("hetzner"),
			Region:             pulumi.String("nbg1"),
			AutoscalingEnabled: pulumi.Bool(true),
			MinNodes:           pulumi.Int(1),
			MaxNodes:           pulumi.Int(3),
		})
		if err != nil {
			return err
		}

		ctx.Export("clusterId", cluster.ID())
		ctx.Export("kubeconfig", cluster.Kubeconfig)
		return nil
	})
}
```

{{% /choosable %}}
{{% choosable language csharp %}}

```csharp
using System.Collections.Generic;
using Pulumi;
using Mengi = MengiCloud.Pulumi.Mengi;

return await Deployment.RunAsync(() =>
{
    var cluster = new Mengi.Cluster("prod", new()
    {
        Name = "prod-eu",
        CloudProvider = "hetzner",
        Region = "nbg1",
        AutoscalingEnabled = true,
        MinNodes = 1,
        MaxNodes = 3,
    });

    return new Dictionary<string, object?>
    {
        ["clusterId"] = cluster.Id,
        ["kubeconfig"] = cluster.Kubeconfig,
    };
});
```

{{% /choosable %}}
{{< /chooser >}}

Each resource's page in the API docs has more examples.

## Configuration

- `apiKey` (Required, Secret): The API key the provider authenticates with. Create one in Mengi Cloud under Settings, API Keys. May also be set with the `MENGI_API_KEY` environment variable; `apiKey` takes precedence when both are set.
- `apiUrl` (Optional): The base URL of the Mengi Cloud API, ending in `/api/v1`. It must use `https`, except for an API on the same machine (`localhost` or a loopback address). May also be set with the `MENGI_API_URL` environment variable. Defaults to `https://api.mengi.cloud/api/v1`.

[Installation & Configuration](https://www.pulumi.com/registry/packages/mengi/installation-configuration/) shows the ways to give the provider its API key, and how to use several API keys in one program.
