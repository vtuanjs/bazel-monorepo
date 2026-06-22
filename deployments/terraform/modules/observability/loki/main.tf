resource "helm_release" "this" {
  name             = var.release_name
  namespace        = var.namespace
  create_namespace = false

  repository = "https://grafana.github.io/helm-charts"
  chart      = "loki"
  version    = var.chart_version

  values = [
    yamlencode({
      deploymentMode = "SingleBinary"
      loki = {
        auth_enabled = false
        commonConfig = {
          replication_factor = 1
        }
        storage = {
          type = "filesystem"
        }
        schemaConfig = {
          configs = [{
            from         = "2024-01-01"
            store        = "tsdb"
            object_store = "filesystem"
            schema       = "v13"
            index = {
              prefix = "index_"
              period = "24h"
            }
          }]
        }
        limits_config = {
          allow_structured_metadata = true
          volume_enabled            = true
          retention_period          = "168h"
        }
      }
      singleBinary = {
        replicas = 1
      }
      read         = { replicas = 0 }
      write        = { replicas = 0 }
      backend      = { replicas = 0 }
      gateway      = { enabled = false }
      chunksCache  = { enabled = false }
      resultsCache = { enabled = false }
    }),
  ]
}
