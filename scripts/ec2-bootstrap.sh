#!/usr/bin/env bash
# Bootstrap a fresh Ubuntu EC2 instance for Track A (minikube + Docker).
#
# Target: Ubuntu 22.04 or 24.04 on AWS EC2.
# Does NOT deploy the league API or run helm install — tooling only.
#
# Usage (on the EC2 instance):
#   chmod +x scripts/ec2-bootstrap.sh
#   ./scripts/ec2-bootstrap.sh
#
# Optional environment overrides:
#   MINIKUBE_CPUS=2 MINIKUBE_MEMORY=2200 MINIKUBE_DRIVER=docker ./scripts/ec2-bootstrap.sh
#
# On small EC2 instances (e.g. t3.small), you may need less memory:
#   MINIKUBE_MEMORY=1800 ./scripts/ec2-bootstrap.sh
#
# Validate syntax before uploading/running:
#   bash -n scripts/ec2-bootstrap.sh
#
# After completion, log out and SSH back in if this is the first time you were
# added to the docker group, then re-run the script (or run minikube start manually).

set -euo pipefail

readonly SCRIPT_NAME="$(basename "$0")"
readonly MINIKUBE_CPUS="${MINIKUBE_CPUS:-2}"
readonly MINIKUBE_MEMORY="${MINIKUBE_MEMORY:-2200}"
readonly MINIKUBE_DRIVER="${MINIKUBE_DRIVER:-docker}"

log() {
  echo "[${SCRIPT_NAME}] $*"
}

die() {
  echo "[${SCRIPT_NAME}] ERROR: $*" >&2
  exit 1
}

require_ubuntu() {
  if [[ ! -f /etc/os-release ]]; then
    die "Cannot detect OS. This script supports Ubuntu 22.04 and 24.04 only."
  fi
  # shellcheck source=/dev/null
  source /etc/os-release
  case "${VERSION_ID:-}" in
    22.04|24.04)
      log "Detected Ubuntu ${VERSION_ID}"
      ;;
    *)
      die "Unsupported Ubuntu version '${VERSION_ID:-unknown}'. Use 22.04 or 24.04."
      ;;
  esac
}

require_not_root() {
  if [[ "${EUID}" -eq 0 ]]; then
    die "Run as a normal user (e.g. ubuntu), not as root. This script uses sudo for apt/Docker only. minikube with the docker driver must not run as root."
  fi
}

require_root_or_sudo() {
  if command -v sudo >/dev/null 2>&1; then
    SUDO="sudo"
    BOOTSTRAP_USER="$(id -un)"
  else
    die "sudo is required for apt and Docker setup."
  fi
  log "Bootstrap user: ${BOOTSTRAP_USER}"
}

detect_arch() {
  case "$(uname -m)" in
    x86_64)
      ARCH=amd64
      ;;
    aarch64|arm64)
      ARCH=arm64
      ;;
    *)
      die "Unsupported CPU architecture: $(uname -m)"
      ;;
  esac
  log "CPU architecture: ${ARCH}"
}

apt_install() {
  log "Updating apt package index..."
  ${SUDO} apt-get update -qq

  log "Installing base OS packages..."
  ${SUDO} DEBIAN_FRONTEND=noninteractive apt-get install -y -qq \
    apt-transport-https \
    ca-certificates \
    conntrack \
    curl \
    gnupg \
    jq \
    lsb-release \
    software-properties-common
}

install_docker() {
  if command -v docker >/dev/null 2>&1; then
    log "Docker already installed: $(docker --version)"
  else
    log "Installing Docker Engine (docker.io via apt)..."
    ${SUDO} DEBIAN_FRONTEND=noninteractive apt-get install -y -qq docker.io
  fi

  log "Enabling and starting Docker..."
  ${SUDO} systemctl enable docker
  ${SUDO} systemctl start docker

  if id -nG "${BOOTSTRAP_USER}" | tr ' ' '\n' | grep -qx docker; then
    log "User ${BOOTSTRAP_USER} is already in the docker group."
  else
    log "Adding ${BOOTSTRAP_USER} to the docker group..."
    ${SUDO} usermod -aG docker "${BOOTSTRAP_USER}"
    log "NOTE: Log out and SSH back in for docker group membership to take effect."
  fi
}

