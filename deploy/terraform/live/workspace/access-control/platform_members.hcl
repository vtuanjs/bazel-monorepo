locals {
  members = [
    {
      name  = "vtuanjs"
      email = "tuan.nguyen@manabie.com"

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

      # gcp_iam = {
      #   roles = {
      #     my-gcp-project = ["roles/viewer", "roles/container.developer"]
      #   }
      #   bucket_roles = [
      #     { bucket_name = "my-bucket", role = "roles/storage.objectUser" },
      #   ]
      #   kms_roles = [
      #     {
      #       crypto_key_id = "my-gcp-project/global/my-keyring/my-key"
      #       role          = "roles/cloudkms.cryptoKeyEncrypterDecrypter"
      #     },
      #   ]
      # }
    },
  ]
}
