variable "connectors" {
  type = list(object({
    service_name      = string
    database_name     = string
    database_hostname = string
    database_port     = optional(string, "5432")
    database_user     = optional(string, "postgres")
    database_password = string
    tables            = optional(string, "public.outbox_events,public.debezium_heartbeat")
    extra_config      = optional(map(string), {})
  }))
  description = "List of outbox connectors to register. Each entry creates a Debezium connector for one service."
}

variable "namespace" {
  type        = string
  description = "Kubernetes namespace."
}

variable "connect_url" {
  type        = string
  description = "Kafka Connect REST API URL (e.g. http://kafka-connect.develop.svc.cluster.local:8083)."
}

variable "topic_partitions" {
  type        = string
  default     = "10"
  description = "Number of partitions for auto-created topics."
}

variable "replication_factor" {
  type        = string
  default     = "1"
  description = "Replication factor for auto-created topics."
}
