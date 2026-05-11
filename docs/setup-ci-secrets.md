# CI Secrets Setup

Configure these secrets and variables in your GitHub repository settings before the deploy pipeline will work.

---

## Required secrets

### `SOPS_AGE_KEY`
- **Type:** Repository secret
- **Value:** The age private key string (`AGE-SECRET-KEY-1...`)
- **Used for:** Decrypting `.env.enc` files at deploy time via `helm-secret.sh`
- **How to get:** Copy the private key line from `~/.config/sops/age/vtuanjsorg.txt`

### `GITHUB_TOKEN`
- Automatically provided by GitHub Actions
- Needs `contents: read` and `id-token: write` scopes (set in the workflow)

---

## Required variables

### `DEPLOY_ROLE`
- **Type:** Repository variable
- **Value:** AWS IAM role ARN assumed by GitHub Actions via OIDC
- **Example:** `arn:aws:iam::123456789012:role/github-actions-deploy`
- **Permissions needed:** ECR push, EKS access (`eks:DescribeCluster`)

### `CLOUD_KUBE_CONTEXT`
- **Type:** Repository variable
- **Value:** The kubectl context name for the cloud cluster
- **Example:** `arn:aws:eks:us-east-1:123456789012:cluster/vtuanjsorg`
- **Used for:** `deploy-service.sh` and `helm-secret.sh` to target the correct cluster

---

## Setting up AWS OIDC for GitHub Actions

Allows GitHub Actions to authenticate to AWS without storing long-lived credentials.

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

# Attach permissions (ECR push + EKS access)
aws iam attach-role-policy \
  --role-name github-actions-deploy \
  --policy-arn arn:aws:iam::aws:policy/AmazonEC2ContainerRegistryPowerUser

aws iam attach-role-policy \
  --role-name github-actions-deploy \
  --policy-arn arn:aws:iam::aws:policy/AmazonEKSClusterPolicy
```

The role ARN to put in `DEPLOY_ROLE`:
```
arn:aws:iam::<AWS_ACCOUNT_ID>:role/github-actions-deploy
```

---

## SOPS age key

The `SOPS_AGE_KEY` secret is used by `helm-secret.sh` to decrypt `.env.enc` files and push them as K8s Secrets at deploy time:

```bash
# helm-secret.sh decrypts deploy/helm/values/<cluster>/<namespace>/<service>/.env.enc
# → K8s Secret named <service>-secrets in the target namespace
sops --decrypt --input-type dotenv --output-type dotenv \
  deploy/helm/values/cloud/prod/payments/.env.enc > /tmp/secrets.env

kubectl create secret generic payments-secrets \
  --from-env-file=/tmp/secrets.env \
  --namespace prod \
  --dry-run=client -o yaml | kubectl apply -f -
```

Decryption happens in CI, not in the pod. The K8s Secret holds plain env vars; the age private key is never stored in the cluster. See [config-and-secrets.md](./config-and-secrets.md) for the full secrets flow.

For SOPS developer setup (generating keypairs, encrypting files, adding team members), see [setup-gcp-kms-sops.md](./setup-gcp-kms-sops.md).

---

## Required GitHub environment

The deploy job targets the `prod` namespace by default. Create a `prod` environment in:
**Settings → Environments → New environment → prod**

Add manual approval gates for production deployments.
