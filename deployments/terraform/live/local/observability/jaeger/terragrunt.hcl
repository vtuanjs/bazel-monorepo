include "root" {
  path = find_in_parent_folders("root.hcl")
}

include "env" {
  path   = find_in_parent_folders("env.hcl")
  expose = true
}

include "group" {
  path   = find_in_parent_folders("observability.hcl")
  expose = true
}

dependency "namespace" {
  config_path = "../namespace"

  mock_outputs = {
    name = "monitoring"
  }
  mock_outputs_allowed_terraform_commands = ["validate", "plan"]
}

terraform {
  source = "../../../../modules/observability//jaeger"
}

inputs = {
  namespace = dependency.namespace.outputs.name
}
