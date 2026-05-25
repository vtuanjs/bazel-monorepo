variable "aws_access_key_id" {
  type        = string
  sensitive   = true
  description = "AWS access key ID for the S3/DynamoDB backend and provider"
}

variable "aws_secret_access_key" {
  type        = string
  sensitive   = true
  description = "AWS secret access key"
}

variable "github_organization" {
  type        = string
  description = "GitHub organization name"
}

variable "github_token" {
  type        = string
  sensitive   = true
  description = "GitHub personal access token with org:admin scope"
}

variable "members" {
  description = "List of team members"
  type = list(object({
    name  = string
    email = string
    github = optional(object({
      account  = string
      role     = string
      disabled = optional(bool, false)
    }))
    squads = list(object({
      name = string
      role = string
    }))
    functions = list(object({
      name         = string
      role         = string
      access_level = optional(string)
    }))
    aws_iam = optional(object({
      user                = optional(string)
      additional_policies = optional(list(string), [])
    }))
  }))
}

variable "repositories" {
  description = "Repositories and their owning squads"
  type = list(object({
    name       = string
    squad      = string
    permission = optional(string, "push")
  }))
  default = []
}
