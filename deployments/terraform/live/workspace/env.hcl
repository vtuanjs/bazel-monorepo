locals {
  env        = "workspace"
  aws_region = "us-east-1"
  tokens     = yamldecode(sops_decrypt_file(find_in_parent_folders("tokens.enc.yaml")))
}

# workspace components need github + aws, not kubernetes — override root.hcl's versions.tf
generate "versions_override" {
  path      = "versions.tf"
  if_exists = "overwrite"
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
        bucket       = "vtuanjsorg-tf-state-development"
        key          = "workspace/${path_relative_to_include()}/terraform.tfstate"
        region       = "us-east-1"
        use_lockfile = true
        encrypt      = true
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
  EOF
}
