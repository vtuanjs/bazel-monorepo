variable "release_name" {
  type        = string
  default     = "kube-prometheus-stack"
  description = "Helm release name."
}

variable "namespace" {
  type        = string
  description = "Namespace to install into (must already exist)."
}

variable "chart_version" {
  type        = string
  default     = "65.5.1"
  description = "kube-prometheus-stack chart version."
}

variable "grafana_admin_password" {
  type        = string
  default     = "admin"
  description = "Grafana admin password (develop default; override for cloud)."
  sensitive   = true
}

variable "jaeger_query_service" {
  type        = string
  default     = "jaeger-query.monitoring.svc.cluster.local"
  description = "In-cluster DNS of the Jaeger query service, wired as a Grafana datasource."
}

variable "loki_service" {
  type        = string
  default     = "loki.monitoring.svc.cluster.local"
  description = "In-cluster DNS of the Loki service, wired as a Grafana datasource."
}
