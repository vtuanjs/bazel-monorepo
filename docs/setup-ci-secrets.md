# CI Secrets Setup

Configure these secrets and variables in your GitHub repository settings before the CI/deploy pipeline will work.

---

## Required secrets

### `BUILDBUDDY_API_KEY`
- **Type:** Repository secret
- **Used for:** Remote build cache and remote execution via BuildBuddy (both `test` and `deploy` jobs)
- **How to get:** Log in to BuildBuddy and copy the API key from your org settings

### `SOPS_AGE_KEY`
- **Type:** Repository secret
- **Value:** The age private key string (`AGE-SECRET-KEY-1...`)
- **Used for:** Decrypting `.env.enc` Helm values at deploy time via `scripts/deploy/secret.sh`
- **How to get:** Copy the private key line from `~/.config/sops/age/vtuanjsorg.txt`

### `DOCKERHUB_USERNAME` and `DOCKERHUB_TOKEN`
- **Type:** Repository secrets
- **Used for:** `docker/login-action` in the deploy job — authenticates to Docker Hub before pulling base images (avoids rate limits)
- **How to get:** Docker Hub account credentials / access token

---

## Required variables

### `DEPLOY_ROLE`
- **Type:** Repository variable
- **Value:** AWS IAM role ARN assumed by the deploy job via OIDC
- **Example:** `arn:aws:iam::123456789012:role/github-actions-deploy`
- **Permissions needed:** ECR push, `eks:DescribeCluster`
- **When absent:** The deploy job is skipped (guarded by `vars.DEPLOY_ROLE != ''`)

### `TERRAFORM_ROLE`
- **Type:** Repository variable
- **Value:** AWS IAM role ARN assumed by the `access-control` Terraform job via OIDC
- **Example:** `arn:aws:iam::123456789012:role/github-actions-terraform`
- **Permissions needed:** S3 read/write (`vtuanjsorg-tf-state-development`), DynamoDB read/write (`vtuanjsorg-tf-locks`), and any AWS resources managed by the access-control module

### `CLOUD_KUBE_CONTEXT`
- **Type:** Repository variable
- **Value:** The kubectl context name for the cloud cluster
- **Example:** `arn:aws:eks:us-east-1:123456789012:cluster/vtuanjsorg`
- **Used for:** `scripts/deploy/service.sh` and `scripts/deploy/secret.sh` to target the correct cluster

---

## Setting up AWS OIDC for GitHub Actions

Allows the deploy job to authenticate to AWS without storing long-lived credentials.

```bash
AWS_ACCOUNT_ID=$(aws sts get-caller-identity --query Account --output text)
REPO="vtuanjsorg/bazel"

# Create OIDC identity provider (one-time per account)
aws iam create-open-id-connect-provider \
  --url https://token.actions.githubusercontent.com \
  --client-id-list sts.amazonaws.com \
  --thumbprint-list 6938fd4d98bab03faadb97b34396831e3780aea1

# Create trust policy
cat > /tmp/trust-policy.json <<EOF
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Principal": { "Federated": "arn:aws:iam::${AWS_ACCOUNT_ID}:oidc-provider/token.actions.githubusercontent.com" },
    "Action": "sts:AssumeRoleWithWebIdentity",
    "Condition": {
      "StringLike": { "token.actions.githubusercontent.com:sub": "repo:${REPO}:*" },
      "StringEquals": { "token.actions.githubusercontent.com:aud": "sts.amazonaws.com" }
    }
  }]
}
EOF

# Create role
aws iam create-role \
  --role-name github-actions-deploy \
  --assume-role-policy-document file:///tmp/trust-policy.json

# Attach ECR push permissions
aws iam attach-role-policy \
  --role-name github-actions-deploy \
  --policy-arn arn:aws:iam::aws:policy/AmazonEC2ContainerRegistryPowerUser

# Attach EKS describe permission (needed for aws eks update-kubeconfig)
cat > /tmp/eks-policy.json <<EOF
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Action": ["eks:DescribeCluster"],
    "Resource": "arn:aws:eks:us-east-1:${AWS_ACCOUNT_ID}:cluster/*"
  }]
}
EOF

aws iam create-policy \
  --policy-name github-actions-eks-describe \
  --policy-document file:///tmp/eks-policy.json

aws iam attach-role-policy \
  --role-name github-actions-deploy \
  --policy-arn arn:aws:iam::${AWS_ACCOUNT_ID}:policy/github-actions-eks-describe
```

The role ARN to put in `DEPLOY_ROLE`:
```
arn:aws:iam::<AWS_ACCOUNT_ID>:role/github-actions-deploy
```

> **Note:** The EKS cluster must also grant the role access in its access entries (or `aws-auth` ConfigMap). See the EKS console under **Access** → **IAM access entries**.

---

## How secrets are used at deploy time

The `deploy` job in `apps.yml` calls `scripts/deploy/service.sh`, which internally calls `scripts/deploy/secret.sh` to decrypt and apply K8s Secrets:

```
deploy/helm/values/cloud/prod/<service>/.env.enc
       ↓  sops --decrypt (uses SOPS_AGE_KEY from env)
kubectl create secret generic <service>-secrets --from-env-file=...
       ↓  Deployment: envFrom: - secretRef: name: <service>-secrets
Pod env vars
```

No decryption happens inside the pod. The age private key is never stored in the cluster.

### Apply secrets manually (local)

```bash
just kind-helm-secret payments   # kind cluster
```

For cloud environments, run `scripts/deploy/secret.sh` directly:
```bash
./scripts/deploy/secret.sh cloud prod payments
```

For SOPS developer setup (generating keypairs, encrypting files, adding team members), see [setup-sops.md](./setup-sops.md).

---

## GitHub token for Terraform (access-control)

The `access-control` Terraform module manages GitHub org resources (teams, members, repository permissions). It requires a GitHub token with org-level permissions — the built-in `GITHUB_TOKEN` is repo-scoped and cannot manage org resources.

The token is stored encrypted in `deploy/terraform/live/workspace/access-control/tokens.enc.yaml` (SOPS, cloud key) and decrypted at runtime using `SOPS_AGE_KEY`.

**Required scopes for a classic PAT:**
- `admin:org` — create/manage teams and org membership
- `repo` — manage repository settings and team access

**To rotate the token:**
```bash
# Edit the encrypted file (opens in $EDITOR, re-encrypts on save)
sops deploy/terraform/live/workspace/access-control/tokens.enc.yaml
```

The token must be from an account with org owner or admin privileges. Use a dedicated bot/machine account (`vtuanjsorg-bot`) rather than a personal account.

---

## How `GITHUB_TOKEN` is used

The built-in `GITHUB_TOKEN` (automatically provided by GitHub Actions) is used in the deploy job to query the deployments API and determine which services changed since the last deploy. No additional configuration is needed — the workflow already declares the correct permissions:

```yaml
permissions:
  contents: read
  id-token: write   # required for OIDC
```
