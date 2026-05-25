locals {
  members = [
    {
      name  = "vtuanjs"
      email = "vantuan130393@gmail.com"

      github = {
        account = "vtuanjs"
        role    = "admin"
      }

      squads = [
        {
          name = "platform"
          role = "maintainer"
        },
      ]

      functions = [
        {
          name         = "backend"
          role         = "member"
          access_level = "super"
        },
        {
          name         = "platform"
          role         = "member"
          access_level = "super"
        },
      ]

      aws_iam = {
        user                = "vtuanjs"
        additional_policies = []
      }
    },
    {
      name  = "tuan-nguyen-wareflex"
      email = "vantuanswift@gmail.com"

      github = {
        account = "tuan-nguyen-wareflex"
        role    = "admin"
      }

      squads = [
        {
          name = "platform"
          role = "maintainer"
        },
      ]

      functions = [
        {
          name         = "backend"
          role         = "member"
          access_level = "super"
        },
        {
          name         = "platform"
          role         = "member"
          access_level = "super"
        },
      ]

      aws_iam = {
        user                = "tuan-nguyen-wareflex"
        additional_policies = []
      }
    },
  ]
}
