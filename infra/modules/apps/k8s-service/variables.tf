variable "name" {
  type        = string
  description = "Service name. Used as the Deployment name, pod label, and Service name."
}

variable "namespace" {
  type        = string
  description = "Kubernetes namespace to deploy into."
}

variable "image" {
  type        = string
  description = "Full image reference, e.g. vtuanjsorg/payments:local."
}

variable "image_pull_policy" {
  type        = string
  default     = "Always"
  description = "Never for kind (local images), Always for remote registries."
}

variable "port" {
  type        = number
  description = "Container port the service listens on."
}

variable "service_type" {
  type        = string
  default     = "ClusterIP"
  description = "Kubernetes Service type: ClusterIP, NodePort, or LoadBalancer."
}

variable "node_port" {
  type        = number
  default     = null
  description = "NodePort value when service_type = NodePort. Must be in 30000–32767."
}

variable "replicas" {
  type    = number
  default = 1
}

variable "env" {
  type        = map(string)
  default     = {}
  description = "Plain environment variables injected into the container."
}

variable "env_from_secret" {
  type = map(object({
    secret_name = string
    key         = string
  }))
  default     = {}
  description = "Environment variables sourced from Kubernetes Secrets. Key = env var name."
}
