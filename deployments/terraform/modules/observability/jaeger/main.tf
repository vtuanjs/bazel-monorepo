resource "helm_release" "this" {
  name             = var.release_name
  namespace        = var.namespace
  create_namespace = false

  repository = "https://jaegertracing.github.io/helm-charts"
  chart      = "jaeger"
  version    = var.chart_version

  # All-in-one, in-memory backend — suitable for develop only (no persistence).
  # Receives OTLP from services on :4317 via the <release>-collector service,
  # which is what apps point OTLP_ENDPOINT at.
  values = [
    yamlencode({
      provisionDataStore = {
        cassandra     = false
        elasticsearch = false
      }
      storage   = { type = "memory" }
      agent     = { enabled = false }
      collector = { enabled = false }
      query     = { enabled = false }
      allInOne = {
        enabled = true
        extraEnv = [
          { name = "COLLECTOR_OTLP_ENABLED", value = "true" },
        ]
      }
    }),
  ]
}
