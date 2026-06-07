# One-Time Setup

Done once when bootstrapping a new project environment or onboarding an additional developer. These steps require admin access.

---

## 1. SOPS encryption keys

All `.env.enc` files are encrypted with [SOPS](https://github.com/getsops/sops) + [age](https://age-encryption.org).

### Generate keypairs

```bash
mkdir -p ~/.config/sops/age

# Local dev key (apps/*.env.enc and local Helm values)
age-keygen -o ~/.config/sops/age/local.txt

# Cloud key (cloud Helm values and CI/CD)
age-keygen -o ~/.config/sops/age/cloud.txt
```

Output from each command includes:
```
# public key: age1xxxxxxxx...
AGE-SECRET-KEY-1XXXXXXXX...
```

**Admin combined file** (allows decrypting everything with one key file):
```bash
cat ~/.config/sops/age/local.txt ~/.config/sops/age/cloud.txt > ./secrets/age.txt
export SOPS_AGE_KEY_FILE=./secrets/age.txt   # add to shell profile
```

### Configure .sops.yaml

Add the generated public keys:

```yaml
creation_rules:
  - path_regex: apps/.*\.env\.enc$
    age: age1<local-pubkey>
  - path_regex: deployments/helm/values/local/.*
    age: age1<local-pubkey>
  - path_regex: deployments/terraform/live/.*\.enc\.yaml$
    age: age1<cloud-pubkey>
  - path_regex: deployments/helm/values/cloud/.*
    age: age1<cloud-pubkey>
```

Multiple developers — comma-separate public keys under the same rule:
```yaml
    age: >-
      age1alice...,
      age1bob...
```

### Add a team member

1. Get their age public key.
2. Add it to `.sops.yaml` (comma-separated).
3. Re-encrypt all files so the new key can decrypt them:

```bash
for f in apps/*/.env.enc deployments/helm/values/*/*/.env.enc; do
  sops updatekeys "$f"
done
```

---

## 2. AWS authentication for GitHub Actions

GitHub Actions authenticates to AWS via OIDC — no long-lived credentials stored.

### 2a. Create the OIDC identity provider (once per AWS account)

```bash
aws iam create-open-id-connect-provider \
  --url https://token.actions.githubusercontent.com \
  --client-id-list sts.amazonaws.com \
  --thumbprint-list 1c58a3a8518e8759bf075b76b750d4f2df264fcd
```

### 2b. Create the deploy role (ECR push + EKS deploy)

```bash
AWS_ACCOUNT_ID=$(aws sts get-caller-identity --query Account --output text)
REPO="vtuanjsorg/monorepo"

cat > /tmp/trust-policy.json <<EOF
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Principal": { "Federated": "arn:aws:iam::${AWS_ACCOUNT_ID}:oidc-provider/token.actions.githubusercontent.com" },
    "Action": "sts:AssumeRoleWithWebIdentity",
    "Condition": {
      "StringLike": { "token.actions.githubusercontent.com:sub": [
        "repo:${REPO}:ref:refs/heads/develop",
        "repo:${REPO}:environment:staging",
        "repo:${REPO}:environment:preprod",
        "repo:${REPO}:environment:prod"
      ]},
      "StringEquals": { "token.actions.githubusercontent.com:aud": "sts.amazonaws.com" }
    }
  }]
}
EOF

aws iam create-role \
  --role-name github-actions-deploy \
  --assume-role-policy-document file:///tmp/trust-policy.json

aws iam attach-role-policy \
  --role-name github-actions-deploy \
  --policy-arn arn:aws:iam::aws:policy/AmazonEC2ContainerRegistryPowerUser

cat > /tmp/eks-policy.json <<EOF
{
  "Version": "2012-10-17",
  "Statement": [{ "Effect": "Allow", "Action": ["eks:DescribeCluster"], "Resource": "arn:aws:eks:us-east-1:${AWS_ACCOUNT_ID}:cluster/*" }]
}
EOF
aws iam create-policy --policy-name github-actions-eks-describe --policy-document file:///tmp/eks-policy.json
aws iam attach-role-policy --role-name github-actions-deploy \
  --policy-arn arn:aws:iam::${AWS_ACCOUNT_ID}:policy/github-actions-eks-describe
```

> The EKS cluster must also grant the role access under **Access → IAM access entries** in the EKS console.

> **How deploy authorization works**: `tbd.deploy.yml` jobs set `environment:`, which changes GitHub's OIDC `sub` claim to `repo:OWNER/REPO:environment:ENVIRONMENT_NAME` (not the branch ref). The trust policy therefore allows the three named environments. The `tbd.build.yml` workflow is dispatched manually and always run from `develop`. `hotfixes/**` branches are not in the trust policy because no workflow that uses AWS credentials runs automatically on them — `tbd.release-pipeline` and `tiered.pre_merge` (the only auto-triggered workflows on hotfix branches) do not use AWS.

### 2c. Create the Terraform access-control role

```bash
cat > /tmp/terraform-ac-policy.json <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    { "Sid": "TerraformStateS3", "Effect": "Allow",
      "Action": ["s3:GetObject","s3:PutObject","s3:DeleteObject","s3:ListBucket","s3:GetBucketVersioning","s3:GetEncryptionConfiguration"],
      "Resource": ["arn:aws:s3:::vtuanjsorg-tf-state-development","arn:aws:s3:::vtuanjsorg-tf-state-development/*"] },
    { "Sid": "TerraformStateDynamoDB", "Effect": "Allow",
      "Action": ["dynamodb:GetItem","dynamodb:PutItem","dynamodb:DeleteItem","dynamodb:DescribeTable"],
      "Resource": "arn:aws:dynamodb:us-east-1:*:table/vtuanjsorg-tf-locks" },
    { "Sid": "IAMUsers", "Effect": "Allow",
      "Action": ["iam:CreateUser","iam:DeleteUser","iam:GetUser","iam:TagUser","iam:UntagUser","iam:ListUserTags"],
      "Resource": "arn:aws:iam::*:user/access-control/*" },
    { "Sid": "IAMGroups", "Effect": "Allow",
      "Action": ["iam:CreateGroup","iam:DeleteGroup","iam:GetGroup","iam:UpdateGroup","iam:ListGroups","iam:ListGroupsForUser","iam:AddUserToGroup","iam:RemoveUserFromGroup"],
      "Resource": ["arn:aws:iam::*:group/access-control/squads/*","arn:aws:iam::*:group/access-control/functions/*","arn:aws:iam::*:user/access-control/*"] }
  ]
}
EOF

aws iam create-role \
  --role-name github-actions-terraform-access-control \
  --assume-role-policy-document file:///tmp/trust-policy.json

aws iam create-policy \
  --policy-name terraform-access-control \
  --policy-document file:///tmp/terraform-ac-policy.json

aws iam attach-role-policy \
  --role-name github-actions-terraform-access-control \
  --policy-arn arn:aws:iam::${AWS_ACCOUNT_ID}:policy/terraform-access-control
```

### 2d. Local AWS usage

```bash
aws configure   # enter Access Key ID, Secret Access Key, region: us-east-1, format: json
aws sts get-caller-identity   # verify

# For Terraform (re-run when token expires ~1 hour)
eval $(just aws-login)
```

---

## 3. GitHub Actions secrets and variables

Configure in **Settings → Secrets and variables → Actions**.

### Secrets

| Name | Value | Purpose |
|---|---|---|
| `BUILDBUDDY_READ_API_KEY` | From BuildBuddy org settings | Remote build cache with read permission |
| `BUF_TOKEN` | From [buf.build](https://buf.build) user settings | Authenticate to Buf Schema Registry when running remote plugins (`buf generate`) in CI |

### Secrets per environment

| Name | Value | Purpose |
|---|---|---|
| `BUILDBUDDY_API_KEY` | From BuildBuddy org settings | Remote build cache with read/write permission |
| `SOPS_AGE_KEY` | `AGE-SECRET-KEY-1...` (cloud key) | Decrypt `.env.enc` at deploy time |
| `DOCKERHUB_USERNAME` | Docker Hub username | Pull base images (avoid rate limits) |
| `DOCKERHUB_TOKEN` | Docker Hub access token | Pull base images |
| `GH_PAT` | GitHub Personal Access Token (bot account) | Create hotfix branches and update repository variables after deploy |

### Variables

| Name | Value | Purpose |
|---|---|---|
| `DEPLOY_ROLE` | `arn:aws:iam::<id>:role/github-actions-deploy` | ECR push + EKS deploy (job skipped if absent) |
| `TERRAFORM_ROLE` | `arn:aws:iam::<id>:role/github-actions-terraform-access-control` | Terraform access-control job |
| `CLOUD_KUBE_CONTEXT` | `arn:aws:eks:us-east-1:<id>:cluster/vtuanjsorg` | Target cluster for deploy scripts |

### GH_PAT — deploy workflow token

Used by `tbd.deploy.yml` `post-deploy` job to:

1. **Create a hotfix branch** (`hotfixes/<env>/<tag>`) from the deployed commit.
2. **Create or update a repository variable** (`HOTFIX_BRANCH_<ENV>`) so subsequent workflows know which branch to target.

The built-in `GITHUB_TOKEN` cannot do either: branches it creates do not trigger downstream workflow runs, and repository-variable management requires scopes the default token does not have.

**Use a dedicated bot account** (`vtuanjsorg-bot`), not a personal account.

#### Classic PAT (simpler)

Required scope: **`repo`** (covers branch creation and repository variable management).

#### Fine-grained PAT (recommended)

| Permission | Level |
|---|---|
| **Contents** | Read and write |
| **Variables** | Read and write |

Repository access: this repository only.

Store the token as a repository secret named `GH_PAT` (**Settings → Secrets and variables → Actions → New repository secret**).

---

### GitHub token for Terraform (access-control)

The access-control Terraform module manages GitHub org resources and needs a PAT with org-level permissions (the built-in `GITHUB_TOKEN` is repo-scoped only).

Required scopes: `admin:org`, `repo`

Store encrypted in `deployments/terraform/live/workspace/access-control/tokens.enc.yaml` (SOPS, cloud key).

To rotate:
```bash
sops deployments/terraform/live/workspace/access-control/tokens.enc.yaml
```

Use a dedicated bot account (`vtuanjsorg-bot`), not a personal account.

---

## Checklist

- [ ] `age-keygen` — generated local and cloud keypairs
- [ ] `.sops.yaml` — public keys added under correct path rules
- [ ] `SOPS_AGE_KEY_FILE` set in shell profile
- [ ] AWS OIDC provider created (once per account)
- [ ] `github-actions-deploy` role created and configured
- [ ] `github-actions-terraform-access-control` role created and configured
- [ ] GitHub Actions secrets and variables configured (including `BUF_TOKEN`)
- [ ] `GH_PAT` secret created (bot account, `Contents` + `Variables` write, or classic `repo` scope)
- [ ] GitHub PAT (bot account) encrypted in `tokens.enc.yaml`
