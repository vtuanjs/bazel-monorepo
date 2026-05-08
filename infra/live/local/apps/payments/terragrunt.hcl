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
    host        = "postgres.dev.svc.cluster.local"
    secret_name = "postgres-credentials"
  }
  mock_outputs_allowed_terraform_commands = ["validate", "plan"]
}

terraform {
  source = "../../../../modules/apps//k8s-service"
}

inputs = {
  name              = "payments"
  namespace         = include.env.locals.namespace
  image             = "${include.env.locals.image_registry}/payments:${include.env.locals.image_tag}"
  image_pull_policy = include.env.locals.image_pull_policy
  port              = 8082
  service_type      = "ClusterIP"
  replicas          = include.group.locals.default_replicas

  env = {
    PORT         = "8082"
    ENV          = include.env.locals.env
    AUTO_MIGRATE = "true"
    DB_URL       = "postgresql://postgres:dev@${dependency.postgres.outputs.host}:5432/vtuanjsorg?sslmode=disable"
  }
}
