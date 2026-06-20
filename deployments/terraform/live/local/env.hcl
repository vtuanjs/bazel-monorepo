locals {
  env               = "local"
  namespace         = "develop"
  image_registry    = "vtuanjsorg"
  image_tag         = "local"
  image_pull_policy = "Never" # images are loaded into kind, never pulled
  k8s_context       = "kind-vtuanjsorg"

  # Postgres runs as a StatefulSet inside kind (managed by Terragrunt).
  # Services in the same namespace reach it by the service name.
  db_host = "postgres"

  tokens = yamldecode(sops_decrypt_file(find_in_parent_folders("tokens.enc.yaml")))
}

# Local state — no S3 needed for kind.
generate "backend" {
  path      = "backend.tf"
  if_exists = "overwrite_terragrunt"
  contents  = <<-EOF
    terraform {
      backend "local" {}
    }
  EOF
}

generate "provider" {
  path      = "provider.tf"
  if_exists = "overwrite_terragrunt"
  contents  = <<-EOF
    provider "kubernetes" {
      config_path    = "~/.kube/config"
      config_context = "kind-vtuanjsorg"
    }

    provider "helm" {
      kubernetes {
        config_path    = "~/.kube/config"
        config_context = "kind-vtuanjsorg"
      }
    }
  EOF
}
