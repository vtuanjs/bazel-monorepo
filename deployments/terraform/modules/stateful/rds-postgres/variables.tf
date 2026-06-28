variable "identifier" {
  type        = string
  description = "RDS instance identifier."
}

variable "instance_class" {
  type    = string
  default = "db.t3.micro"
}

variable "allocated_storage" {
  type    = number
  default = 20
}

variable "db_name" {
  type        = string
  description = "Initial database name."
}

variable "db_username" {
  type    = string
  default = "vtuanjsorg"
}

variable "subnet_ids" {
  type        = list(string)
  default     = []
  description = "Subnet IDs for the DB subnet group. Defaults to default VPC subnets if empty."
}

variable "vpc_security_group_ids" {
  type        = list(string)
  default     = []
  description = "Security groups that can reach the RDS instance."
}

variable "partman_dbname" {
  type        = string
  description = "Comma-separated list of databases where pg_partman_bgw should run maintenance."
  default     = "audit"
}
