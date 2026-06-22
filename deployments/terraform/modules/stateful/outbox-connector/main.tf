locals {
  connectors = { for c in var.connectors : c.service_name => c }

  configs = { for name, c in local.connectors : name => merge({
    "connector.class"   = "io.debezium.connector.postgresql.PostgresConnector"
    "database.hostname" = c.database_hostname
    "database.port"     = c.database_port
    "database.user"     = c.database_user
    "database.password" = c.database_password
    "database.dbname"   = c.database_name
    "database.sslmode"  = "disable"

    "topic.prefix"                = "${name}-outbox"
    "tasks.max"                   = "1"
    "plugin.name"                 = "pgoutput"
    "slot.name"                   = "${name}_outbox_slot"
    "slot.drop.on.stop"           = "false"
    "publication.name"            = "${name}_outbox_pub"
    "publication.autocreate.mode" = "disabled"

    "snapshot.mode"          = "never"
    "heartbeat.interval.ms"  = "20000"
    "heartbeat.action.query" = "INSERT INTO public.debezium_heartbeat (id, updated_at) VALUES (1, now()) ON CONFLICT (id) DO UPDATE SET updated_at = EXCLUDED.updated_at;"

    "table.include.list"   = c.tables
    "tombstones.on.delete" = "false"

    "transforms"                                          = "outbox"
    "transforms.outbox.type"                              = "io.debezium.transforms.outbox.EventRouter"
    "transforms.outbox.table.field.event.id"              = "id"
    "transforms.outbox.table.field.event.key"             = "aggregate_id"
    "transforms.outbox.table.field.event.type"            = "event_type"
    "transforms.outbox.table.field.event.timestamp"       = "created_at"
    "transforms.outbox.table.field.event.payload"         = "payload"
    "transforms.outbox.route.by.field"                    = "aggregate_type"
    "transforms.outbox.route.topic.replacement"           = "$${routedByValue}"
    "transforms.outbox.table.expand.json.payload"         = "false"
    "transforms.outbox.table.fields.additional.placement" = "event_type:header,header_user_id:header:x-user-id,header_jti:header:x-jti,header_request_id:header:x-request-id,header_org_id:header:x-org-id,header_role:header:x-role,header_org_code:header:x-org-code,header_org_roles:header:x-org-roles"

    "topic.creation.default.replication.factor" = var.replication_factor
    "topic.creation.default.partitions"         = var.topic_partitions
    "topic.creation.default.cleanup.policy"     = "delete"
    "key.converter"                             = "org.apache.kafka.connect.storage.StringConverter"
    "value.converter"                           = "org.apache.kafka.connect.storage.StringConverter"
  }, c.extra_config) }
}

resource "kubernetes_job_v1" "register" {
  for_each = local.configs

  metadata {
    name      = "${each.key}-outbox-connector-register"
    namespace = var.namespace
  }

  spec {
    backoff_limit = 5

    template {
      metadata {
        labels = { app = "${each.key}-outbox-connector" }
      }

      spec {
        restart_policy = "OnFailure"

        container {
          name  = "register"
          image = "curlimages/curl:8.11.0"

          command = [
            "sh", "-c",
            <<-EOT
              until curl -sf ${var.connect_url}/connectors; do
                echo "waiting for Connect..."
                sleep 5
              done
              curl -sf -X PUT \
                -H "Content-Type: application/json" \
                -d '${jsonencode(each.value)}' \
                ${var.connect_url}/connectors/${each.key}-outbox-connector/config
            EOT
          ]
        }
      }
    }
  }

  wait_for_completion = true

  timeouts {
    create = "5m"
  }
}
