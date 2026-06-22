resource "helm_release" "this" {
  name             = var.release_name
  namespace        = var.namespace
  create_namespace = false

  repository = "https://jaegertracing.github.io/helm-charts"
  chart      = "jaeger"
  version    = var.chart_version

  values = [
    yamlencode({
      provisionDataStore = {
        cassandra     = false
        elasticsearch = false
      }
      storage   = { type = "badger" }
      agent     = { enabled = false }
      collector = { enabled = false }
      query     = { enabled = false }
      allInOne = {
        enabled = true
        extraEnv = [
          { name = "COLLECTOR_OTLP_ENABLED", value = "true" },
          { name = "SPAN_STORAGE_TYPE", value = "badger" },
          { name = "BADGER_EPHEMERAL", value = "false" },
          { name = "BADGER_DIRECTORY_VALUE", value = "/badger/data" },
          { name = "BADGER_DIRECTORY_KEY", value = "/badger/key" },
        ]
        persistence = {
          enabled      = true
          storageClass = ""
          accessMode   = "ReadWriteOnce"
          size         = "1Gi"
        }
      }
    }),
  ]
}
