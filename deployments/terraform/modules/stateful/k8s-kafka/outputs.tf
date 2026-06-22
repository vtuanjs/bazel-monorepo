output "service_name" {
  value = kubernetes_service_v1.kafka.metadata[0].name
}

output "host" {
  value = "${kubernetes_service_v1.kafka.metadata[0].name}.${var.namespace}.svc.cluster.local"
}

output "port" {
  value = 9092
}

output "brokers" {
  description = "Bootstrap servers string for Kafka clients."
  value       = join(",", [for i in range(var.replicas) : "${var.name}-${i}.${var.name}.${var.namespace}.svc.cluster.local:9092"])
}
