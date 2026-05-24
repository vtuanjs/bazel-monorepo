include "root" {
  path = find_in_parent_folders("root.hcl")
}

terraform {
  source = "../../..//modules/access-control"
}

# Override root.hcl's versions.tf — access-control needs github + google, not kubernetes.
generate "versions" {
  path      = "versions.tf"
  if_exists = "overwrite_terragrunt"
  contents  = <<-EOF
    terraform {
      required_version = ">= 1.12.0"
      required_providers {
        aws = {
          source  = "hashicorp/aws"
          version = "~> 5.0"
        }
        github = {
          source  = "integrations/github"
          version = "~> 6.0"
        }
        google = {
          source  = "hashicorp/google"
          version = "~> 6.0"
        }
      }
    }
  EOF
}

generate "backend" {
  path      = "backend.tf"
  if_exists = "overwrite_terragrunt"
  contents  = <<-EOF
    terraform {
      backend "s3" {
        bucket         = "vtuanjsorg-tf-state-development"
        key            = "workspace/access-control/terraform.tfstate"
        region         = "us-east-1"
        dynamodb_table = "vtuanjsorg-tf-locks"
        encrypt        = true
      }
    }
  EOF
}

generate "provider" {
  path      = "provider.tf"
  if_exists = "overwrite_terragrunt"
  contents  = <<-EOF
    provider "aws" {
      region = "us-east-1"
    }

    provider "github" {
      token = var.github_token
      owner = var.github_organization
    }

    # Credentials via GOOGLE_APPLICATION_CREDENTIALS env var or gcloud ADC.
    # No default project — each resource specifies its own project.
    provider "google" {}
  EOF
}

locals {
  platform = read_terragrunt_config("platform_members.hcl").locals
  backend  = read_terragrunt_config("backend_members.hcl").locals

  bots = [
    {
      name  = "vtuanjsorg-bot"
      email = "bot@vtuanjsorg.com"
      github = {
        account = "vtuanjsorg-bot"
        role    = "member"
      }
      squads = [
        { name = "platform", role = "member" },
      ]
      functions = [
        { name = "platform", role = "member" },
      ]
    },
  ]
}

inputs = {
  github_organization = "vtuanjsorg"
  github_token        = get_env("GITHUB_TOKEN", "")

  repositories = [
    { name = "bazel", squad = "platform", permission = "admin" },
    { name = "bazel", squad = "backend",  permission = "push" },
  ]

  members = concat(
    local.bots,
    local.platform.members,
    local.backend.members,
  )
}
