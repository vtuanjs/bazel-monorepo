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

terraform {
  source = "../../../../modules/networking//k8s-namespace"
}

inputs = {
  name = include.group.locals.monitoring_ns
  labels = {
    env     = include.env.locals.env
    managed = "terragrunt"
  }
}
