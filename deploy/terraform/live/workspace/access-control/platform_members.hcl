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
  ]
}
