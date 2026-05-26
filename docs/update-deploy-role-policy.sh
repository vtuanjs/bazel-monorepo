#!/usr/bin/env bash
set -euo pipefail

AWS_ACCOUNT_ID=$(aws sts get-caller-identity --query Account --output text)
REPO="vtuanjsorg/bazel"

cat > /tmp/trust-policy.json <<EOF
{
  "Version": "2012-10-17",
  "Statement": [{
    "Effect": "Allow",
    "Principal": { "Federated": "arn:aws:iam::${AWS_ACCOUNT_ID}:oidc-provider/token.actions.githubusercontent.com" },
    "Action": "sts:AssumeRoleWithWebIdentity",
    "Condition": {
      "StringLike": { "token.actions.githubusercontent.com:sub": "repo:${REPO}:ref:refs/heads/develop" },
      "StringEquals": { "token.actions.githubusercontent.com:aud": "sts.amazonaws.com" }
    }
  }]
}
EOF

aws iam update-assume-role-policy \
  --role-name github-actions-deploy \
  --policy-document file:///tmp/trust-policy.json

echo "Done. Verifying:"
aws iam get-role --role-name github-actions-deploy \
  --query 'Role.AssumeRolePolicyDocument'
