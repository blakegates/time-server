# Time Server (Proxmox Stratum 2 NTP/NTS + Go Status Dashboard)

A production-ready LAN NTP time server built around **`chrony`** with **Network Time Security (NTS)** upstream authentication, automated **Proxmox VE** provisioning (VM or unprivileged LXC), and a single-binary **Go status dashboard, JSON API, and Prometheus exporter**.

## Architecture

- **NTP Engine (`chrony`)**: Syncs against multiple Stratum 1 **NTS-authenticated** upstream servers (Cloudflare, Netnod, PTB, Time.nl) plus pool redundancy, serves RFC1918 LAN clients with rate-limiting and orphan fallback mode during ISP outages.
- **Dashboard & Exporter (`timeserver-ui`)**: Pure Go standard-library binary (~7 MB, ~10 MB RAM, zero external JS/CDN dependencies) providing:
  - `GET /` — Live UTC clock, Stratum/NTS health badges, offset & root-dispersion sparklines, upstream source reachability table, and active LAN clients table.
  - `GET /api/v1/status` — Full JSON telemetry snapshot + history.
  - `GET /api/v1/time` — Lightweight JSON HTTP time endpoint.
  - `GET /metrics` — Prometheus exposition metrics (`timeserver_up`, `timeserver_offset_seconds`, `timeserver_source_nts_cookies`, `timeserver_ntp_packets_received_total`, etc.).
  - `GET /healthz` — Returns `200 OK` when synchronized, `503 Service Unavailable` otherwise (ready for Uptime Kuma / reverse proxies).

## Proxmox: VM vs. LXC

| Option | Clock Control | Precision | Footprint | Best For |
| --- | --- | --- | --- | --- |
| **Debian 12 VM** (Recommended) | Full kernel clock discipline (`adjtimex`) | Best on Proxmox (~sub-ms) | 1 vCPU, 512 MB RAM, 4 GB disk | Primary LAN NTP server |
| **Unprivileged Debian 12 LXC** | Userspace clock tracking (`chronyd -x`) | Good (depends on PVE host clock stability) | 1 core, 256 MB RAM, 2 GB disk | Ultra-lightweight deployment without touching PVE host clock |

> **Why not a privileged LXC without `-x`?** LXC containers share the Proxmox host's kernel clock. Allowing a container to steer the kernel clock causes it to fight the Proxmox host's own `chronyd`/`systemd-timesyncd`. Our LXC setup automatically detects the container and runs `chronyd -x` (userspace tracking) cleanly inside an unprivileged container.

## Quickstart

### 1. Build the Linux binary

On a workstation with Go 1.22+:

```bash
# For Proxmox VM / LXC (x86_64)
make build-linux-amd64

# (Optional) For Raspberry Pi Zero 2 W (64-bit OS)
make build-linux-arm64
```

To preview the dashboard locally without `chrony` installed:

```bash
make run-mock
# Open http://localhost:8080
```

### 2. Provision on Proxmox VE

#### Option A: Lightweight Debian 12 VM (Recommended)

Run on your Proxmox host:

```bash
VMID=210 NAME=ntp-server STORAGE=local-lvm BRIDGE=vmbr0 \
IP_CONFIG="ip=192.168.1.50/24,gw=192.168.1.1" \
SSH_KEY="$HOME/.ssh/id_ed25519.pub" \
./deploy/proxmox/create-vm.sh
```

#### Option B: Unprivileged Debian 12 LXC

Run on your Proxmox host:

```bash
CTID=211 HOSTNAME=ntp-lxc STORAGE=local-lvm BRIDGE=vmbr0 \
IP_CONFIG="ip=192.168.1.51/24,gw=192.168.1.1" \
./deploy/proxmox/create-lxc.sh
```

### 3. Install `chrony` and `timeserver-ui`

Clone this repository onto the VM/LXC and run:

```bash
git clone https://github.com/blakegates/time-server.git
cd time-server
sudo ./deploy/scripts/install.sh
```

If `bin/timeserver-ui-linux-<arch>` is already in the tree, that binary is installed. Otherwise `install.sh` downloads the matching asset from the latest GitHub release, and if none exists it installs `golang-go` and builds on the guest. Set `INSTALL_GO=0` to stop before that last step, or `BINARY_PATH=/path/to/timeserver-ui` to use a specific file.

Optional overrides:

```bash
# Restrict allowed subnets and change dashboard port
sudo ALLOW_SUBNETS="192.168.1.0/24 10.10.0.0/16" LISTEN_ADDR=":9095" ./deploy/scripts/install.sh
```

`install.sh` automatically:
1. Disables conflicting daemons (`systemd-timesyncd`, `ntpd`).
2. Installs `chrony` and `ca-certificates` (for NTS TLS).
3. Deploys `config/chrony/chrony.conf` and auto-detects LXC containers to apply `chronyd -x`.
4. Installs `/usr/local/bin/timeserver-ui` (local binary, GitHub release, or an on-guest build) and the hardened `timeserver-ui.service` (running as `_chrony` so `chronyc clients` and `serverstats` work without root).

## Verifying Sync & Configuring Your LAN

### Verify on the time server

```bash
chronyc tracking
chronyc sources -v
chronyc authdata     # Verify NTS Mode + 8 cookies per upstream server
chronyc clients      # View LAN clients syncing against this server
```

### Test from a LAN client

- **Linux (`chrony`)**: `chronyd -Q 'server 192.168.1.50 iburst'`
- **Windows (PowerShell)**: `w32tm /stripchart /computer:192.168.1.50 /samples:4 /dataonly`
- **HTTP check**: `curl -s http://192.168.1.50:8080/api/v1/time`

### Roll out across your LAN

Set **DHCP Option 42 (NTP Servers)** in your router (OPNsense, pfSense, UniFi, Pi-hole, MikroTik) to your time server's static LAN IP (e.g., `192.168.1.50`). Ensure outbound **UDP 123** (NTP) and **TCP 4460** (NTS-KE) are permitted from the time server to the internet, and inbound **UDP 123** (and **TCP 8080** for the dashboard/metrics) are allowed from your LAN.

## Prometheus Scraping

Add a scrape job to `prometheus.yml`:

```yaml
scrape_configs:
  - job_name: "time-server"
    scrape_interval: 15s
    static_configs:
      - targets: ["192.168.1.50:8080"]
```

## Future Upgrade: Raspberry Pi Zero 2 W (Stratum 1)

If you later decide to move this to a Raspberry Pi Zero 2 W with a GPS + PPS receiver (e.g., u-blox NEO-M8N / Adafruit Ultimate GPS HAT), the exact same Go dashboard (`make build-linux-arm64`) and `install.sh` work out of the box—just add `gpsd` + `refclock SHM 0` / `refclock PPS /dev/pps0` lines to `config/chrony/chrony.conf`.
