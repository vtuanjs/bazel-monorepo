# SOPS Setup Guide

How to set up SOPS encryption for secrets files. This project uses **age** keys (free, no cloud account required). GCP KMS is documented as the migration path when you need centralized key management.

---

## Option A — age (current)

age is a simple, modern encryption tool. No cloud account or billing required.

### 0. Set your variables

```bash
export KEYS_DIR=~/.config/sops/age   # store keys outside the repo
export KEY_FILE=$KEYS_DIR/vtuanjsorg.txt
```

### 1. Install age

```bash
mise install   # age is in mise.toml
```

### 2. Generate a keypair

```bash
mkdir -p $KEYS_DIR
age-keygen -o $KEY_FILE
```

Output looks like:

```
# created: 2025-01-01T00:00:00+00:00
# public key: age1xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
AGE-SECRET-KEY-1XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX
```

Keep the file safe — it contains your private key. Never commit it.

### 3. Configure SOPS

Update `.sops.yaml` with your public key:

```yaml
creation_rules:
  - path_regex: deploy/helm/values/.*\.enc\.yaml$
    age: age1xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx
```

Multiple developers: comma-separate their public keys so any of them can decrypt:

```yaml
    age: >-
      age1alice...,
      age1bob...
```

### 4. Set your private key in the environment

SOPS reads the private key from `SOPS_AGE_KEY` or from a key file via `SOPS_AGE_KEY_FILE`:

```bash
# Option A — env var (paste the AGE-SECRET-KEY-1... line)
export SOPS_AGE_KEY=$(grep 'AGE-SECRET-KEY' $KEY_FILE)

# Option B — key file (recommended for shell profile)
export SOPS_AGE_KEY_FILE=$KEY_FILE
```

Add one of these to your shell profile (`~/.zshrc` or `~/.bashrc`) so it persists across sessions.

### 5. Encrypt your first secrets file

```bash
# Create plaintext, encrypt, commit the encrypted version
cat > /tmp/secrets.yaml <<EOF
database:
  url: postgresql://user:password@host:5432/dbname
EOF

sops --encrypt /tmp/secrets.yaml \
  > deploy/helm/values/develop/payments/secrets.enc.yaml

git add deploy/helm/values/develop/payments/secrets.enc.yaml
```

### 6. Edit an encrypted file

```bash
sops deploy/helm/values/develop/payments/secrets.enc.yaml
# opens in $EDITOR, re-encrypts on save
```

### 7. Add a team member

1. Get their age public key (`age1...`)
2. Add it to `.sops.yaml` (comma-separated)
3. Re-encrypt all secrets files so the new key can decrypt them:

```bash
sops updatekeys deploy/helm/values/develop/payments/secrets.enc.yaml
sops updatekeys deploy/helm/values/develop/identity/secrets.enc.yaml
```

### 8. K8s and CI

Store the age private key as a CI secret variable named `SOPS_AGE_KEY`. The deploy script and `just helm-secret` read it automatically to create the K8s Secret.

```bash
# CI/CD stores the private key in the K8s Secret alongside the encrypted file
just helm-secret develop payments   # requires SOPS_AGE_KEY in environment
```

---

## Option B — GCP KMS (migration path)

Use when you want centralized key management, audit logs, and Workload Identity (no private key to distribute). Requires GCP billing (~$0.06/month per key).

### Prerequisites

- GCP project with billing enabled
- `gcloud` CLI authenticated

### 0. Set your variables

```bash
export PROJECT_ID=vtuanjsorg
export REGION=global
export KEYRING=sops
export KEY=sops-key
export DEV_ACCOUNT=vantuan130393@gmail.com
export CI_SA=github-actions@${PROJECT_ID}.iam.gserviceaccount.com
```

### 1. Enable APIs and create the key

```bash
gcloud services enable cloudkms.googleapis.com iam.googleapis.com \
  iamcredentials.googleapis.com --project=$PROJECT_ID

gcloud kms keyrings create $KEYRING --location=$REGION --project=$PROJECT_ID

gcloud kms keys create $KEY \
  --location=$REGION --keyring=$KEYRING \
  --purpose=encryption --project=$PROJECT_ID
```

### 2. Grant access

```bash
# Developer
gcloud kms keys add-iam-policy-binding $KEY \
  --location=$REGION --keyring=$KEYRING --project=$PROJECT_ID \
  --member="user:$DEV_ACCOUNT" \
  --role="roles/cloudkms.cryptoKeyEncrypterDecrypter"

# CI service account
gcloud kms keys add-iam-policy-binding $KEY \
  --location=$REGION --keyring=$KEYRING --project=$PROJECT_ID \
  --member="serviceAccount:$CI_SA" \
  --role="roles/cloudkms.cryptoKeyEncrypterDecrypter"
```

### 3. Update .sops.yaml

```yaml
creation_rules:
  - path_regex: deploy/helm/values/.*\.enc\.yaml$
    gcp_kms: projects/vtuanjsorg/locations/global/keyRings/sops/cryptoKeys/sops-key
```

### 4. Re-encrypt existing secrets files

```bash
sops updatekeys deploy/helm/values/develop/payments/secrets.enc.yaml
sops updatekeys deploy/helm/values/develop/identity/secrets.enc.yaml
```

### 5. Remove age from Helm and CI

- Remove `SOPS_AGE_KEY` from `deploy/helm/charts/service/templates/deployment.yaml`
- Remove `age-key` from the K8s Secret in `helm-secret` Justfile recipe and `deploy-service.sh`
- Delete the `SOPS_AGE_KEY` CI secret variable
- Configure Workload Identity for K8s pods (see `docs/setup-ci-secrets.md`)

### Multi-org laptops

If you have multiple GCP accounts, set `GOOGLE_APPLICATION_CREDENTIALS` to a project-specific service account key file rather than using the shared ADC:

```bash
export GOOGLE_APPLICATION_CREDENTIALS=~/.config/gcloud/keys/${PROJECT_ID}-dev.json
```

---

## Checklist — age setup (current)

- [ ] `mise install` (installs age)
- [ ] `age-keygen -o ~/.config/sops/age/vtuanjsorg.txt`
- [ ] Add public key to `.sops.yaml`
- [ ] Add `export SOPS_AGE_KEY_FILE=~/.config/sops/age/vtuanjsorg.txt` to shell profile
- [ ] Encrypt `develop/*/secrets.enc.yaml` files
- [ ] Add `SOPS_AGE_KEY` (private key) to GitHub Actions secrets

## Checklist — GCP KMS migration (when ready)

- [ ] Enable billing on GCP project
- [ ] Create KMS keyring and key
- [ ] Grant IAM access to developers and CI SA
- [ ] Update `.sops.yaml` to `gcp_kms`
- [ ] `sops updatekeys` on all `secrets.enc.yaml` files
- [ ] Remove age key from K8s Secrets and CI variables
- [ ] Set up Workload Identity for K8s pods
