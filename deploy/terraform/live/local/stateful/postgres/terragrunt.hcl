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
  config_path = "../../networking/namespace"

  mock_outputs = {
    name = "dev"
  }
  mock_outputs_allowed_terraform_commands = ["validate", "plan"]
}

terraform {
  source = "../../../../modules/stateful//k8s-postgres"
}

inputs = {
  name          = "postgres"
  namespace     = dependency.namespace.outputs.name
  storage_class = include.group.locals.storage_class
  storage_size  = "1Gi"
  db_name       = "vtuanjsorg"
  db_user       = "postgres"
  db_password   = "dev"           # local-only; never use this value elsewhere
  services      = ["api-gateway", "identity", "iam", "payments"]
}
