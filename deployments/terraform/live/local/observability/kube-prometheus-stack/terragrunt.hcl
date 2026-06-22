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

dependency "loki" {
  config_path = "../loki"

  mock_outputs                            = {}
  mock_outputs_allowed_terraform_commands = ["validate", "plan"]
}

terraform {
  source = "../../../../modules/observability//kube-prometheus-stack"
}

inputs = {
  namespace              = dependency.namespace.outputs.name
  jaeger_query_service   = "jaeger-query.${include.group.locals.monitoring_ns}.svc.cluster.local"
  loki_service           = "loki.${include.group.locals.monitoring_ns}.svc.cluster.local"
  grafana_admin_password = include.env.locals.tokens.grafana_admin_password
}
