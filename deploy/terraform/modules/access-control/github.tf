locals {
  github_members = [
    for m in var.members : m
    if try(m.github.disabled, false) == false && try(m.github.account, null) != null
  ]

  all_squads = toset(distinct(flatten([
    for m in var.members : [for s in m.squads : s.name]
  ])))

  # Flatten squad memberships for for_each (no duplicate keys since squad+username is unique)
  squad_memberships_flat = {
    for item in flatten([
      for m in local.github_members : [
        for s in m.squads : {
          key      = "${s.name}/${m.github.account}"
          squad    = s.name
          username = m.github.account
          role     = contains(["maintainer", "techlead", "manager"], s.role) ? "maintainer" : "member"
        }
      ]
    ]) : item.key => item
  }
}

resource "github_membership" "this" {
  for_each = {
    for m in local.github_members : m.github.account => m.github.role
  }

  username = each.key
  role     = each.value == "admin" ? "admin" : "member"
}

resource "github_team" "squad" {
  for_each = local.all_squads

  name        = each.key
  description = "Squad: ${each.key}"
  privacy     = "closed"
}

resource "github_team_membership" "this" {
  for_each = local.squad_memberships_flat

  team_id  = github_team.squad[each.value.squad].id
  username = each.value.username
  role     = each.value.role

  depends_on = [github_membership.this]
}

resource "github_team_repository" "this" {
  for_each = {
    for repo in var.repositories : "${repo.squad}/${repo.name}" => repo
    if contains(tolist(local.all_squads), repo.squad)
  }

  team_id    = github_team.squad[each.value.squad].id
  repository = each.value.name
  permission = each.value.permission

  depends_on = [github_team.squad]
}
