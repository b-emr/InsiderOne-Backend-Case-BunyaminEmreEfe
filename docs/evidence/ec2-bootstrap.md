# EC2 minikube bootstrap evidence

Track A deliverable: reproducible minikube cluster on AWS EC2 after running `scripts/ec2-bootstrap.sh`.

| Field | Value |
|-------|--------|
| **Track** | Track A — minikube on EC2 |
| **Host OS** | Ubuntu **24.04** |
| **Bootstrap script** | `scripts/ec2-bootstrap.sh` |
| **minikube memory override** | `MINIKUBE_MEMORY=1800` (small EC2 instance memory limit) |
| **Instance** | `ubuntu@ip-172-31-23-79` (example lab host) |
| **Date captured** | 2026 (DevOps case lab) |

## Bootstrap command

```bash
MINIKUBE_MEMORY=1800 ./scripts/ec2-bootstrap.sh
```

Default `MINIKUBE_MEMORY=2200` was reduced to **1800** MB because the EC2 instance did not have enough free RAM for the default profile.

## `minikube status`

```text
ubuntu@ip-172-31-23-79:~/InsiderOne-Backend-Case-BunyaminEmreEfe$ minikube status
minikube
type: Control Plane
host: Running
kubelet: Running
apiserver: Running
kubeconfig: Configured
```

All control-plane components report **Running**; kubeconfig is configured for the `ubuntu` user.

## `kubectl get nodes`

```text
ubuntu@ip-172-31-23-79:~/InsiderOne-Backend-Case-BunyaminEmreEfe$ kubectl get nodes
NAME       STATUS   ROLES           AGE   VERSION
minikube   Ready    control-plane   64s   v1.35.1
```

Single-node cluster is **Ready** on Kubernetes **v1.35.1**.

## `kubectl get pods -A`

```text
ubuntu@ip-172-31-23-79:~/InsiderOne-Backend-Case-BunyaminEmreEfe$ kubectl get pods -A
NAMESPACE       NAME                                       READY   STATUS      RESTARTS      AGE
ingress-nginx   ingress-nginx-admission-create-qpm9z       0/1     Completed   0             42s
ingress-nginx   ingress-nginx-admission-patch-w6l6k        0/1     Completed   1             42s
ingress-nginx   ingress-nginx-controller-596f8778bc-pv48x  1/1     Running     0             42s
kube-system     coredns-7d764666f9-gnnsn                   1/1     Running     0             66s
kube-system     etcd-minikube                              1/1     Running     0             71s
kube-system     kube-apiserver-minikube                    1/1     Running     0             73s
kube-system     kube-controller-manager-minikube           1/1     Running     0             71s
kube-system     kube-proxy-snfzx                           1/1     Running     0             66s
kube-system     kube-scheduler-minikube                    1/1     Running     0             73s
kube-system     storage-provisioner                        1/1     Running     1 (35s ago)   69s
```

### Ingress addon notes

- **`ingress-nginx-controller`** is **Running** (`1/1`) — required for Track A HTTP routing via Ingress.
- **`ingress-nginx-admission-create`** and **`ingress-nginx-admission-patch`** show **Completed** — this is **expected** for the ingress addon; they are one-shot admission webhook setup jobs, not long-running workloads.
- Core system pods (`coredns`, `etcd`, API server, controller-manager, scheduler, kube-proxy, storage-provisioner) are **Running**.

## Outcome

Bootstrap evidence confirms:

1. minikube cluster is healthy on EC2 (Ubuntu 24.04).
2. Node is Ready.
3. Ingress controller is Running; admission jobs completed successfully.
4. Cluster is ready for the next Track A step: load API image, deploy PostgreSQL, run migrations, and `helm upgrade --install league-api`.

## Cost cleanup reminders

After the demo or lab session:

- **Terminate** the EC2 instance when it is no longer needed.
- **Release** any unused **Elastic IP** (attached EIPs are free; unattached EIPs incur charges).
- **Delete** unused **EBS volumes** in the AWS console if instances were terminated without volume cleanup.

## Related docs

- [README.md — Track A EC2 bootstrap](../../README.md#track-a--ec2-bootstrap-minikube)
- [scripts/ec2-bootstrap.sh](../../scripts/ec2-bootstrap.sh)
