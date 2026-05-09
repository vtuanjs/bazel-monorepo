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

terraform {
  source = "../../../../modules/apps//k8s-service"
}

inputs = {
  name              = "api-gateway"
  namespace         = include.env.locals.namespace
  image             = "${include.env.locals.image_registry}/api-gateway:${include.env.locals.image_tag}"
  image_pull_policy = include.env.locals.image_pull_policy
  port              = 8080
  service_type      = "NodePort"
  node_port         = 30080
  replicas          = include.group.locals.default_replicas

  env = {
    PORT          = "8080"
    ENV           = include.env.locals.env
    IDENTITY_URL  = "http://identity:8081"
    PAYMENTS_URL  = "http://payments:8082"
  }
}
