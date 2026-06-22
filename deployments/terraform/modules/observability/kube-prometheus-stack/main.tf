resource "helm_release" "this" {
  name             = var.release_name
  namespace        = var.namespace
  create_namespace = false

  repository = "https://prometheus-community.github.io/helm-charts"
  chart      = "kube-prometheus-stack"
  version    = var.chart_version

  # Bundles the Prometheus Operator + Prometheus + Grafana + Alertmanager.
  values = [
    yamlencode({
      prometheus = {
        prometheusSpec = {
          # Discover PodMonitors/ServiceMonitors in ALL namespaces regardless of
          # the Helm release label, so the chart-emitted PodMonitor (app=<svc>)
          # in the develop namespace is scraped.
          podMonitorSelectorNilUsesHelmValues     = false
          serviceMonitorSelectorNilUsesHelmValues = false
          ruleSelectorNilUsesHelmValues           = false
        }
      }
      grafana = {
        # Frictionless develop access; harden for cloud.
        adminPassword = var.grafana_admin_password
        additionalDataSources = [
          {
            name   = "Jaeger"
            type   = "jaeger"
            uid    = "jaeger"
            url    = "http://${var.jaeger_query_service}:16686"
            access = "proxy"
          },
          {
            name   = "Loki"
            type   = "loki"
            uid    = "loki"
            url    = "http://${var.loki_service}:3100"
            access = "proxy"
          },
        ]
      }
    }),
  ]
}
