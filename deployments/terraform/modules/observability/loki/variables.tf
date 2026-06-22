variable "release_name" {
  type        = string
  default     = "loki"
  description = "Helm release name."
}

variable "namespace" {
  type        = string
  description = "Namespace to install into (must already exist)."
}

variable "chart_version" {
  type        = string
  default     = "6.16.0"
  description = "Grafana Loki Helm chart version."
}
