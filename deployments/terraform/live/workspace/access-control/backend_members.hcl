locals {
  members = [
    {
      name  = "tuan-nguyen-wareflex"
      email = "vantuanswift@gmail.com"

      github = {
        account = "tuan-nguyen-wareflex"
        role    = "member"
      }

      squads = [
        {
          name = "backend"
          role = "member"
        },
      ]

      functions = [
        {
          name         = "backend"
          role         = "member"
          access_level = "super"
        },
      ]

      aws_iam = {
        user                = "tuan-nguyen-wareflex"
        additional_policies = []
      }
    },
    # Add backend squad members here.
    # Example:
    # {
    #   name  = "alice"
    #   email = "alice@example.com"
    #
    #   github = {
    #     account = "alice-gh"
    #     role    = "member"
    #   }
    #
    #   squads = [
    #     { name = "backend", role = "member" },
    #   ]
    #
    #   functions = [
    #     { name = "backend", role = "member", access_level = "high" },
    #   ]
    #
    #   aws_iam = {
    #     user                = "alice"
    #     additional_policies = []
    #   }
    # },
  ]
}
