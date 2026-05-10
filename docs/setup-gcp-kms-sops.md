# SOPS Setup Guide

How to set up SOPS encryption for `.env.enc` files. This project uses **age** keys (free, no cloud account required). GCP KMS is documented as the migration path when you need centralized key management.

---

## Option A — age (current)

### 0. Set your variables

```bash
export KEYS_DIR=~/.config/sops/age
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

Output:
```
# created: 2025-01-01T00:00:00+00:00
# public key: age1xxxxxxxx...
AGE-SECRET-KEY-1XXXXXXXX...
```

Never commit this file.

### 3. Configure SOPS

Add your public key to `.sops.yaml`:

```yaml
creation_rules:
  - path_regex: apps/.*\.env\.enc$
    age: age1xxxxxxxx...
  - path_regex: deploy/helm/values/.*\.env\.enc$
    age: age1xxxxxxxx...
```

Multiple developers — comma-separate their public keys:

```yaml
    age: >-
      age1alice...,
      age1bob...
```

### 4. Set your private key in the environment

```bash
# Recommended — add to shell profile
export SOPS_AGE_KEY_FILE=$KEY_FILE
```

### 5. Encrypt a new `.env.enc` file

```bash
# Write plaintext YAML, then encrypt in-place
cat > apps/payments/.env.enc <<EOF
ENV: local
DATABASE_URL: postgresql://user:password@host:5432/dbname
EOF

sops --encrypt --input-type yaml --output-type yaml apps/payments/.env.enc \
  > /tmp/enc.yaml && mv /tmp/enc.yaml apps/payments/.env.enc
```

### 6. Edit an encrypted file

```bash
sops apps/payments/.env.enc
# opens decrypted in $EDITOR, re-encrypts on save
```

### 7. Add a team member

1. Get their age public key
2. Add it to `.sops.yaml` (comma-separated)
3. Re-encrypt all files so the new key can decrypt them:

```bash
for f in apps/*/.env.enc deploy/helm/values/*/*/.env.enc; do
  sops updatekeys "$f"
done
```

### 8. CI/CD

Store the age private key as a GitHub Actions secret named `SOPS_AGE_KEY` (the full `AGE-SECRET-KEY-1...` line). The deploy script writes it to a temp file and sets `SOPS_AGE_KEY_FILE` automatically — no changes needed in the workflow.

---

## Option B — GCP KMS (migration path)

Use when you want centralized key management, audit logs, and Workload Identity.

### 1. Enable APIs and create the key

```bash
export PROJECT_ID=vtuanjsorg
export REGION=global
export KEYRING=sops
export KEY=sops-key

gcloud services enable cloudkms.googleapis.com --project=$PROJECT_ID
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
  --member="user:you@example.com" \
  --role="roles/cloudkms.cryptoKeyEncrypterDecrypter"

# CI service account
gcloud kms keys add-iam-policy-binding $KEY \
  --location=$REGION --keyring=$KEYRING --project=$PROJECT_ID \
  --member="serviceAccount:github-actions@${PROJECT_ID}.iam.gserviceaccount.com" \
  --role="roles/cloudkms.cryptoKeyEncrypterDecrypter"
```

### 3. Update .sops.yaml

```yaml
creation_rules:
  - path_regex: apps/.*\.env\.enc$
    gcp_kms: projects/vtuanjsorg/locations/global/keyRings/sops/cryptoKeys/sops-key
  - path_regex: deploy/helm/values/.*\.env\.enc$
    gcp_kms: projects/vtuanjsorg/locations/global/keyRings/sops/cryptoKeys/sops-key
```

### 4. Re-encrypt existing files

```bash
for f in apps/*/.env.enc deploy/helm/values/*/*/.env.enc; do
  sops updatekeys "$f"
done
```

### 5. Remove age from CI

- Delete the `SOPS_AGE_KEY` GitHub Actions secret
- The deploy script will pick up GCP credentials automatically via Workload Identity

---

## Checklist — age setup

- [ ] `mise install` (installs age)
- [ ] `age-keygen -o ~/.config/sops/age/vtuanjsorg.txt`
- [ ] Add public key to `.sops.yaml`
- [ ] Add `export SOPS_AGE_KEY_FILE=~/.config/sops/age/vtuanjsorg.txt` to shell profile
- [ ] Encrypt `apps/*/` and `deploy/helm/values/develop/*/` `.env.enc` files
- [ ] Add `SOPS_AGE_KEY` (private key) to GitHub Actions secrets

## Checklist — GCP KMS migration

- [ ] Enable billing and create KMS key
- [ ] Grant IAM access to developers and CI service account
- [ ] Update `.sops.yaml` to `gcp_kms`
- [ ] `sops updatekeys` on all `.env.enc` files
- [ ] Delete `SOPS_AGE_KEY` CI secret
