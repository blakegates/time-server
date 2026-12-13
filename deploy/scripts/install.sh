#!/usr/bin/env bash
# Idempotent installer for the Stratum 2 chrony NTP server + timeserver-ui dashboard.
# Works inside a Proxmox VM (recommended), unprivileged Proxmox LXC (auto-enables -x),
# or bare-metal Debian/Ubuntu/Raspberry Pi OS.
#
# Optional environment variables:
#   MODE=auto|vm|lxc           Force VM or LXC (-x) chrony configuration (default: auto)
#   ALLOW_SUBNETS="..."        Space-separated CIDRs to allow (default: RFC1918 ranges in chrony.conf)
#   LISTEN_ADDR=":8080"        Dashboard/metrics bind address (default: :8080)
#   BINARY_PATH="..."          Path to a prebuilt timeserver-ui binary
#   GITHUB_REPO="owner/name"   Release to download when no local binary (default: blakegates/time-server)
#   SKIP_RELEASE_DOWNLOAD=1    Do not try the GitHub release asset
#   INSTALL_GO=auto|1|0        If no binary and no release: auto/1 installs golang-go and builds; 0 fails
set -euo pipefail

if [[ "${EUID}" -ne 0 ]]; then
  echo "Please run as root (e.g., sudo $0)." >&2
  exit 1
fi

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/../.." && pwd)"

MODE="${MODE:-auto}"
ALLOW_SUBNETS="${ALLOW_SUBNETS:-}"
LISTEN_ADDR="${LISTEN_ADDR:-:8080}"
BINARY_PATH="${BINARY_PATH:-}"

if [[ "$MODE" == "auto" ]]; then
  if command -v systemd-detect-virt >/dev/null 2>&1 && systemd-detect-virt --container --quiet; then
    MODE="lxc"
  else
    MODE="vm"
  fi
fi

echo "==> Installing time-server (mode=${MODE})"

# 1. Disable conflicting time sync daemons
for svc in systemd-timesyncd ntp ntpd openntpd; do
  if systemctl is-enabled "$svc" >/dev/null 2>&1 || systemctl is-active "$svc" >/dev/null 2>&1; then
    echo "==> Disabling conflicting service: ${svc}"
    systemctl disable --now "$svc" || true
  fi
done

# 2. Install chrony and CA certificates (required for NTS TLS handshakes)
echo "==> Installing chrony and ca-certificates..."
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq
apt-get install -y -qq chrony ca-certificates curl

# 3. Deploy chrony.conf
echo "==> Configuring /etc/chrony/chrony.conf..."
install -d -m 0755 /etc/chrony
cp "${REPO_ROOT}/config/chrony/chrony.conf" /etc/chrony/chrony.conf

if [[ -n "$ALLOW_SUBNETS" ]]; then
  sed -i '/^allow /d' /etc/chrony/chrony.conf
  {
    echo ""
    echo "# Custom allowed LAN subnets"
    for subnet in $ALLOW_SUBNETS; do
      echo "allow ${subnet}"
    done
  } >> /etc/chrony/chrony.conf
fi

# 4. Handle LXC (-x userspace clock mode) vs VM (kernel clock discipline)
if [[ "$MODE" == "lxc" ]]; then
  echo "==> LXC container detected: enabling chronyd -x (no kernel clock control) and disabling rtcsync"
  sed -i 's/^rtcsync/# rtcsync (disabled in LXC -x mode)/' /etc/chrony/chrony.conf
  install -d -m 0755 /etc/systemd/system/chrony.service.d
  cp "${REPO_ROOT}/deploy/systemd/chrony-lxc-override.conf" /etc/systemd/system/chrony.service.d/lxc-noclock.conf
else
  rm -f /etc/systemd/system/chrony.service.d/lxc-noclock.conf
fi

# 5. Install or build timeserver-ui binary
ARCH="$(dpkg --print-architecture)"
GITHUB_REPO="${GITHUB_REPO:-blakegates/time-server}"
INSTALL_GO="${INSTALL_GO:-auto}"

