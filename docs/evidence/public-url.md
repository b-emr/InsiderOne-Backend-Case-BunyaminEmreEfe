# Track A — Public URL evidence (production-like exposure)

Track A delivers a **public HTTP endpoint** on AWS EC2 without using `kubectl port-forward` as the final access path. The app is deployed with Helm to minikube; Kubernetes **Ingress** routes traffic by host `league-api.dev.local`; **host Nginx** on EC2 forwards public port **80** to the minikube ingress controller.

| Field | Value |
|-------|--------|
| **Track** | Track A — minikube on EC2 |
| **Ingress host (in-cluster)** | `league-api.dev.local` |
| **Final public URL** | `http://<EC2_PUBLIC_IP>` |
| **Debug-only access** | `kubectl port-forward` (not used in production-like demo) |

## Final public URL

```text
http://<EC2_PUBLIC_IP>
```

Replace `<EC2_PUBLIC_IP>` with the instance’s public IPv4 from the AWS console or `curl -s ifconfig.me` on the EC2 host.

Example endpoints:

| URL | Expected |
|-----|----------|
| `http://<EC2_PUBLIC_IP>/ping` | `pong` |
| `http://<EC2_PUBLIC_IP>/healthz` | `{"status":"ok",...}` |
| `http://<EC2_PUBLIC_IP>/` | Static league UI |
| `http://<EC2_PUBLIC_IP>/api/v1/league/state` | League JSON |

## Traffic flow

```text
Internet / browser
    │
    ▼
EC2 security group :80
    │
    ▼
Host Nginx (Ubuntu on EC2, listens :80)
    │  proxy_pass http://<minikube-ip>
    │  Host: league-api.dev.local
    ▼
minikube ingress controller (ingress-nginx)
    │
    ▼
Kubernetes Ingress (host: league-api.dev.local, path: /)
    │
    ▼
Service league-api (ClusterIP :80 → pod :8080)
    │
    ▼
Pod(s) — Go API + static UI
```

Mermaid overview:

```mermaid
flowchart LR
  Client[Client browser] --> SG[EC2 :80]
  SG --> Nginx[Host Nginx]
  Nginx --> MinikubeIP[minikube ingress IP]
  MinikubeIP --> IngCtrl[ingress-nginx]
  IngCtrl --> Ing[Ingress league-api.dev.local]
  Ing --> Svc[Service league-api]
  Svc --> Pod[API pod :8080]
```

## Why not `kubectl port-forward`?

`kubectl port-forward svc/league-api 8080:80` binds a local port on the machine where kubectl runs. It is useful for **debugging** on EC2 or a laptop but:

- Does not expose the app on the EC2 **public** IP
- Stops when the port-forward process exits
- Is not suitable as the Track A **final** public demo URL

The production-like Track A path is: **security group :80 → host Nginx → minikube ingress → Ingress → Service → Pod**.

## Prerequisites

1. [EC2 minikube bootstrap](ec2-bootstrap.md) completed (`ingress` addon enabled).
2. Helm release installed with ingress enabled (`values-dev.yaml` → `league-api.dev.local`).
3. EC2 security group allows inbound **TCP 80** (restrict SSH 22 to your IP).
4. Host Nginx installed on EC2 (`sudo apt install -y nginx`).

## Get minikube ingress IP

On the EC2 instance:

```bash
minikube ip
# Example output: 192.168.49.2
```

Use this address as `<minikube-ip>` in the Nginx `proxy_pass` directive.

## Host Nginx configuration

Create a site config (example: `/etc/nginx/sites-available/league-api`):

```nginx
server {
    listen 80 default_server;
    listen [::]:80 default_server;
    server_name _;

    location / {
        proxy_pass http://<minikube-ip>;
        proxy_set_header Host league-api.dev.local;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

Enable and reload:

```bash
sudo ln -sf /etc/nginx/sites-available/league-api /etc/nginx/sites-enabled/league-api
sudo rm -f /etc/nginx/sites-enabled/default   # if it conflicts on port 80
sudo nginx -t && sudo systemctl reload nginx
```

The **`Host: league-api.dev.local`** header is required so the in-cluster Ingress rule (from Helm `values-dev.yaml`) matches the request.

## Evidence commands

Run on EC2 after Helm install and Nginx setup. Paste outputs below for submission.

### `kubectl get ingress -o wide`

```bash
kubectl get ingress -o wide
```

```text
# Paste output here, e.g.:
# NAME        CLASS   HOSTS                  ADDRESS        PORTS   AGE
# league-api  nginx   league-api.dev.local   192.168.49.2   80      5m
```

### Ingress path via minikube IP (in-cluster routing)

```bash
curl -sS -H "Host: league-api.dev.local" "http://$(minikube ip)/ping"
```

```text
# Expected: pong
# Paste output here:
```

### Host Nginx loopback (EC2)

```bash
curl -sS http://localhost/ping
curl -sS http://localhost/healthz
```

```text
# Paste output here:
```

### Public URL (your laptop / outside EC2)

```bash
curl -sS "http://<EC2_PUBLIC_IP>/ping"
curl -sS "http://<EC2_PUBLIC_IP>/healthz"
```

```text
# Paste output here:
```

### Debug only (not final exposure)

```bash
# Optional — verify Service without Nginx; do not document as public URL
kubectl port-forward svc/league-api 8080:80
curl http://127.0.0.1:8080/ping
```

This confirms the pod/Service layer only. Track A public access must use **Nginx on :80**, not port-forward.

## Security notes

- Open **port 80** in the security group only for the demo window.
- Keep **SSH (22)** restricted to your IP.
- Do not commit real `DATABASE_URL` or TLS private keys.

## Cost cleanup reminders

After the demo:

- **Terminate** the EC2 instance when finished.
- **Release** unused **Elastic IP** addresses.
- **Delete** orphaned **EBS volumes** if instances were removed without volume cleanup.

## Related docs

- [EC2 bootstrap evidence](ec2-bootstrap.md)
- [README — Track A public exposure](../../README.md#track-a--public-url-nginx-reverse-proxy)
- [Helm chart](../../charts/league-api/)
