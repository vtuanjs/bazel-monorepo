output "service_name" {
  value = kubernetes_service_v1.this.metadata[0].name
}

output "cluster_ip" {
  value = kubernetes_service_v1.this.spec[0].cluster_ip
}
