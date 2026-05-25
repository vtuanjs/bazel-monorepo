include "root" {
  path = find_in_parent_folders("root.hcl")
}

terraform {
  source = "../../..//modules/access-control"
}

# Override root.hcl's versions.tf — access-control needs github, not kubernetes.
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
        access_key     = var.aws_access_key_id
        secret_key     = var.aws_secret_access_key
      }
    }
  EOF
}

generate "provider" {
  path      = "provider.tf"
  if_exists = "overwrite_terragrunt"
  contents  = <<-EOF
    provider "aws" {
      region     = "us-east-1"
      access_key = var.aws_access_key_id
      secret_key = var.aws_secret_access_key
    }

    provider "github" {
      token = var.github_token
      owner = var.github_organization
    }
  EOF
}

locals {
  platform = read_terragrunt_config("platform_members.hcl").locals
  backend  = read_terragrunt_config("backend_members.hcl").locals
  tokens   = jsondecode(run_cmd("--terragrunt-quiet", "sops", "--decrypt", "--output-type", "json", "${get_terragrunt_dir()}/tokens.yaml.enc"))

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
  github_organization   = "vtuanjsorg"
  github_token          = local.tokens.github_token
  aws_access_key_id     = local.tokens.aws_access_key_id
  aws_secret_access_key = local.tokens.aws_secret_access_key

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
