#!/usr/bin/env bash
# Run on a Proxmox VE host to provision a lightweight Debian 12 cloud-init VM
# dedicated to running a Stratum 2 chrony NTP server + timeserver-ui dashboard.
#
# Usage:
#   VMID=210 NAME=ntp-server STORAGE=local-lvm BRIDGE=vmbr0 \
#   IP_CONFIG="ip=192.168.1.50/24,gw=192.168.1.1" \
#   SSH_KEY="$HOME/.ssh/id_ed25519.pub" \
#   ./deploy/proxmox/create-vm.sh
set -euo pipefail

VMID="${VMID:-210}"
NAME="${NAME:-ntp-server}"
STORAGE="${STORAGE:-local-lvm}"
BRIDGE="${BRIDGE:-vmbr0}"
CORES="${CORES:-1}"
MEMORY="${MEMORY:-512}"
DISK_SIZE="${DISK_SIZE:-4G}"
CI_USER="${CI_USER:-debian}"
IP_CONFIG="${IP_CONFIG:-ip=dhcp}"
NAMESERVER="${NAMESERVER:-1.1.1.1}"
SSH_KEY="${SSH_KEY:-}"
IMAGE_URL="${IMAGE_URL:-https://cloud.debian.org/images/cloud/bookworm/latest/debian-12-genericcloud-amd64.qcow2}"
IMAGE_CACHE="${IMAGE_CACHE:-/var/lib/vz/template/cache/debian-12-genericcloud-amd64.qcow2}"

if ! command -v qm >/dev/null 2>&1; then
  echo "Error: 'qm' not found. Run this script directly on a Proxmox VE host." >&2
  exit 1
fi

if qm status "$VMID" >/dev/null 2>&1; then
  echo "Error: VMID $VMID already exists. Choose another VMID." >&2
  exit 1
fi

mkdir -p "$(dirname "$IMAGE_CACHE")"
if [[ ! -f "$IMAGE_CACHE" ]]; then
  echo "Downloading Debian 12 cloud image to $IMAGE_CACHE..."
  curl -fL --progress-bar "$IMAGE_URL" -o "$IMAGE_CACHE"
fi

echo "Creating VM $VMID ($NAME)..."
qm create "$VMID" \
  --name "$NAME" \
  --ostype l26 \
  --cpu host \
  --cores "$CORES" \
  --memory "$MEMORY" \
  --net0 "virtio,bridge=${BRIDGE}" \
  --scsihw virtio-scsi-single \
  --agent enabled=1 \
  --serial0 socket \
  --vga serial0 \
  --onboot 1

echo "Importing disk to ${STORAGE}..."
qm importdisk "$VMID" "$IMAGE_CACHE" "$STORAGE" >/dev/null

# Attach imported disk (handles both LVM/ZFS 'vm-ID-disk-0' and directory storage 'ID/vm-ID-disk-0.raw')
DISK_REF="$(pvesm list "$STORAGE" --vmid "$VMID" | awk 'NR==2 {print $1}')"
if [[ -z "$DISK_REF" ]]; then
  echo "Error: could not locate imported disk on storage ${STORAGE}." >&2
  exit 1
fi

qm set "$VMID" --scsi0 "${DISK_REF},discard=on,iothread=1"
qm resize "$VMID" scsi0 "$DISK_SIZE"
qm set "$VMID" --boot order=scsi0
qm set "$VMID" --ide2 "${STORAGE}:cloudinit"
qm set "$VMID" --ciuser "$CI_USER"
qm set "$VMID" --ipconfig0 "$IP_CONFIG"
qm set "$VMID" --nameserver "$NAMESERVER"

if [[ -n "$SSH_KEY" && -f "$SSH_KEY" ]]; then
  qm set "$VMID" --sshkeys "$SSH_KEY"
else
  echo "Note: SSH_KEY not provided. Set a password or SSH key in Proxmox Cloud-Init before logging in."
fi

qm start "$VMID"

cat <<EOF

VM ${VMID} (${NAME}) started!
Next steps:
  1. Wait ~30s for cloud-init to finish, then SSH into the VM (${CI_USER}@<vm-ip>).
  2. Copy this repo and the built linux/amd64 binary to the VM, then run:
       sudo ./deploy/scripts/install.sh
  3. Open http://<vm-ip>:8080 for the status dashboard, and point LAN DHCP Option 42 to <vm-ip>.
EOF
