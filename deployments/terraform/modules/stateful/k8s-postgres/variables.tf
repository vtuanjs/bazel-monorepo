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

variable "db" {
  type        = list(string)
  description = "Service names that need a DATABASE_URL secret pointing at this postgres instance."
  default     = []
}

variable "databases" {
  type        = list(string)
  description = "Extra databases to create on startup (idempotent). Each service in var.db also gets its own database."
  default     = []
}

variable "image" {
  type        = string
  description = "Postgres container image. Override with a custom image to include extensions like pg_partman."
  default     = "postgres:18"
}

variable "postgres_flags" {
  type        = string
  description = "Extra flags passed to the postgres server process (e.g. -c shared_preload_libraries=pg_partman_bgw)."
  default     = ""
}
