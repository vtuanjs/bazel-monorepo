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

dependency "kafka_connect" {
  config_path = "../kafka-connect"

  mock_outputs = {
    rest_url = "http://kafka-connect.dev.svc.cluster.local:8083"
  }
  mock_outputs_allowed_terraform_commands = ["validate", "plan"]
}

dependency "postgres" {
  config_path = "../postgres"

  mock_outputs = {
    host = "postgres.dev.svc.cluster.local"
  }
  mock_outputs_allowed_terraform_commands = ["validate", "plan"]
}

terraform {
  source = "../../../../modules/stateful//outbox-connector"
}

inputs = {
  namespace   = dependency.namespace.outputs.name
  connect_url = dependency.kafka_connect.outputs.rest_url

  connectors = [
    {
      service_name      = "iam"
      database_name     = "iam"
      database_hostname = dependency.postgres.outputs.host
      database_password = include.env.locals.tokens.db_password
    },
  ]
}
