# SOPS Setup Guide

How to set up SOPS encryption for `.env.enc` files. This project uses **age** keys (free, no cloud account required).

---

### 0. Set your variables

```bash
export KEYS_DIR=~/.config/sops/age
export KEY_FILE=$KEYS_DIR/keys.txt
```

### 1. Install age

```bash
mise install   # age is in mise.toml
```

### 2. Generate keypairs

This project uses **two keys**: one for local dev and one for cloud. Generate both, or add a second key if you already have one.

```bash
mkdir -p $KEYS_DIR

# Local dev key (used for apps/*.env.enc and local Helm values)
age-keygen -o $KEYS_DIR/local.txt

# Cloud key (used for cloud Helm values and CI/CD)
age-keygen -o $KEYS_DIR/cloud.txt
```

Output from each:
```
# created: 2025-01-01T00:00:00+00:00
# public key: age1xxxxxxxx...
AGE-SECRET-KEY-1XXXXXXXX...
```

Never commit these files.

**Admin setup — combine both keys into one file** so a single `SOPS_AGE_KEY_FILE` can decrypt everything:

```bash
cat $KEYS_DIR/local.txt $KEYS_DIR/cloud.txt > $KEY_FILE
```

SOPS tries each key in the file until one succeeds, so the combined file works for all paths.

### 3. Configure SOPS

`.sops.yaml` is already configured with path-based rules. If you generated new keys, update the public keys:

```yaml
creation_rules:
  # Local app secrets and local Helm values — local key
  - path_regex: apps/.*\.env\.enc$
    age: age1<local-pubkey>
  - path_regex: deploy/helm/values/local/.*
    age: age1<local-pubkey>

  # Terraform live secrets — cloud key
  - path_regex: deploy/terraform/live/.*\.enc\.yaml$
    age: age1<cloud-pubkey>

  # Cloud Helm values — cloud key
  - path_regex: deploy/helm/values/cloud/.*
    age: age1<cloud-pubkey>
```

Multiple developers — comma-separate their public keys under the same rule:

```yaml
    age: >-
      age1alice...,
      age1bob...
```

### 4. Set your private key in the environment

```bash
# Recommended — add to shell profile
# Use the combined file if you need access to both local and cloud secrets (admin)
export SOPS_AGE_KEY_FILE=$KEY_FILE

# Or use a single key file if you only need one environment
export SOPS_AGE_KEY_FILE=$KEYS_DIR/local.txt   # local dev only
export SOPS_AGE_KEY_FILE=$KEYS_DIR/cloud.txt   # cloud only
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

Store each private key as a separate GitHub Actions secret:

| Secret name | Key file | Used for |
|---|---|---|
| `SOPS_AGE_KEY_LOCAL` | `local.txt` | Decrypting `apps/*.env.enc` and local Helm values |
| `SOPS_AGE_KEY_CLOUD` | `cloud.txt` | Decrypting cloud Helm values during deploy, and Terraform secrets (`deploy/terraform/live/**/*.enc.yaml`) |

The deploy script reads `SOPS_AGE_KEY` (the full `AGE-SECRET-KEY-1...` line) and sets `SOPS_AGE_KEY_FILE` automatically. Pass whichever key the job needs:

```yaml
- name: Decrypt cloud secrets
  env:
    SOPS_AGE_KEY: ${{ secrets.SOPS_AGE_KEY_CLOUD }}
  run: just decrypt-env payments
```

The `access-control` Terraform job uses the same cloud key to decrypt `tokens.enc.yaml` (stored as `SOPS_AGE_KEY` in CI):

```yaml
- name: Apply access-control
  env:
    SOPS_AGE_KEY: ${{ secrets.SOPS_AGE_KEY }}
  run: terragrunt apply --auto-approve --working-dir=deploy/terraform/live/workspace/access-control
```

---

## Checklist

- [ ] `mise install` (installs age)
- [ ] `age-keygen -o ~/.config/sops/age/local.txt` (local dev key)
- [ ] `age-keygen -o ~/.config/sops/age/cloud.txt` (cloud key)
- [ ] `cat ~/.config/sops/age/local.txt ~/.config/sops/age/cloud.txt > ~/.config/sops/age/keys.txt` (admin combined file)
- [ ] Add public keys to `.sops.yaml` under the correct path rules
- [ ] Add `export SOPS_AGE_KEY_FILE=~/.config/sops/age/keys.txt` to shell profile
- [ ] Encrypt `apps/*/` `.env.enc` files with the local key
- [ ] Encrypt `deploy/helm/values/cloud/*/` files with the cloud key
- [ ] Add `SOPS_AGE_KEY_LOCAL` and `SOPS_AGE_KEY_CLOUD` to GitHub Actions secrets
- [ ] Ensure `SOPS_AGE_KEY_CLOUD` is also set for the `access-control` Terraform job (same cloud key)
