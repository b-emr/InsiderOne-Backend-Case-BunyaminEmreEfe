# CI/CD and GHCR deployment evidence

Track A deliverable: GitHub Actions builds and scans the API image, publishes to GHCR, and minikube on EC2 deploys via Helm with a working public URL.

| Field | Value |
|-------|--------|
| **Track** | Track A — minikube on EC2 |
| **Workflow** | [`.github/workflows/ci.yml`](../../.github/workflows/ci.yml) |
| **GHCR image (deployed)** | `ghcr.io/b-emr/insider-league-api:latest` |
| **Public URL** | [http://51.20.68.60](http://51.20.68.60) |
| **EC2 host** | `ubuntu@ip-172-31-23-79` |
| **Ingress host (in-cluster)** | `league-api.dev.local` |

## GitHub Actions workflow summary

| Trigger | Go test | Docker build | Trivy scan | Push to GHCR |
|---------|---------|--------------|------------|--------------|
| `pull_request` | Yes | Yes (load local) | Yes | No |
| Push to `main` | Yes | Yes | Yes | Yes |
| Tag `v*` | Yes | Yes | Yes | Yes |

Pipeline jobs:

1. **Go test** — `go mod download`, `go test ./...` (Go version from `go.mod`).
2. **Docker build** — multi-stage `Dockerfile` with `VERSION`, `COMMIT`, `BUILD_TIME` build args.
3. **Trivy scan** — official container before push:

```bash
docker run --rm \
  -v /var/run/docker.sock:/var/run/docker.sock \
  aquasec/trivy:latest \
  image --exit-code 1 --severity HIGH,CRITICAL --ignore-unfixed \
  ghcr.io/b-emr/insider-league-api:<git-sha>
```

4. **GHCR push** — only after a successful scan, on `main` or version tags.

**Status:** CI workflow is green on GitHub Actions.

## GHCR image name

Published images:

```text
ghcr.io/b-emr/insider-league-api:<git-sha>   # every main/tag build
ghcr.io/b-emr/insider-league-api:latest      # main branch
ghcr.io/b-emr/insider-league-api:<tag>       # version tags (e.g. v1.0.0)
```

Deployed image on EC2 (verified):

```text
ghcr.io/b-emr/insider-league-api:latest
```

## Trivy scan behavior

- Uses **`aquasec/trivy:latest`** Docker image (not the GitHub Action).
- Scans the **locally built** image before GHCR push.
- **Fails the workflow** on **HIGH** or **CRITICAL** vulnerabilities (`--exit-code 1`, `--ignore-unfixed`).
- Vulnerable images are not pushed to GHCR.

## Why the GHCR package is public

For this DevOps case lab, the GHCR package **`insider-league-api`** is set to **public** so that:

- minikube on EC2 can **`pull`** the image without configuring `imagePullSecrets`.
- Helm deploy stays simple (`imagePullPolicy: Always`, no registry credentials on the node).

In a production environment, the package would typically remain **private** and use a read-only PAT or cluster pull secret instead.

## Helm deployment (GHCR image)

Example command used on EC2 (after PostgreSQL is deployed and migrations applied):

```bash
helm upgrade --install league-api ./charts/league-api \
  -f ./charts/league-api/values-dev.yaml \
  --set image.repository=ghcr.io/b-emr/insider-league-api \
  --set image.tag=latest \
  --set imagePullPolicy=Always \
  --set secret.databaseUrl='postgres://league:league@league-postgres:5432/league?sslmode=disable'
```

Adjust `secret.databaseUrl` for your in-cluster Postgres service name and credentials.

## Deployment verification (EC2 lab outputs)

Captured on `ubuntu@ip-172-31-23-79` after Helm upgrade (revision 4).

### Deployment image

```bash
kubectl get deployment league-api -o jsonpath='{.spec.template.spec.containers[0].image}'
```

```text
ghcr.io/b-emr/insider-league-api:latest
```

### Rollout status

```bash
kubectl rollout status deployment/league-api
```

```text
deployment "league-api" successfully rolled out
```

### Pods

```bash
kubectl get pods
```

```text
NAME                               READY   STATUS    RESTARTS   AGE
league-api-84f497d8c4-vd2gx        1/1     Running   0          18m
league-postgres-858bf4bd6-qzmq6    1/1     Running   0          8h
```

### Services

```bash
kubectl get svc
```

```text
NAME              TYPE        CLUSTER-IP      EXTERNAL-IP   PORT(S)    AGE
kubernetes        ClusterIP   10.96.0.1       <none>        443/TCP    9h
league-api        ClusterIP   10.109.x.x      <none>        80/TCP     8h
league-postgres   ClusterIP   10.110.x.x      <none>        5432/TCP   8h
```

### Ingress

```bash
kubectl get ingress -o wide
```

```text
NAME         CLASS   HOSTS                  ADDRESS        PORTS   AGE
league-api   nginx   league-api.dev.local   192.168.49.2   80      8h
```

### Helm releases

```bash
helm list
```

```text
NAME        NAMESPACE   REVISION   UPDATED                                 STATUS     CHART              APP VERSION
league-api  default     4          Sun May 24 22:30:54 2026 UTC            deployed   league-api-0.1.0   1.0.0
```

```bash
helm history league-api
```

```text
REVISION   UPDATED                   STATUS       CHART              APP VERSION   DESCRIPTION
1          ...                       superseded   league-api-0.1.0   1.0.0         Install complete
...
4          Sun May 24 22:30:54 2026  deployed     league-api-0.1.0   1.0.0         Upgrade complete
```

### In-cluster curl (minikube ingress)

```bash
curl -H "Host: league-api.dev.local" "http://$(minikube ip)/ping"
```

```text
pong
```

### Host Nginx loopback (EC2)

```bash
curl http://localhost/ping
```

```text
pong
```

## Public URL verification

Traffic path: **Internet → EC2 :80 (Nginx) → minikube ingress → Ingress → Service → Pod**.

```bash
curl http://51.20.68.60/ping
```

```text
pong
```

Additional checks:

| URL | Expected |
|-----|----------|
| `http://51.20.68.60/healthz` | `{"status":"ok",...}` |
| `http://51.20.68.60/` | League UI |
| `http://51.20.68.60/version` | JSON release metadata |

See also [public-url.md](public-url.md) for Nginx reverse-proxy configuration.

## Related docs

- [EC2 bootstrap evidence](ec2-bootstrap.md)
- [Public URL / Nginx evidence](public-url.md)
- [README — CI/CD](../../README.md#cicd-github-actions)
