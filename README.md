# Pulumi provider for Mengi Cloud

Manage Mengi Cloud resources (deployments, secrets and more) as code with
Pulumi, in TypeScript, Python, Go or C#.

The provider is built from the
[Terraform provider for Mengi Cloud](https://github.com/MengiCloud/terraform-provider-mengi),
so both offer the same resources with the same behaviour. Licensed under the
Mozilla Public License 2.0.

> No release is published yet. The package names below are the ones the
> first release will use.

## Install

| Language | Package | Command |
| --- | --- | --- |
| TypeScript, JavaScript | `@mengicloud/pulumi` | `npm install @mengicloud/pulumi` |
| Python | `pulumi-mengi` | `pip install pulumi-mengi` |
| Go | `github.com/MengiCloud/pulumi-mengi/sdk/go/mengi` | `go get github.com/MengiCloud/pulumi-mengi/sdk/go/mengi` |
| C#, .NET | `MengiCloud.Pulumi.Mengi` | `dotnet add package MengiCloud.Pulumi.Mengi` |

Pulumi downloads the matching provider plugin from this repository's releases
on the first `pulumi preview` or `pulumi up`.

## Configure

Create an API key in Mengi Cloud under Settings, API Keys, and give it to the
provider in one of two ways:

```sh
export MENGI_API_KEY=...                       # read by the provider, never stored
pulumi config set --secret mengi:apiKey ...    # stored in the stack, encrypted
```

`mengi:apiUrl` (or `MENGI_API_URL`) points the provider at another API URL; it
defaults to `https://api.mengi.cloud/api/v1`.

## Use

```typescript
import * as pulumi from "@pulumi/pulumi";
import * as mengi from "@mengicloud/pulumi";

const config = new pulumi.Config();
const cluster = mengi.getClusterOutput({ name: "prod-eu" });

const password = new mengi.Secret("db-password", {
    name: "DB_PASSWORD",
    organizationId: cluster.organizationId,
    value: config.requireSecret("dbPassword"),
});

new mengi.Deployment("web", {
    name: "web",
    clusterId: cluster.id,
    dockerImage: "ghcr.io/example/web:1.4.2",
    environmentVariables: [{ name: "DB_PASSWORD", secretRef: password.key }],
});
```

```python
import pulumi
import pulumi_mengi as mengi

config = pulumi.Config()
cluster = mengi.get_cluster_output(name="prod-eu")

password = mengi.Secret("db-password",
    name="DB_PASSWORD",
    organization_id=cluster.organization_id,
    value=config.require_secret("dbPassword"))

mengi.Deployment("web",
    name="web",
    cluster_id=cluster.id,
    docker_image="ghcr.io/example/web:1.4.2",
    environment_variables=[mengi.DeploymentEnvironmentVariableArgs(
        name="DB_PASSWORD", secret_ref=password.key)])
```

`examples/` holds complete programs. A few things to know:

- `pulumi preview` compares your program with the state only. Run
  `pulumi preview --refresh` to also see changes made outside Pulumi, for
  example in the Mengi Cloud console.
- A secret's `value` is kept in the state, encrypted, and read back on
  refresh. `valueWo` is sent to the API and never read back: Pulumi cannot see
  a change to it, so raise `valueWoVersion` to send a new value.
- Creating a deployment waits until it runs. If it fails, the provider
  deletes it again and reports why. If that delete fails too, the error says
  so and the stack keeps nothing of the deployment: find it in Mengi Cloud and
  import or delete it before running `pulumi up` again.
- A cluster's `timeouts` input sets how long a create, an update and a delete
  wait; the `customTimeouts` resource option does not apply to them. A change
  of a cluster that fails or runs out of time stays in the next preview, and
  the next `pulumi up` tries it again. A cluster that fails to create is
  deleted as a deployment is; if that delete fails too, the stack keeps
  nothing of it: find it in Mengi Cloud by its name and import or delete
  it. A change that replaces a cluster deletes the old one first,
  as the new one takes its name.
- Resources import by ID: `pulumi import mengi:index/deployment:Deployment web <id>`,
  and `<organization_id>/<NAME>` for a secret.

## Development

Needs Go 1.26, Node.js, Python 3.10 or later with the tools in
`scripts/python-tools.txt` (`pip install -r scripts/python-tools.txt`) and
the Pulumi CLI; the .NET SDK to build the C# package.

```sh
make generate      # provider/cmd/pulumi-resource-mengi/schema.json and sdk/ from the Terraform provider
make build         # bin/pulumi-resource-mengi and the packages in dist/
make test          # unit tests
```

`provider/go.mod` pins the Terraform provider. `make bump-tf-provider
REF=<commit or tag>` pins another one and regenerates; a change in its API
then shows as a diff in `schema.json` and `sdk/`, and a change the bridge
cannot follow fails the build.

The lifecycle tests in `examples/` run the TypeScript and Python programs
against a local, offline Mengi Cloud stack, which the Terraform provider's
`scripts/acc-stack.sh` starts:

```sh
make provider build_nodejs build_python
<terraform-provider-mengi>/scripts/acc-stack.sh up <mengicloud checkout>
make testacc ACC_ENV=<terraform-provider-mengi>/.acc/env
<terraform-provider-mengi>/scripts/acc-stack.sh down
```

Releases are made by the Release workflow; [RELEASING.md](RELEASING.md) says how.
