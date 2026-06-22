locals {
  is_replicated = var.replicas > 1

  start_script = join("\n", [
    "#!/bin/sh",
    "set -e",
    "ORDINAL=$(echo $HOSTNAME | rev | cut -d'-' -f1 | rev)",
    "if [ \"$ORDINAL\" = \"0\" ]; then",
    "  exec redis-server --appendonly yes",
    "else",
    "  exec redis-server --appendonly yes --replicaof ${var.name}-0.${var.name}.${var.namespace}.svc.cluster.local 6379",
    "fi",
  ])
}

resource "kubernetes_config_map_v1" "redis_scripts" {
  count = local.is_replicated ? 1 : 0

  metadata {
    name      = "${var.name}-scripts"
    namespace = var.namespace
  }

  data = {
    "start.sh" = local.start_script
  }
}

resource "kubernetes_stateful_set_v1" "redis" {
  metadata {
    name      = var.name
    namespace = var.namespace
    labels    = { app = var.name }
  }

  spec {
    service_name = var.name
    replicas     = var.replicas

    selector {
      match_labels = { app = var.name }
    }

    template {
      metadata {
        labels = { app = var.name }
      }

      spec {
        container {
          name    = "redis"
          image   = var.image
          command = local.is_replicated ? ["sh", "/scripts/start.sh"] : ["redis-server", "--appendonly", "yes"]

          port {
            container_port = 6379
          }

          volume_mount {
            name       = "data"
            mount_path = "/data"
          }

          dynamic "volume_mount" {
            for_each = local.is_replicated ? [1] : []
            content {
              name       = "scripts"
              mount_path = "/scripts"
              read_only  = true
            }
          }

          liveness_probe {
            exec {
              command = ["redis-cli", "ping"]
            }
            initial_delay_seconds = 10
            period_seconds        = 10
          }

          readiness_probe {
            exec {
              command = ["redis-cli", "ping"]
            }
            initial_delay_seconds = 5
            period_seconds        = 5
          }
        }

        dynamic "volume" {
          for_each = local.is_replicated ? [1] : []
          content {
            name = "scripts"
            config_map {
              name         = kubernetes_config_map_v1.redis_scripts[0].metadata[0].name
              default_mode = "0755"
            }
          }
        }
      }
    }

    volume_claim_template {
      metadata {
        name = "data"
      }

      spec {
        access_modes       = ["ReadWriteOnce"]
        storage_class_name = var.storage_class

        resources {
          requests = {
            storage = var.storage_size
          }
        }
      }
    }
  }
}

resource "kubernetes_service_v1" "redis" {
  metadata {
    name      = var.name
    namespace = var.namespace
  }

  spec {
    selector = { app = var.name }
    type     = "ClusterIP"

    port {
      port        = 6379
      target_port = 6379
    }
  }
}

resource "kubernetes_service_v1" "redis_headless" {
  metadata {
    name      = "${var.name}-headless"
    namespace = var.namespace
  }

  spec {
    selector   = { app = var.name }
    type       = "ClusterIP"
    cluster_ip = "None"

    port {
      port        = 6379
      target_port = 6379
    }
  }
}
