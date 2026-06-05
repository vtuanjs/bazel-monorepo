include "root" {
  path = find_in_parent_folders("root.hcl")
}

include "env" {
  path   = find_in_parent_folders("env.hcl")
  expose = true
}

terraform {
  source = "../../..//modules/access-control"
}

locals {
  platform = read_terragrunt_config("platform_members.hcl").locals
  backend  = read_terragrunt_config("backend_members.hcl").locals

  bots = [
    {
      name  = "vtuanjsorg-bot"
      email = "vtuan.js@gmail.com"
      github = {
        account = "vtuanjsorg-bot"
        role    = "admin"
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
  github_token        = include.env.locals.tokens.github_token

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
