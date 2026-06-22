output "service_name" {
  value = kubernetes_service_v1.redis.metadata[0].name
}

output "host" {
  value = "${kubernetes_service_v1.redis.metadata[0].name}.${var.namespace}.svc.cluster.local"
}

output "port" {
  value = 6379
}

output "master_host" {
  description = "Direct address of the master pod (ordinal 0)."
  value       = "${var.name}-0.${var.name}.${var.namespace}.svc.cluster.local"
}
