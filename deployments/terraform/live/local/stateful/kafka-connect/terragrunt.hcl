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

dependency "kafka" {
  config_path = "../kafka"

  mock_outputs = {
    brokers = "kafka.dev.svc.cluster.local:9092"
  }
  mock_outputs_allowed_terraform_commands = ["validate", "plan"]
}

terraform {
  source = "../../../../modules/stateful//k8s-kafka-connect"
}

inputs = {
  name          = "kafka-connect"
  namespace     = dependency.namespace.outputs.name
  kafka_brokers = dependency.kafka.outputs.brokers
  group_id      = "iam-connect"
}
