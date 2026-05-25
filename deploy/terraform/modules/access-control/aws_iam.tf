locals {
  all_functions = toset(distinct(flatten([
    for m in var.members : [for f in m.functions : f.name]
  ])))

  iam_members = [
    for m in var.members : m
    if try(m.aws_iam.user, null) != null
  ]

  # Squad → list of IAM usernames
  squad_iam_memberships = {
    for squad in local.all_squads : squad => [
      for m in local.iam_members : m.aws_iam.user
      if length([for s in m.squads : s if s.name == squad]) > 0
    ]
  }

  # Function → list of IAM usernames
  function_iam_memberships = {
    for func in local.all_functions : func => [
      for m in local.iam_members : m.aws_iam.user
      if length([for f in m.functions : f if f.name == func]) > 0
    ]
  }
}

resource "aws_iam_user" "this" {
  for_each = {
    for m in local.iam_members : m.aws_iam.user => m
  }

  name = each.key
  path = "/access-control/"
}

resource "aws_iam_group" "squad" {
  for_each = local.all_squads

  name = "squad-${each.key}"
  path = "/access-control/squads/"
}

resource "aws_iam_group" "function" {
  for_each = local.all_functions

  name = "function-${each.key}"
  path = "/access-control/functions/"
}

resource "aws_iam_group_membership" "squad" {
  for_each = {
    for squad, users in local.squad_iam_memberships : squad => users
    if length(users) > 0
  }

  name  = "squad-${each.key}-membership"
  group = aws_iam_group.squad[each.key].name
  users = each.value

  depends_on = [aws_iam_user.this]
}

resource "aws_iam_group_membership" "function" {
  for_each = {
    for func, users in local.function_iam_memberships : func => users
    if length(users) > 0
  }

  name  = "function-${each.key}-membership"
  group = aws_iam_group.function[each.key].name
  users = each.value

  depends_on = [aws_iam_user.this]
}
