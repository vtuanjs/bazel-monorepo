# AWS Authentication Setup

Two auth modes are supported — same Terraform code, different credential source:

| Context | Method | Credential lifetime |
|---|---|---|
| CI (GitHub Actions) | OIDC → `AssumeRoleWithWebIdentity` | 1 hour (auto-rotated) |
| Local | `aws login` (browser) → STS token | ~1 hour |

Install: `brew install awscli`

---

## 1. One-time AWS setup (do this once per account)

### 1a. Create the OIDC identity provider

```bash
aws iam create-open-id-connect-provider \
  --url https://token.actions.githubusercontent.com \
  --client-id-list sts.amazonaws.com \
  --thumbprint-list 6938fd4d98bab03faadb97b34396831e3780aea1
```

Verify:
```bash
aws iam list-open-id-connect-providers
```

### 1b. Create the IAM role for GitHub Actions

```bash
AWS_ACCOUNT_ID=$(aws sts get-caller-identity --query Account --output text)
REPO="vtuanjsorg/bazel"

cat > /tmp/trust-policy.json <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {
        "Federated": "arn:aws:iam::${AWS_ACCOUNT_ID}:oidc-provider/token.actions.githubusercontent.com"
      },
      "Action": "sts:AssumeRoleWithWebIdentity",
      "Condition": {
        "StringLike": {
          "token.actions.githubusercontent.com:sub": "repo:${REPO}:*"
        },
        "StringEquals": {
          "token.actions.githubusercontent.com:aud": "sts.amazonaws.com"
        }
      }
    }
  ]
}
EOF

aws iam create-role \
  --role-name github-actions-terraform-access-control \
  --assume-role-policy-document file:///tmp/trust-policy.json \
  --description "Assumed by GitHub Actions via OIDC to run Terraform access-control workspace"
```

### 1c. Create and attach the permissions policy

```bash
cat > /tmp/terraform-access-control-policy.json <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "TerraformStateS3",
      "Effect": "Allow",
      "Action": [
        "s3:GetObject",
        "s3:PutObject",
        "s3:DeleteObject",
        "s3:ListBucket",
        "s3:GetBucketVersioning",
        "s3:GetEncryptionConfiguration"
      ],
      "Resource": [
        "arn:aws:s3:::vtuanjsorg-tf-state-development",
        "arn:aws:s3:::vtuanjsorg-tf-state-development/*"
      ]
    },
    {
      "Sid": "TerraformStateDynamoDB",
      "Effect": "Allow",
      "Action": [
        "dynamodb:GetItem",
        "dynamodb:PutItem",
        "dynamodb:DeleteItem",
        "dynamodb:DescribeTable"
      ],
      "Resource": "arn:aws:dynamodb:us-east-1:*:table/vtuanjsorg-tf-locks"
    },
    {
      "Sid": "IAMUsers",
      "Effect": "Allow",
      "Action": [
        "iam:CreateUser",
        "iam:DeleteUser",
        "iam:GetUser",
        "iam:TagUser",
        "iam:UntagUser",
        "iam:ListUserTags"
      ],
      "Resource": "arn:aws:iam::*:user/access-control/*"
    },
    {
      "Sid": "IAMGroups",
      "Effect": "Allow",
      "Action": [
        "iam:CreateGroup",
        "iam:DeleteGroup",
        "iam:GetGroup",
        "iam:UpdateGroup",
        "iam:ListGroups",
        "iam:ListGroupsForUser"
      ],
      "Resource": [
        "arn:aws:iam::*:group/access-control/squads/*",
        "arn:aws:iam::*:group/access-control/functions/*"
      ]
    },
    {
      "Sid": "IAMGroupMembership",
      "Effect": "Allow",
      "Action": [
        "iam:AddUserToGroup",
        "iam:RemoveUserFromGroup"
      ],
      "Resource": [
        "arn:aws:iam::*:user/access-control/*",
        "arn:aws:iam::*:group/access-control/squads/*",
        "arn:aws:iam::*:group/access-control/functions/*"
      ]
    }
  ]
}
EOF

aws iam create-policy \
  --policy-name terraform-access-control \
  --policy-document file:///tmp/terraform-access-control-policy.json

aws iam attach-role-policy \
  --role-name github-actions-terraform-access-control \
  --policy-arn arn:aws:iam::${AWS_ACCOUNT_ID}:policy/terraform-access-control
```

