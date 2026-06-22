variable "name" {
  type        = string
  description = "StatefulSet name."
  default     = "redis"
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
  description = "Redis container image."
  default     = "redis:7-alpine"
}

variable "replicas" {
  type        = number
  description = "Number of Redis instances. 1 = standalone, >1 = master + (N-1) replicas."
  default     = 1
}
