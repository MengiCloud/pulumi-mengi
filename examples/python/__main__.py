"""A deployment that reads a password from a secret, and a database, on a
cluster found by ID.

The API key comes from MENGI_API_KEY, the API URL from MENGI_API_URL.
"""
import pulumi
import pulumi_mengi as mengi

config = pulumi.Config()

cluster = mengi.get_cluster_output(id=config.require("clusterId"))
organization = mengi.get_organization_output(id=config.require("organizationId"))

# Pulumi keeps the value in the state, encrypted, and reads it back on refresh.
password = mengi.Secret(
    "password",
    name=config.require("passwordName"),
    organization_id=organization.id,
    value=config.require_secret("password"),
)

# Sent when tokenVersion changes, never read back.
token = mengi.Secret(
    "token",
    name=config.require("tokenName"),
    organization_id=organization.id,
    value_wo=config.require_secret("token"),
    value_wo_version=config.require_int("tokenVersion"),
)

database = mengi.Database(
    "database",
    name=config.require("databaseName"),
    cluster_id=cluster.id,
    engine="postgresql",
    engine_version=config.require("databaseEngineVersion"),
    storage_size_gb=config.require_int("databaseStorage"),
)

# The API names the database's credential secrets; no naming rule here.
database_url_secret = database.credential_secrets.apply(lambda secrets: secrets.url)

web = mengi.Deployment(
    "web",
    name=config.require("deploymentName"),
    cluster_id=cluster.id,
    docker_image=config.require("image"),
    environment_variables=[
        mengi.DeploymentEnvironmentVariableArgs(name="LOG_LEVEL", value="info"),
        mengi.DeploymentEnvironmentVariableArgs(name="PASSWORD", secret_ref=password.key),
        mengi.DeploymentEnvironmentVariableArgs(name="TOKEN", secret_ref=token.key),
        mengi.DeploymentEnvironmentVariableArgs(name="DATABASE_URL", secret_ref=database_url_secret),
    ],
)

running = mengi.get_deployment_output(id=web.id)

pulumi.export("clusterName", cluster.name)
pulumi.export("organizationSlug", organization.slug)
pulumi.export("deploymentId", web.id)
pulumi.export("runningImage", running.docker_image)
pulumi.export("passwordId", password.id)
pulumi.export("tokenId", token.id)
pulumi.export("databaseId", database.id)
pulumi.export("databaseStatus", database.status)
pulumi.export("databaseCredentialUrlSecret", database_url_secret)
