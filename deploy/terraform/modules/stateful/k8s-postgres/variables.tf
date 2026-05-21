variable "name" {
  type        = string
  description = "StatefulSet name."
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

variable "db_name" {
  type        = string
  description = "Initial database name."
}

variable "db_user" {
  type        = string
  description = "Postgres superuser name."
  default     = "postgres"
}

variable "db_password" {
  type        = string
  description = "Postgres superuser password."
  sensitive   = true
}

variable "services" {
  type        = list(string)
  description = "Service names that need a DATABASE_URL secret pointing at this postgres instance."
  default     = []
}

variable "databases" {
  type        = list(string)
  description = "Extra databases to create on first start (idempotent). Each service in var.services also gets its own database."
  default     = []
}
