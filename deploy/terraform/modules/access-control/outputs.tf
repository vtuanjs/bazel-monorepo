output "github_team_ids" {
  description = "Map of squad name to GitHub team ID"
  value = {
    for squad, team in github_team.squad : squad => team.id
  }
}

output "github_team_slugs" {
  description = "Map of squad name to GitHub team slug"
  value = {
    for squad, team in github_team.squad : squad => team.slug
  }
}

output "aws_iam_squad_group_arns" {
  description = "Map of squad name to AWS IAM group ARN"
  value = {
    for squad, group in aws_iam_group.squad : squad => group.arn
  }
}

output "aws_iam_function_group_arns" {
  description = "Map of function name to AWS IAM group ARN"
  value = {
    for func, group in aws_iam_group.function : func => group.arn
  }
}

output "gcp_project_iam_members" {
  description = "Map of key to GCP project IAM member binding"
  value = {
    for k, v in google_project_iam_member.this : k => v.id
  }
}