if [[ -z "$BINARY_PATH" ]]; then
  if [[ -f "${REPO_ROOT}/bin/timeserver-ui-linux-${ARCH}" ]]; then
    BINARY_PATH="${REPO_ROOT}/bin/timeserver-ui-linux-${ARCH}"
  elif [[ -f "${REPO_ROOT}/bin/timeserver-ui" ]]; then
    BINARY_PATH="${REPO_ROOT}/bin/timeserver-ui"
  fi
fi

install_binary() {
  echo "==> Installing timeserver-ui from ${1}..."
  install -m 0755 "$1" /usr/local/bin/timeserver-ui
}

build_from_source() {
  echo "==> Building timeserver-ui from source with Go..."
  (cd "$REPO_ROOT" && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /usr/local/bin/timeserver-ui ./cmd/timeserver-ui)
  chmod 0755 /usr/local/bin/timeserver-ui
}

is_elf() {
  local sig
  sig="$(od -An -t x1 -N 4 "$1" | tr -d ' \n')"
  [[ "$sig" == "7f454c46" ]]
}

if [[ -n "$BINARY_PATH" && -f "$BINARY_PATH" ]]; then
  install_binary "$BINARY_PATH"
else
  DOWNLOADED=""
  if [[ "${SKIP_RELEASE_DOWNLOAD:-0}" != "1" && -n "$GITHUB_REPO" ]]; then
    ASSET="timeserver-ui-linux-${ARCH}"
    URL="https://github.com/${GITHUB_REPO}/releases/latest/download/${ASSET}"
    TMP="$(mktemp)"
    echo "==> Trying latest GitHub release ${URL}..."
    if curl -fsSL --retry 3 -L -o "$TMP" "$URL" && is_elf "$TMP"; then
      DOWNLOADED="$TMP"
    else
      echo "    No usable release asset for ${ASSET}; will build from source."
      rm -f "$TMP"
    fi
  fi

  if [[ -n "$DOWNLOADED" ]]; then
    install_binary "$DOWNLOADED"
    rm -f "$DOWNLOADED"
  else
    if ! command -v go >/dev/null 2>&1; then
      case "$INSTALL_GO" in
        0|false|no)
          echo "Error: no local binary, no GitHub release asset, and Go is not installed." >&2
          echo "Set INSTALL_GO=1 to apt-get install golang-go and build here, or place a binary at ${REPO_ROOT}/bin/timeserver-ui-linux-${ARCH}." >&2
          exit 1
          ;;
        *)
          echo "==> Installing golang-go to build timeserver-ui on this machine..."
          apt-get install -y -qq golang-go
          ;;
      esac
    fi
    build_from_source
  fi
fi

# 6. Install systemd service for timeserver-ui
echo "==> Installing timeserver-ui.service..."
install -d -m 0755 /etc/default
cat > /etc/default/timeserver-ui <<EOF
LISTEN_ADDR=${LISTEN_ADDR}
POLL_INTERVAL=5s
EOF
cp "${REPO_ROOT}/deploy/systemd/timeserver-ui.service" /etc/systemd/system/timeserver-ui.service

# 7. Reload systemd and start services
systemctl daemon-reload
systemctl enable --now chrony
systemctl restart chrony
systemctl enable --now timeserver-ui
systemctl restart timeserver-ui

echo "==> Waiting briefly for initial chrony sync..."
sleep 2
chronyc tracking || true
echo ""
chronyc sources -v || true
echo ""
HOST_IP="$(hostname -I | awk '{print $1}')"
PORT="${LISTEN_ADDR##*:}"
echo "==> Installation complete!"
echo "    NTP UDP port:  123"
echo "    Dashboard URL: http://${HOST_IP}:${PORT}"
echo "    Metrics URL:   http://${HOST_IP}:${PORT}/metrics"
echo "    Healthcheck:   http://${HOST_IP}:${PORT}/healthz"
