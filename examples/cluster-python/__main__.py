"""A Hetzner cluster whose node settings and Kubernetes version come from the
stack's configuration.

The API key comes from MENGI_API_KEY, the API URL from MENGI_API_URL.
"""
import pulumi
import pulumi_mengi as mengi

config = pulumi.Config()
update_timeout = config.get("updateTimeout")

cluster = mengi.Cluster(
    "cluster",
    name=config.require("clusterName"),
    organization_id=config.require("organizationId"),
    cloud_provider="hetzner",
    region=config.get("region") or "nbg1",
    kubernetes_minor=config.get("kubernetesMinor"),
    server_type=config.get("serverType"),
    autoscaling_enabled=True,
    min_nodes=config.require_int("minNodes"),
    max_nodes=config.require_int("maxNodes"),
    maintenance_weekday=config.get_int("maintenanceWeekday"),
    # The waits take their limits from here: the custom_timeouts resource
    # option does not apply to them.
    timeouts=mengi.ClusterTimeoutsArgs(update=update_timeout) if update_timeout else None,
)

pulumi.export("clusterId", cluster.id)
pulumi.export("status", cluster.status)
pulumi.export("kubernetesVersion", cluster.kubernetes_version)
pulumi.export("endpoint", cluster.endpoint)
pulumi.export("kubeconfig", cluster.kubeconfig)
