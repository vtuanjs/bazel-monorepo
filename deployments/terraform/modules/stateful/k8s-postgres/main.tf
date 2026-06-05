locals {
  # Combine explicit databases + one per service, deduplicated.
  all_databases = toset(concat(var.databases, var.services))

  init_script = join("\n", concat(
    [
      "docker-entrypoint.sh postgres &",
      "PG_PID=$!",
      "until pg_isready -U ${var.db_user}; do sleep 1; done",
    ],
    [for db in local.all_databases : "psql -U ${var.db_user} -c \"CREATE DATABASE \\\"${db}\\\"\" 2>/dev/null || true"],
    ["wait $PG_PID"]
  ))
}

resource "kubernetes_secret_v1" "postgres" {
  metadata {
    name      = "${var.name}-credentials"
    namespace = var.namespace
  }

  data = {
    POSTGRES_DB       = var.db_name
    POSTGRES_USER     = var.db_user
    POSTGRES_PASSWORD = var.db_password
  }
}

resource "kubernetes_secret_v1" "service_db_credentials" {
  for_each = toset(var.services)

  metadata {
    name      = "${each.key}-db-credentials"
    namespace = var.namespace
  }

  data = {
    DATABASE_URL = "postgresql://${var.db_user}:${var.db_password}@${var.name}.${var.namespace}.svc.cluster.local:5432/${each.key}"
  }
}

resource "kubernetes_stateful_set_v1" "postgres" {
  metadata {
    name      = var.name
    namespace = var.namespace
    labels    = { app = var.name }
  }

  spec {
    service_name = var.name
    replicas     = 1

    selector {
      match_labels = { app = var.name }
    }

    template {
      metadata {
        labels = { app = var.name }
      }

      spec {
        container {
          name    = "postgres"
          image   = "postgres:16-alpine"
          command = ["sh", "-c"]
          args    = [local.init_script]

          port {
            container_port = 5432
          }

          env_from {
            secret_ref {
              name = kubernetes_secret_v1.postgres.metadata[0].name
            }
          }

          volume_mount {
            name       = "data"
            mount_path = "/var/lib/postgresql/data"
            sub_path   = "pgdata"
          }

          liveness_probe {
            exec {
              command = ["pg_isready", "-U", var.db_user]
            }
            initial_delay_seconds = 15
            period_seconds        = 10
          }

          readiness_probe {
            exec {
              command = ["pg_isready", "-U", var.db_user]
            }
            initial_delay_seconds = 5
            period_seconds        = 5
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

resource "kubernetes_service_v1" "postgres" {
  metadata {
    name      = var.name
    namespace = var.namespace
  }

  spec {
    selector = { app = var.name }
    type     = "ClusterIP"

    port {
      port        = 5432
      target_port = 5432
    }
  }
}
