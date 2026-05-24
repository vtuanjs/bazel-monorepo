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
    gcp_iam = optional(object({
      roles = optional(map(list(string)), {})
      bucket_roles = optional(list(object({
        bucket_name = string
        role        = string
        condition = optional(object({
          title       = string
          description = string
          expression  = string
        }))
      })), [])
      kms_roles = optional(list(object({
        crypto_key_id = string
        role          = string
        condition = optional(list(object({
          title      = string
          expression = string
        })), [])
      })), [])
    }), {
      roles        = {}
      bucket_roles = []
      kms_roles    = []
    })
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
