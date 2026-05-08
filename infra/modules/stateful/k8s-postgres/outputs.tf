output "service_name" {
  value = kubernetes_service_v1.postgres.metadata[0].name
}

output "host" {
  value = "${kubernetes_service_v1.postgres.metadata[0].name}.${var.namespace}.svc.cluster.local"
}

output "port" {
  value = 5432
}

output "secret_name" {
  value = kubernetes_secret_v1.postgres.metadata[0].name
}
