import * as pulumi from "@pulumi/pulumi";
import * as mengi from "@mengicloud/pulumi";

// A deployment that reads a password from a secret, and a database, on a
// cluster found by ID.
// The API key comes from MENGI_API_KEY, the API URL from MENGI_API_URL.
const config = new pulumi.Config();

const cluster = mengi.getClusterOutput({ id: config.require("clusterId") });
const organization = mengi.getOrganizationOutput({ id: config.require("organizationId") });

// Pulumi keeps the value in the state, encrypted, and reads it back on refresh.
const password = new mengi.Secret("password", {
    name: config.require("passwordName"),
    organizationId: organization.id,
    value: config.requireSecret("password"),
});

// Sent when tokenVersion changes, never read back.
const token = new mengi.Secret("token", {
    name: config.require("tokenName"),
    organizationId: organization.id,
    valueWo: config.requireSecret("token"),
    valueWoVersion: config.requireNumber("tokenVersion"),
});

const web = new mengi.Deployment("web", {
    name: config.require("deploymentName"),
    clusterId: cluster.id,
    dockerImage: config.require("image"),
    environmentVariables: [
        { name: "LOG_LEVEL", value: "info" },
        { name: "PASSWORD", secretRef: password.key },
        { name: "TOKEN", secretRef: token.key },
    ],
});

const running = mengi.getDeploymentOutput({ id: web.id });

const database = new mengi.Database("database", {
    name: config.require("databaseName"),
    clusterId: cluster.id,
    engine: "postgresql",
    engineVersion: config.require("databaseEngineVersion"),
    storageSizeGb: config.requireNumber("databaseStorage"),
});

export const clusterName = cluster.name;
export const organizationSlug = organization.slug;
export const deploymentId = web.id;
export const runningImage = running.dockerImage;
export const passwordId = password.id;
export const tokenId = token.id;
export const databaseId = database.id;
export const databaseStatus = database.status;
