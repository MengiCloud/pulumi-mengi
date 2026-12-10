import * as pulumi from "@pulumi/pulumi";
import * as mengi from "@mengicloud/pulumi";

// A Hetzner cluster whose node settings and Kubernetes version come from the
// stack's configuration. The API key comes from MENGI_API_KEY, the API URL
// from MENGI_API_URL.
const config = new pulumi.Config();
const updateTimeout = config.get("updateTimeout");

const cluster = new mengi.Cluster("cluster", {
    name: config.require("clusterName"),
    organizationId: config.require("organizationId"),
    cloudProvider: "hetzner",
    region: config.get("region") ?? "nbg1",
    kubernetesMinor: config.get("kubernetesMinor"),
    serverType: config.get("serverType"),
    autoscalingEnabled: true,
    minNodes: config.requireNumber("minNodes"),
    maxNodes: config.requireNumber("maxNodes"),
    maintenanceWeekday: config.getNumber("maintenanceWeekday"),
    // The waits take their limits from here: the customTimeouts resource
    // option does not apply to them.
    timeouts: updateTimeout ? { update: updateTimeout } : undefined,
});

export const clusterId = cluster.id;
export const status = cluster.status;
export const kubernetesVersion = cluster.kubernetesVersion;
export const endpoint = cluster.endpoint;
export const kubeconfig = cluster.kubeconfig;