install_kubectl() {
  if command -v kubectl >/dev/null 2>&1; then
    log "kubectl already installed: $(kubectl version --client --short 2>/dev/null || kubectl version --client)"
    return
  fi

  local version url tmp
  version="$(curl -fsSL --retry 3 https://dl.k8s.io/release/stable.txt)"
  url="https://dl.k8s.io/release/${version}/bin/linux/${ARCH}/kubectl"
  tmp="$(mktemp)"
  log "Installing kubectl ${version} (${ARCH})..."
  curl -fsSL --retry 3 "${url}" -o "${tmp}"
  ${SUDO} install -o root -g root -m 0755 "${tmp}" /usr/local/bin/kubectl
  rm -f "${tmp}"
}

install_helm() {
  if command -v helm >/dev/null 2>&1; then
    log "Helm already installed: $(helm version --short)"
    return
  fi

  local version="v3.16.4"
  local url="https://get.helm.sh/helm-${version}-linux-${ARCH}.tar.gz"
  local tmpdir
  tmpdir="$(mktemp -d)"
  log "Installing Helm ${version} (${ARCH})..."
  curl -fsSL --retry 3 "${url}" | tar -xz -C "${tmpdir}"
  ${SUDO} install -o root -g root -m 0755 "${tmpdir}/linux-${ARCH}/helm" /usr/local/bin/helm
  rm -rf "${tmpdir}"
}

install_minikube() {
  if command -v minikube >/dev/null 2>&1; then
    log "minikube already returns: $(minikube version --short)"
  else
    local url="https://storage.googleapis.com/minikube/releases/latest/minikube-linux-${ARCH}"
    local tmp
    tmp="$(mktemp)"
    log "Installing minikube latest (${ARCH})..."
    curl -fsSL --retry 3 "${url}" -o "${tmp}"
    ${SUDO} install -o root -g root -m 0755 "${tmp}" /usr/local/bin/minikube
    rm -f "${tmp}"
  fi
}

require_docker_for_minikube() {
  if ! docker info >/dev/null 2>&1; then
    log "Docker is not available in this shell (docker group may not be active yet)."
    log "Log out and SSH back in, then re-run:"
    log "  ./scripts/ec2-bootstrap.sh"
    log "Or start minikube manually:"
    log "  minikube start --driver=${MINIKUBE_DRIVER} --cpus=${MINIKUBE_CPUS} --memory=${MINIKUBE_MEMORY}"
    log "On small instances try: MINIKUBE_MEMORY=1800 ./scripts/ec2-bootstrap.sh"
    return 1
  fi
  return 0
}

start_minikube() {
  if ! require_docker_for_minikube; then
    return 0
  fi

  log "Starting minikube (driver=${MINIKUBE_DRIVER}, cpus=${MINIKUBE_CPUS}, memory=${MINIKUBE_MEMORY}MB)..."
  if minikube status -p minikube 2>/dev/null | grep -q "host: Running"; then
    log "minikube profile 'minikube' is already running."
  else
    minikube start \
      --driver="${MINIKUBE_DRIVER}" \
      --cpus="${MINIKUBE_CPUS}" \
      --memory="${MINIKUBE_MEMORY}" \
      --wait=all
  fi

  log "Enabling minikube ingress addon..."
  minikube addons enable ingress

  log "minikube cluster info:"
  minikube status
}

verify_setup() {
  log "=== Verification ==="
  docker --version
  kubectl version --client
  helm version
  minikube version
  if docker info >/dev/null 2>&1 && minikube status -p minikube 2>/dev/null | grep -q "host: Running"; then
    kubectl get nodes
  else
    log "kubectl get nodes skipped — start minikube after docker group is active (log out/in, re-run script)."
  fi
  log "=== Bootstrap complete ==="
  log "Next steps (manual, not run by this script):"
  log "  1. Log out/in if you were newly added to the docker group."
  log "  2. Build/load the API image into minikube."
  log "  3. Deploy PostgreSQL and run migrations."
  log "  4. helm upgrade --install league-api ./charts/league-api -f ./charts/league-api/values-dev.yaml"
}

main() {
  log "Track A EC2 bootstrap starting..."
  require_not_root
  require_ubuntu
  require_root_or_sudo
  detect_arch
  apt_install
  install_docker
  install_kubectl
  install_helm
  install_minikube
  start_minikube
  verify_setup
}

main "$@"
