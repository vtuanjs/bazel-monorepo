variable "release_name" {
  type        = string
  default     = "jaeger"
  description = "Helm release name; drives service names (<release>-collector, <release>-query)."
}

variable "namespace" {
  type        = string
  description = "Namespace to install into (must already exist)."
}

variable "chart_version" {
  type        = string
  default     = "3.3.1"
  description = "jaeger chart version."
}
