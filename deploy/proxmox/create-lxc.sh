#!/usr/bin/env bash
# Run on a Proxmox VE host to provision an unprivileged Debian 12 LXC container
# for running chrony in userspace (-x) mode + timeserver-ui dashboard.
#
# NOTE: Unprivileged LXC containers share the Proxmox host kernel clock and
# cannot adjust it directly. Running chronyd with `-x` tracks time in userspace
# so it serves accurate NTP without touching the host clock. For best precision
# and kernel clock discipline, prefer create-vm.sh.
#
# Usage:
#   CTID=211 HOSTNAME=ntp-lxc STORAGE=local-lvm BRIDGE=vmbr0 \
#   IP_CONFIG="ip=192.168.1.51/24,gw=192.168.1.1" \
#   ./deploy/proxmox/create-lxc.sh
set -euo pipefail

CTID="${CTID:-211}"
HOSTNAME="${HOSTNAME:-ntp-lxc}"
STORAGE="${STORAGE:-local-lvm}"
TEMPLATE_STORAGE="${TEMPLATE_STORAGE:-local}"
BRIDGE="${BRIDGE:-vmbr0}"
CORES="${CORES:-1}"
MEMORY="${MEMORY:-256}"
DISK_SIZE="${DISK_SIZE:-2}"
IP_CONFIG="${IP_CONFIG:-ip=dhcp}"
NAMESERVER="${NAMESERVER:-1.1.1.1}"
SSH_KEY="${SSH_KEY:-}"

if ! command -v pct >/dev/null 2>&1; then
  echo "Error: 'pct' not found. Run this script directly on a Proxmox VE host." >&2
  exit 1
fi

if pct status "$CTID" >/dev/null 2>&1; then
  echo "Error: CTID $CTID already exists. Choose another CTID." >&2
  exit 1
fi

echo "Checking for Debian 12 LXC template..."
pveam update >/dev/null
TEMPLATE_NAME="$(pveam available --section system | awk '/debian-12-standard_/ {print $2}' | sort -V | tail -n1)"
if [[ -z "$TEMPLATE_NAME" ]]; then
  echo "Error: could not find debian-12-standard template via pveam." >&2
  exit 1
fi

if ! pveam list "$TEMPLATE_STORAGE" | grep -q "$TEMPLATE_NAME"; then
  echo "Downloading ${TEMPLATE_NAME} to ${TEMPLATE_STORAGE}..."
  pveam download "$TEMPLATE_STORAGE" "$TEMPLATE_NAME"
fi

CREATE_ARGS=(
  "$CTID" "${TEMPLATE_STORAGE}:vztmpl/${TEMPLATE_NAME}"
  --hostname "$HOSTNAME"
  --cores "$CORES"
  --memory "$MEMORY"
  --swap 0
  --rootfs "${STORAGE}:${DISK_SIZE}"
  --net0 "name=eth0,bridge=${BRIDGE},${IP_CONFIG}"
  --nameserver "$NAMESERVER"
  --unprivileged 1
  --features "nesting=1"
  --onboot 1
  --start 1
)

if [[ -n "$SSH_KEY" && -f "$SSH_KEY" ]]; then
  CREATE_ARGS+=(--ssh-public-keys "$SSH_KEY")
fi

echo "Creating unprivileged LXC ${CTID} (${HOSTNAME})..."
pct create "${CREATE_ARGS[@]}"

cat <<EOF

LXC ${CTID} (${HOSTNAME}) started!
Next steps:
  1. Push this repo (and built linux/amd64 binary) into the container or clone it inside:
       pct enter ${CTID}
  2. Run the installer (LXC mode is auto-detected and enables chronyd -x):
       ./deploy/scripts/install.sh
  3. Open http://<lxc-ip>:8080 for the status dashboard.
EOF
