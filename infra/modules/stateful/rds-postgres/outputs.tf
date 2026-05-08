output "db_endpoint" {
  value     = aws_db_instance.this.endpoint
  sensitive = true
}

output "db_port" {
  value = aws_db_instance.this.port
}

output "db_address" {
  value     = aws_db_instance.this.address
  sensitive = true
}

output "secret_arn" {
  value       = aws_secretsmanager_secret.db.arn
  description = "ARN of the Secrets Manager secret holding the DB credentials."
}
