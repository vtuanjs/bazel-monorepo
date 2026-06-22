variable "release_name" {
  type        = string
  default     = "alloy"
  description = "Helm release name."
}

variable "namespace" {
  type        = string
  description = "Namespace to install into (must already exist)."
}

variable "chart_version" {
  type        = string
  default     = "0.9.2"
  description = "Grafana Alloy Helm chart version."
}

variable "loki_url" {
  type        = string
  default     = "http://loki.monitoring.svc.cluster.local:3100/loki/api/v1/push"
  description = "Loki push endpoint."
}

variable "alloy_config" {
  type        = string
  description = "Alloy config content (River format)."
}