Save the role ARN — you'll need it for step 2:
```bash
aws iam get-role --role-name github-actions-terraform-access-control \
  --query Role.Arn --output text

# → arn:aws:iam::003018977029:role/github-actions-terraform-access-control
```

---

## 2. CI setup (GitHub Actions)

### 2a. Add repository variable

In **Settings → Secrets and variables → Actions → Variables**, add:

| Variable | Value |
|---|---|
| `TERRAFORM_ROLE` | `arn:aws:iam::<ACCOUNT_ID>:role/github-actions-terraform-access-control` |

### 2b. Workflow snippet

The workflow must request `id-token: write` and use `aws-actions/configure-aws-credentials`:

```yaml
jobs:
  terraform-access-control:
    runs-on: ubuntu-latest
    permissions:
      id-token: write   # required for OIDC
      contents: read

    steps:
      - uses: actions/checkout@v4

      - name: Configure AWS credentials (OIDC)
        uses: aws-actions/configure-aws-credentials@v4
        with:
          role-to-assume: ${{ vars.TERRAFORM_ROLE }}
          aws-region: us-east-1

      - name: Decrypt SOPS tokens
        env:
          SOPS_AGE_KEY: ${{ secrets.SOPS_AGE_KEY }}
        run: |
          echo "$SOPS_AGE_KEY" > /tmp/age-key.txt
          export SOPS_AGE_KEY_FILE=/tmp/age-key.txt
          # terragrunt will call sops at plan/apply time via tokens.yaml.enc

      - name: Terragrunt plan
        run: |
          terragrunt plan \
            --terragrunt-working-dir deploy/terraform/live/workspace/access-control
```

After `configure-aws-credentials` runs, the short-lived token is injected into the environment as `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, and `AWS_SESSION_TOKEN`. Terraform picks these up automatically — no explicit `access_key`/`secret_key` needed in the provider block.

---

## 3. Local usage

Authenticate via browser, then export the credentials into your shell before running Terragrunt:

```bash
aws login   # opens browser — authenticate once per session

# Extract the STS credentials directly from the login cache and export them
eval $(python3 -c "
import json, glob, os
f = glob.glob(os.path.expanduser('~/.aws/login/cache/*.json'))[0]
c = json.load(open(f))['accessToken']
print('export AWS_ACCESS_KEY_ID=' + c['accessKeyId'])
print('export AWS_SECRET_ACCESS_KEY=' + c['secretAccessKey'])
print('export AWS_SESSION_TOKEN=' + c['sessionToken'])
")

aws sts get-caller-identity  # verify

cd deploy/terraform/live/workspace/access-control
terragrunt plan
```

Root-account `aws login` tokens last ~15 minutes and botocore's advisory refresh window is also 15 minutes, so `aws configure export-credentials` immediately tries to refresh the token and fails. Reading the STS credentials directly from the cache file bypasses the broken refresh path entirely.

**If it fails after re-login**, the cache file is stale — clear it and start over:

```bash
rm ~/.aws/login/cache/*.json && aws login && eval $(python3 -c "
import json, glob, os
f = glob.glob(os.path.expanduser('~/.aws/login/cache/*.json'))[0]
c = json.load(open(f))['accessToken']
print('export AWS_ACCESS_KEY_ID=' + c['accessKeyId'])
print('export AWS_SECRET_ACCESS_KEY=' + c['secretAccessKey'])
print('export AWS_SESSION_TOKEN=' + c['sessionToken'])
")
```

---

## Summary

```
Local:  aws configure → Terraform credential chain
CI:     OIDC token → AssumeRoleWithWebIdentity → AWS_* env vars → Terraform credential chain
```

AWS credentials are never stored in `tokens.enc.yaml` or CI secrets. Only the GitHub token (for the GitHub provider) lives in `tokens.enc.yaml`.

Related docs:
- [setup-ci-secrets.md](./setup-ci-secrets.md) — SOPS age key and deploy role for EKS/ECR
- [config-and-secrets.md](./config-and-secrets.md) — SOPS encryption overview
