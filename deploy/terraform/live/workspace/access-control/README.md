# Access Control

Manages team member access across **GitHub** (org membership, teams, repository permissions) and **AWS IAM** (groups per squad and function).

- Each member belongs to one or more **squads** (what you work on) and **functions** (how you work).
- Each squad maps to a GitHub team and an AWS IAM group.
- Member files are split by squad — one file per squad, one block per person.

---

## Prerequisites

| Tool | Version |
|---|---|
| Terraform | >= 1.12.0 |
| Terragrunt | >= 0.75.0 |
| AWS credentials | configured via `~/.aws/credentials` or environment |
| GitHub token | personal access token with `admin:org` scope |
| GCP credentials | Application Default Credentials (`gcloud auth application-default login`) or `GOOGLE_APPLICATION_CREDENTIALS` env var pointing to a service account key |

Set your GitHub token before running any command:

```bash
export GITHUB_TOKEN=ghp_...

# For GCP (choose one):
gcloud auth application-default login
# or
export GOOGLE_APPLICATION_CREDENTIALS=/path/to/service-account.json
```

---

## Running

```bash
# Preview changes
terragrunt plan --terragrunt-working-dir deploy/terraform/live/workspace/access-control

# Apply changes
terragrunt apply --terragrunt-working-dir deploy/terraform/live/workspace/access-control

# Validate config (uses mock outputs, no real credentials needed)
terragrunt validate --terragrunt-working-dir deploy/terraform/live/workspace/access-control
```

---

## Adding a new member

