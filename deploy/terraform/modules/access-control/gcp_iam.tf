locals {
  # Flatten project-level IAM: one entry per (project, role, member)
  project_iam_flat = flatten([
    for m in var.members : [
      for project, roles in try(m.gcp_iam.roles, {}) : [
        for role in roles : {
          key     = "${project}/${role}/${m.email}"
          project = project
          role    = role
          email   = m.email
        }
      ]
    ]
  ])

  # Flatten bucket-level IAM: one entry per (bucket, role, member)
  bucket_iam_flat = flatten([
    for m in var.members : [
      for b in try(m.gcp_iam.bucket_roles, []) : {
        key         = "${b.bucket_name}/${b.role}/${m.email}"
        bucket_name = b.bucket_name
        role        = b.role
        email       = m.email
        condition   = b.condition
      }
    ]
  ])

  # Flatten KMS-level IAM: one entry per (crypto_key_id, role, member)
  kms_iam_flat = flatten([
    for m in var.members : [
      for k in try(m.gcp_iam.kms_roles, []) : {
        key           = "${k.crypto_key_id}/${k.role}/${m.email}"
        crypto_key_id = k.crypto_key_id
        role          = k.role
        email         = m.email
        condition     = try(k.condition, [])
      }
    ]
  ])
}

resource "google_project_iam_member" "this" {
  for_each = {
    for item in local.project_iam_flat : item.key => item
  }

  project = each.value.project
  role    = each.value.role
  member  = "user:${each.value.email}"
}

resource "google_storage_bucket_iam_member" "this" {
  for_each = {
    for item in local.bucket_iam_flat : item.key => item
  }

  bucket = each.value.bucket_name
  role   = each.value.role
  member = "user:${each.value.email}"

  dynamic "condition" {
    for_each = each.value.condition != null ? [each.value.condition] : []
    content {
      title       = condition.value.title
      description = condition.value.description
      expression  = condition.value.expression
    }
  }
}

resource "google_kms_crypto_key_iam_member" "this" {
  for_each = {
    for item in local.kms_iam_flat : item.key => item
  }

  crypto_key_id = each.value.crypto_key_id
  role          = each.value.role
  member        = "user:${each.value.email}"

  dynamic "condition" {
    for_each = each.value.condition
    content {
      title       = condition.value.title
      description = "Condition ${condition.value.title} managed by Terraform."
      expression  = condition.value.expression
    }
  }
}
