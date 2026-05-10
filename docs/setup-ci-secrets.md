# CI Secrets Setup

Configure these secrets and variables in your GitHub repository settings before the deploy pipeline will work.

---

## Required secrets

### `GCP_WORKLOAD_IDENTITY_PROVIDER`
- **Type:** Repository variable
- **Value:** Workload Identity Provider resource name
- **Example:** `projects/123456789/locations/global/workloadIdentityPools/github/providers/github`
- **Used for:** Keyless authentication from GitHub Actions to GCP (no long-lived keys)

### `GCP_SERVICE_ACCOUNT`
- **Type:** Repository variable
- **Value:** GCP service account email used by CI/CD
- **Example:** `github-actions@vtuanjsorg.iam.gserviceaccount.com`
- **Permissions needed:** Artifact Registry Writer, GKE access

### `SOPS_AGE_KEY`
- **Type:** Repository secret
- **Value:** The age private key string (`AGE-SECRET-KEY-1...`)
- **Used for:** Encrypting/decrypting `secrets.enc.yaml` files in the deploy pipeline
- **How to get:** Copy the private key line from `~/.config/sops/age/vtuanjsorg.txt`

### `KUBECONFIG` or GKE access
- Use `google-github-actions/get-gke-credentials` action with Workload Identity
- The service account needs `roles/container.developer` on the GKE cluster

### `GITHUB_TOKEN`
- Automatically provided by GitHub Actions
- Needs `contents: read` and `id-token: write` scopes (set in the workflow)

---

## Setting up GCP Workload Identity Federation

Allows GitHub Actions to authenticate to GCP without storing a service account key.

```bash
PROJECT_ID=vtuanjsorg
PROJECT_NUMBER=$(gcloud projects describe $PROJECT_ID --format="value(projectNumber)")

# Create Workload Identity Pool
gcloud iam workload-identity-pools create github \
  --location=global \
  --project=$PROJECT_ID \
  --display-name="GitHub Actions"

# Create Provider
gcloud iam workload-identity-pools providers create-oidc github \
  --location=global \
  --project=$PROJECT_ID \
  --workload-identity-pool=github \
  --issuer-uri="https://token.actions.githubusercontent.com" \
  --attribute-mapping="google.subject=assertion.sub,attribute.repository=assertion.repository" \
  --attribute-condition="assertion.repository=='vtuanjsorg/bazel'"

# Bind to service account
gcloud iam service-accounts add-iam-policy-binding \
  github-actions@$PROJECT_ID.iam.gserviceaccount.com \
  --project=$PROJECT_ID \
  --role="roles/iam.workloadIdentityUser" \
  --member="principalSet://iam.googleapis.com/projects/${PROJECT_NUMBER}/locations/global/workloadIdentityPools/github/attribute.repository/vtuanjsorg/bazel"
```

The provider resource name to put in `GCP_WORKLOAD_IDENTITY_PROVIDER`:
```
projects/<PROJECT_NUMBER>/locations/global/workloadIdentityPools/github/providers/github
```

---

## SOPS age key

The `SOPS_AGE_KEY` secret is used by the deploy script to decrypt `.env.enc` files at deploy time:

```bash
# deploy-service.sh decrypts .env.enc → flat dotenv → K8s Secret
sops --decrypt --input-type yaml --output-type yaml \
  deploy/helm/values/develop/payments/.env.enc | yq -o=props | sed 's/ = /=/' > /tmp/secrets.env

kubectl create secret generic payments-secrets \
  --from-env-file=/tmp/secrets.env \
  --namespace production \
  --dry-run=client -o yaml | kubectl apply -f -
```

Decryption happens in CI, not in the pod. The K8s Secret holds plain env vars; the age private key is never stored in the cluster. See [config-and-secrets.md](./config-and-secrets.md) for the full secrets flow.

For SOPS developer setup (generating keypairs, encrypting files, adding team members), see [setup-gcp-kms-sops.md](./setup-gcp-kms-sops.md).

---

## Required GitHub environment

The deploy job targets the `develop` environment. Create it in:
**Settings → Environments → New environment → develop**

Add manual approval gates for production deployments.
