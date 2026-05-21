locals {
  # Combine explicit databases + one per service, deduplicated.
  all_databases = toset(concat(var.databases, var.services))

  init_sql = join("\n", [
    for db in local.all_databases :
    "SELECT 'CREATE DATABASE ${db}' WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = '${db}')\\gexec"
  ])
}

resource "kubernetes_config_map_v1" "init_dbs" {
  metadata {
    name      = "${var.name}-init-dbs"
    namespace = var.namespace
  }

  data = {
    "init-dbs.sql" = local.init_sql
  }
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
          name  = "postgres"
          image = "postgres:16-alpine"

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

          volume_mount {
            name       = "init-dbs"
            mount_path = "/docker-entrypoint-initdb.d"
            read_only  = true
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

        volume {
          name = "init-dbs"
          config_map {
            name = kubernetes_config_map_v1.init_dbs.metadata[0].name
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
