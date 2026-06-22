locals {
  # Build controller quorum voters: "0@kafka-0.kafka.ns:9001,1@kafka-1.kafka.ns:9001,..."
  quorum_voters = join(",", [
    for i in range(var.replicas) : "${i}@${var.name}-${i}.${var.name}.${var.namespace}.svc.cluster.local:9001"
  ])

  # Init script that derives node ID and advertised listener from pod ordinal.
  start_script = join("\n", [
    "#!/bin/sh",
    "set -e",
    "ORDINAL=$(echo $HOSTNAME | rev | cut -d'-' -f1 | rev)",
    "export KAFKA_NODE_ID=$ORDINAL",
    "export KAFKA_ADVERTISED_LISTENERS=\"PLAINTEXT://${var.name}-$ORDINAL.${var.name}.${var.namespace}.svc.cluster.local:9092\"",
    "exec /etc/kafka/docker/run",
  ])
}

resource "kubernetes_config_map_v1" "kafka_scripts" {
  metadata {
    name      = "${var.name}-scripts"
    namespace = var.namespace
  }

  data = {
    "start.sh" = local.start_script
  }
}

resource "kubernetes_stateful_set_v1" "kafka" {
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
          name    = "kafka"
          image   = var.image
          command = ["sh", "/scripts/start.sh"]

          port {
            name           = "plaintext"
            container_port = 9092
          }

          port {
            name           = "controller"
            container_port = 9001
          }

          env {
            name  = "KAFKA_PROCESS_ROLES"
            value = "broker,controller"
          }

          env {
            name  = "CLUSTER_ID"
            value = "5L6g3nShT-eMCtK--X86sw"
          }

          env {
            name  = "KAFKA_LOG_DIRS"
            value = "/var/lib/kafka/data"
          }

          env {
            name  = "KAFKA_LISTENERS"
            value = "PLAINTEXT://0.0.0.0:9092,CONTROLLER://0.0.0.0:9001"
          }

          env {
            name  = "KAFKA_LISTENER_SECURITY_PROTOCOL_MAP"
            value = "CONTROLLER:PLAINTEXT,PLAINTEXT:PLAINTEXT"
          }

          env {
            name  = "KAFKA_CONTROLLER_LISTENER_NAMES"
            value = "CONTROLLER"
          }

          env {
            name  = "KAFKA_CONTROLLER_QUORUM_VOTERS"
            value = local.quorum_voters
          }

          env {
            name  = "KAFKA_INTER_BROKER_LISTENER_NAME"
            value = "PLAINTEXT"
          }

          env {
            name  = "KAFKA_OFFSETS_TOPIC_REPLICATION_FACTOR"
            value = tostring(min(var.replicas, 3))
          }

          env {
            name  = "KAFKA_TRANSACTION_STATE_LOG_REPLICATION_FACTOR"
            value = tostring(min(var.replicas, 3))
          }

          env {
            name  = "KAFKA_TRANSACTION_STATE_LOG_MIN_ISR"
            value = tostring(min(var.replicas, 2))
          }

          env {
            name  = "KAFKA_GROUP_INITIAL_REBALANCE_DELAY_MS"
            value = "0"
          }

          env {
            name  = "KAFKA_AUTO_CREATE_TOPICS_ENABLE"
            value = "true"
          }

          volume_mount {
            name       = "data"
            mount_path = "/var/lib/kafka/data"
          }

          volume_mount {
            name       = "scripts"
            mount_path = "/scripts"
            read_only  = true
          }

          liveness_probe {
            exec {
              command = ["/opt/kafka/bin/kafka-broker-api-versions.sh", "--bootstrap-server", "localhost:9092"]
            }
            initial_delay_seconds = 30
            period_seconds        = 10
            timeout_seconds       = 5
          }

          readiness_probe {
            exec {
              command = ["/opt/kafka/bin/kafka-broker-api-versions.sh", "--bootstrap-server", "localhost:9092"]
            }
            initial_delay_seconds = 20
            period_seconds        = 5
            timeout_seconds       = 5
          }
        }

        volume {
          name = "scripts"
          config_map {
            name         = kubernetes_config_map_v1.kafka_scripts.metadata[0].name
            default_mode = "0755"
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

resource "kubernetes_service_v1" "kafka" {
  metadata {
    name      = var.name
    namespace = var.namespace
  }

  spec {
    selector = { app = var.name }
    type     = "ClusterIP"

    port {
      name        = "plaintext"
      port        = 9092
      target_port = 9092
    }
  }
}

resource "kubernetes_service_v1" "kafka_headless" {
  metadata {
    name      = "${var.name}-headless"
    namespace = var.namespace
  }

  spec {
    selector   = { app = var.name }
    type       = "ClusterIP"
    cluster_ip = "None"

    port {
      name        = "plaintext"
      port        = 9092
      target_port = 9092
    }
  }
}
