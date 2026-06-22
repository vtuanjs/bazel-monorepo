output "service_name" {
  value = kubernetes_service_v1.connect.metadata[0].name
}

output "host" {
  value = "${kubernetes_service_v1.connect.metadata[0].name}.${var.namespace}.svc.cluster.local"
}

output "port" {
  value = 8083
}

output "rest_url" {
  description = "In-cluster REST API URL for registering connectors."
  value       = "http://${kubernetes_service_v1.connect.metadata[0].name}.${var.namespace}.svc.cluster.local:8083"
}
