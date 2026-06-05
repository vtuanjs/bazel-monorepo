locals {
  cluster           = "cloud"
  env               = "develop" # kept for AWS resource naming (VPC, RDS) — do not change
  aws_region        = "us-east-1"
  image_registry    = "registry.vtuanjsorg.com"
  image_tag         = get_env("IMAGE_TAG", "latest")
  image_pull_policy = "Always"
  eks_cluster_name  = "vtuanjsorg-development"

  # Set by the rds-postgres module output; services read it from Secrets Manager.
  db_host = get_env("DB_HOST", "")
}

generate "backend" {
  path      = "backend.tf"
  if_exists = "overwrite_terragrunt"
  contents  = get_env("TF_SKIP_BACKEND", "") != "" ? "" : <<-EOF
    terraform {
      backend "s3" {
        bucket         = "vtuanjsorg-tf-state-development"
        key            = "development/${path_relative_to_include()}/terraform.tfstate"
        region         = "us-east-1"
        use_lockfile = true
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
      region = "${local.aws_region}"
    }

    data "aws_eks_cluster" "this" {
      name = "${local.eks_cluster_name}"
    }

    data "aws_eks_cluster_auth" "this" {
      name = "${local.eks_cluster_name}"
    }

    provider "kubernetes" {
      host                   = data.aws_eks_cluster.this.endpoint
      cluster_ca_certificate = base64decode(data.aws_eks_cluster.this.certificate_authority[0].data)
      token                  = data.aws_eks_cluster_auth.this.token
    }
  EOF
}
