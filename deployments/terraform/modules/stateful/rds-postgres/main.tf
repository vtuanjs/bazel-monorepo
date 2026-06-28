resource "random_password" "db" {
  length  = 32
  special = false
}

data "aws_subnets" "default" {
  filter {
    name   = "default-for-az"
    values = ["true"]
  }
}

resource "aws_db_subnet_group" "this" {
  name       = var.identifier
  subnet_ids = length(var.subnet_ids) > 0 ? var.subnet_ids : data.aws_subnets.default.ids
}

resource "aws_db_parameter_group" "this" {
  name   = "${var.identifier}-pg18"
  family = "postgres18"

  parameter {
    name         = "shared_preload_libraries"
    value        = "pg_partman_bgw"
    apply_method = "pending-reboot"
  }

  parameter {
    name         = "pg_partman_bgw.dbname"
    value        = var.partman_dbname
    apply_method = "pending-reboot"
  }
}

resource "aws_db_instance" "this" {
  identifier                = var.identifier
  engine                    = "postgres"
  engine_version            = "18"
  instance_class            = var.instance_class
  allocated_storage         = var.allocated_storage
  storage_encrypted         = true
  db_name                   = var.db_name
  username                  = var.db_username
  password                  = random_password.db.result
  db_subnet_group_name      = aws_db_subnet_group.this.name
  vpc_security_group_ids    = var.vpc_security_group_ids
  parameter_group_name      = aws_db_parameter_group.this.name
  skip_final_snapshot       = false
  final_snapshot_identifier = "${var.identifier}-final"
  deletion_protection       = true

  lifecycle {
    ignore_changes = [password] # rotated out-of-band via Secrets Manager
  }
}

# Store credentials in Secrets Manager so services can read them.
resource "aws_secretsmanager_secret" "db" {
  name                    = "${var.identifier}/db-credentials"
  recovery_window_in_days = 7
}

resource "aws_secretsmanager_secret_version" "db" {
  secret_id = aws_secretsmanager_secret.db.id
  secret_string = jsonencode({
    url      = "postgresql://${var.db_username}:${random_password.db.result}@${aws_db_instance.this.endpoint}/${var.db_name}"
    host     = aws_db_instance.this.address
    port     = aws_db_instance.this.port
    username = var.db_username
    password = random_password.db.result
    dbname   = var.db_name
  })
}
