include "root" {
  path = find_in_parent_folders("root.hcl")
}

include "env" {
  path   = find_in_parent_folders("env.hcl")
  expose = true
}

include "group" {
  path   = find_in_parent_folders("apps.hcl")
  expose = true
}

dependency "postgres" {
  config_path = "../../stateful/postgres"

  mock_outputs = {
    db_endpoint = "mock.rds.amazonaws.com"
    db_port     = 5432
  }
  mock_outputs_allowed_terraform_commands = ["validate", "plan"]
}

terraform {
  source = "../../../../modules/apps//k8s-service"
}

inputs = {
  name              = "identity"
  namespace         = include.env.locals.namespace
  image             = "${include.env.locals.image_registry}/identity:${include.env.locals.image_tag}"
  image_pull_policy = include.env.locals.image_pull_policy
  port              = 8081
  service_type      = "ClusterIP"
  replicas          = include.group.locals.default_replicas

  env = {
    PORT         = "8081"
    ENV          = include.env.locals.env
    AUTO_MIGRATE = "true"
  }

  env_from_secret = {
    DB_URL = {
      secret_name = "identity-db"
      key         = "url"
    }
  }
}
