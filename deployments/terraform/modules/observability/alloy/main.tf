resource "helm_release" "this" {
  name             = var.release_name
  namespace        = var.namespace
  create_namespace = false

  repository = "https://grafana.github.io/helm-charts"
  chart      = "alloy"
  version    = var.chart_version

  values = [
    yamlencode({
      alloy = {
        configMap = {
          content = var.alloy_config
        }
      }
    }),
  ]
}
