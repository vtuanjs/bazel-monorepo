variable "name" {
  type        = string
  description = "Deployment name."
  default     = "kafka-connect"
}

variable "namespace" {
  type        = string
  description = "Kubernetes namespace."
}

variable "image" {
  type        = string
  description = "Kafka Connect container image."
  default     = "debezium/connect:2.7.0.Final"
}

variable "replicas" {
  type        = number
  description = "Number of Connect worker instances."
  default     = 1
}

variable "kafka_brokers" {
  type        = string
  description = "Kafka bootstrap servers (e.g. kafka.develop.svc.cluster.local:9092)."
}

variable "group_id" {
  type        = string
  description = "Connect cluster group ID."
  default     = "connect-cluster"
}

variable "config_storage_topic" {
  type        = string
  description = "Topic for connector config storage."
  default     = "connect_configs"
}

variable "offset_storage_topic" {
  type        = string
  description = "Topic for connector offset storage."
  default     = "connect_offsets"
}

variable "status_storage_topic" {
  type        = string
  description = "Topic for connector status storage."
  default     = "connect_status"
}

variable "config_storage_replication_factor" {
  type        = number
  description = "Replication factor for config storage topic."
  default     = 1
}

variable "offset_storage_replication_factor" {
  type        = number
  description = "Replication factor for offset storage topic."
  default     = 1
}

variable "status_storage_replication_factor" {
  type        = number
  description = "Replication factor for status storage topic."
  default     = 1
}

variable "key_converter" {
  type        = string
  description = "Default key converter class."
  default     = "org.apache.kafka.connect.storage.StringConverter"
}

variable "value_converter" {
  type        = string
  description = "Default value converter class."
  default     = "org.apache.kafka.connect.storage.StringConverter"
}
