variable "name" {
  type        = string
  description = "StatefulSet name."
  default     = "kafka"
}

variable "namespace" {
  type        = string
  description = "Kubernetes namespace."
}

variable "storage_class" {
  type        = string
  description = "StorageClass name for the PVC."
  default     = "standard"
}

variable "storage_size" {
  type        = string
  description = "PVC storage request (e.g. 1Gi)."
  default     = "1Gi"
}

variable "image" {
  type        = string
  description = "Kafka container image."
  default     = "apache/kafka:3.8.0"
}

variable "replicas" {
  type        = number
  description = "Number of Kafka broker instances. 1 = single combined broker/controller, >1 = multi-broker cluster."
  default     = 1
}
