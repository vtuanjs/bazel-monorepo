# CI Secrets Setup

Configure these secrets and variables in your GitHub repository settings before the deploy pipeline will work.

## Required secrets

### `DEPLOY_ROLE`
- **Type:** Repository variable (not secret)
- **Value:** AWS IAM role ARN assumable by GitHub Actions OIDC
- **Example:** `arn:aws:iam::123456789:role/github-actions-deploy`
- **Permissions needed:** ECR push, EKS access (kubectl), SSM read

### `REGISTRY_TOKEN`
- **Type:** Repository secret
- **Value:** Container registry credentials (if not using OIDC/ECR)
- **Skip if using AWS ECR with OIDC** — credentials are handled by `aws-actions/configure-aws-credentials`

### `KUBECONFIG` or IRSA
- For EKS: use IRSA (IAM Roles for Service Accounts) via the DEPLOY_ROLE
- The role must have `eks:DescribeCluster` and appropriate K8s RBAC

### `GITHUB_TOKEN`
- Automatically provided by GitHub Actions
- Needs `contents: read` and `id-token: write` scopes (set in the workflow)

## Setting up AWS OIDC

1. Create an IAM OIDC provider for `token.actions.githubusercontent.com`
2. Create a role with the condition: `repo:vtuanjsorg/bazel:ref:refs/heads/main`
3. Attach the minimum required policies

## Required GitHub environment

The deploy job targets the `prod` environment. Create it in:
**Settings → Environments → New environment → prod**

Add manual approval gates as needed.
