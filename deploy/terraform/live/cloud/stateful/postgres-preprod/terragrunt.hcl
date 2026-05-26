include "root" {
  path = find_in_parent_folders("root.hcl")
}

include "env" {
  path   = find_in_parent_folders("env.hcl")
  expose = true
}

include "group" {
  path   = find_in_parent_folders("stateful.hcl")
  expose = true
}

dependency "namespace" {
  config_path = "../../networking/namespace-preprod"

  mock_outputs                            = { name = "preprod" }
  mock_outputs_allowed_terraform_commands = ["init", "validate", "plan"]
}

dependency "vpc" {
  config_path = "../../networking/vpc"

  mock_outputs = {
    private_subnet_ids     = ["subnet-mock1", "subnet-mock2"]
    vpc_security_group_ids = []
  }
  mock_outputs_allowed_terraform_commands = ["init", "validate", "plan"]
}

terraform {
  source = "../../../../modules/stateful//rds-postgres"
}

inputs = {
  identifier             = "vtuanjsorg-preprod"
  instance_class         = "db.t3.micro"
  allocated_storage      = 20
  db_name                = "vtuanjsorg"
  subnet_ids             = dependency.vpc.outputs.private_subnet_ids
  vpc_security_group_ids = dependency.vpc.outputs.vpc_security_group_ids
}
