resource "kubernetes_deployment_v1" "connect" {
  metadata {
    name      = var.name
    namespace = var.namespace
    labels    = { app = var.name }
  }

  spec {
    replicas = var.replicas

    selector {
      match_labels = { app = var.name }
    }

    template {
      metadata {
        labels = { app = var.name }
      }

      spec {
        container {
          name  = "connect"
          image = var.image

          port {
            name           = "rest"
            container_port = 8083
          }

          env {
            name  = "BOOTSTRAP_SERVERS"
            value = var.kafka_brokers
          }

          env {
            name  = "GROUP_ID"
            value = var.group_id
          }

          env {
            name  = "CONFIG_STORAGE_TOPIC"
            value = var.config_storage_topic
          }

          env {
            name  = "OFFSET_STORAGE_TOPIC"
            value = var.offset_storage_topic
          }

          env {
            name  = "STATUS_STORAGE_TOPIC"
            value = var.status_storage_topic
          }

          env {
            name  = "CONFIG_STORAGE_REPLICATION_FACTOR"
            value = tostring(var.config_storage_replication_factor)
          }

          env {
            name  = "OFFSET_STORAGE_REPLICATION_FACTOR"
            value = tostring(var.offset_storage_replication_factor)
          }

          env {
            name  = "STATUS_STORAGE_REPLICATION_FACTOR"
            value = tostring(var.status_storage_replication_factor)
          }

          env {
            name  = "KEY_CONVERTER"
            value = var.key_converter
          }

          env {
            name  = "VALUE_CONVERTER"
            value = var.value_converter
          }

          liveness_probe {
            http_get {
              path = "/connectors"
              port = 8083
            }
            initial_delay_seconds = 30
            period_seconds        = 10
            timeout_seconds       = 5
          }

          readiness_probe {
            http_get {
              path = "/connectors"
              port = 8083
            }
            initial_delay_seconds = 20
            period_seconds        = 5
            timeout_seconds       = 5
          }
        }
      }
    }
  }
}

resource "kubernetes_service_v1" "connect" {
  metadata {
    name      = var.name
    namespace = var.namespace
  }

  spec {
    selector = { app = var.name }
    type     = "ClusterIP"

    port {
      name        = "rest"
      port        = 8083
      target_port = 8083
    }
  }
}