1. Find the file for their primary squad (e.g. `platform_members.hcl`) or create a new squad file (see [Adding a new squad](#adding-a-new-squad)).

2. Add a member block inside the `members = [...]` list:

```hcl
{
  name  = "alice"                       # GitHub username or real name
  email = "alice@example.com"           # Company email

  github = {
    account = "alice-gh"                # GitHub username (must already exist)
    role    = "member"                  # "member" or "admin" (org-level role)
  }

  squads = [
    {
      name = "backend"                  # Squad the member belongs to
      role = "member"                   # "member", "maintainer", "manager", or "techlead"
    },
  ]

  functions = [
    {
      name         = "backend"          # Skill set / function
      role         = "member"
      access_level = "high"             # Optional: "super", "high", "moderate", "low"
    },
  ]

  # Optional: grants AWS IAM group memberships.
  # The "user" must be an existing IAM user in the AWS account.
  aws_iam = {
    user                = "alice"
    additional_policies = []
  }

  # Optional: grants GCP IAM bindings across projects, buckets, and KMS keys.
  gcp_iam = {
    roles = {
      my-gcp-project = ["roles/viewer", "roles/container.developer"]
    }
    bucket_roles = [
      { bucket_name = "my-bucket", role = "roles/storage.objectUser" },
    ]
    kms_roles = [
      {
        crypto_key_id = "my-project/global/my-keyring/my-key"
        role          = "roles/cloudkms.cryptoKeyEncrypterDecrypter"
        # Optional time-bound condition:
        # condition = [{ title = "expires_2026", expression = "request.time < timestamp(\"2026-01-01T00:00:00Z\")" }]
      },
    ]
  }
},
```

3. Open a PR targeting `main`, tag a platform member to review.

**Rules:**
- A member (identified by `name` + `email`) must appear in exactly one file.
- They may belong to multiple squads and functions.
- The GitHub account must already exist on GitHub before applying.

---

## Removing a member

1. Delete their block from the relevant `*_members.hcl` file.
2. Open a PR targeting `main`.

> **Important:** remove the block before their GitHub account is deleted or their AWS IAM user is removed. Terraform will fail if it tries to manage a resource that no longer exists.

---

## Adding a new squad

1. Create `<squad>_members.hcl` in this directory:

```hcl
locals {
  members = [
    # member blocks go here
  ]
}
```

2. Register it in `terragrunt.hcl` — add two lines:

```hcl
# In the locals block:
<squad> = read_terragrunt_config("<squad>_members.hcl").locals

# In inputs.members = concat(...):
local.<squad>.members,
```

Terraform will automatically create a GitHub team named `<squad>` and an AWS IAM group named `squad-<squad>`.

---

## Squads, functions, and roles

### Squads

Task forces aligned to a product domain or operational area.

| Squad | Owns |
|---|---|
| `platform` | Infrastructure, CI/CD, developer tooling |
| `backend` | API services (api-gateway, payments, identity, iam) |

Each squad becomes a **GitHub team** (visibility: `closed`) and an **AWS IAM group** at path `/access-control/squads/`.

### Functions

Skill sets that determine what kind of work a member does.

| Function | Description |
|---|---|
| `backend` | Go service development |
| `web` | TypeScript / React frontend |
| `platform` | Infrastructure and DevOps |
| `qa` | Quality assurance |
| `data` | Data engineering / analytics |

Each function becomes an **AWS IAM group** at path `/access-control/functions/`.

### Roles

| Role | Effect |
|---|---|
| `techlead` | GitHub team `maintainer` — can manage team membership and repository settings |
| `manager` | GitHub team `maintainer` |
| `maintainer` | GitHub team `maintainer` |
| `member` | GitHub team `member` |

---

## GCP IAM

The `gcp_iam` block on a member grants GCP bindings across three resource types.  
All fields are optional and default to empty.

### Project-level roles

```hcl
gcp_iam = {
  roles = {
    my-project-id = ["roles/viewer", "roles/container.developer"]
    other-project  = ["roles/iam.securityAdmin"]
  }
}
```

Each entry becomes a `google_project_iam_member` binding using the member's email.

### Bucket-level roles

```hcl
gcp_iam = {
  bucket_roles = [
    { bucket_name = "my-bucket", role = "roles/storage.objectUser" },
    {
      bucket_name = "restricted-bucket"
      role        = "roles/storage.objectViewer"
      condition = {
        title       = "expires_end_of_year"
        description = "Temporary read access until EOY"
        expression  = "request.time < timestamp(\"2026-01-01T00:00:00Z\")"
      }
    },
  ]
}
```

Each entry becomes a `google_storage_bucket_iam_member` binding.

### KMS key roles

```hcl
gcp_iam = {
  kms_roles = [
    {
      # Format: {project}/{location}/{keyring}/{key}
      crypto_key_id = "my-project/global/my-keyring/my-key"
      role          = "roles/cloudkms.cryptoKeyEncrypterDecrypter"
    },
    {
      crypto_key_id = "my-project/asia-northeast1/backend/prod-secret"
      role          = "roles/cloudkms.cryptoKeyEncrypterDecrypter"
      condition = [{
        title      = "temp_access"
        expression = "request.time < timestamp(\"2026-06-01T00:00:00Z\")"
      }]
    },
  ]
}
```

Each entry becomes a `google_kms_crypto_key_iam_member` binding. The condition `description` is auto-generated as `"Condition <title> managed by Terraform."`.

---

## Repository permissions

Repositories are granted to squads in `terragrunt.hcl` under `inputs.repositories`:

```hcl
repositories = [
  { name = "bazel", squad = "platform", permission = "admin" },
  { name = "bazel", squad = "backend",  permission = "push" },
]
```

Valid `permission` values: `pull`, `triage`, `push`, `maintain`, `admin`.

---

## Disabling GitHub access without removing a member

Set `disabled = true` on the `github` block to keep the member record but revoke GitHub access:

```hcl
github = {
  account  = "alice-gh"
  role     = "member"
  disabled = true
}
```

This is useful for contractors or members on leave.

---

## State

Terraform state is stored in S3:

| Key | Value |
|---|---|
| Bucket | `vtuanjsorg-tf-state-development` |
| Key | `workspace/access-control/terraform.tfstate` |
| Region | `us-east-1` |
| Lock table | `vtuanjsorg-tf-locks` |
