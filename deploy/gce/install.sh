#!/bin/bash
set -euo pipefail

if (( EUID != 0 || $# != 2 )); then
  echo 'Usage: sudo bash install.sh PUBLIC_HOST DEPLOY_KEY.pub' >&2
  exit 2
fi
host=$1
if [[ ! $host =~ ^[A-Za-z0-9.-]+$ ]]; then
  echo 'Expected a public IPv4 address or DNS name.' >&2
  exit 2
fi
read -r key_type key_blob _ < "$2"
if [[ $key_type != ssh-ed25519 || ! $key_blob =~ ^[A-Za-z0-9+/]+=*$ ]]; then
  echo 'Expected an Ed25519 SSH public key.' >&2
  exit 2
fi

if ! id mobacraft-deploy >/dev/null 2>&1; then
  useradd --system --user-group --home-dir /var/lib/mobacraft-deploy --shell /bin/bash mobacraft-deploy
fi
install -d -m 755 /etc/mobacraft /opt/mobacraft /var/lib/mobacraft-deploy/.ssh
install -d -o mobacraft-deploy -g mobacraft-deploy -m 755 /opt/mobacraft/bin

source_dir=$(dirname "${BASH_SOURCE[0]}")
install -m 755 "$source_dir/receive.sh" /usr/local/bin/mobacraft-receive
install -m 644 "$source_dir/mobacraft.service" /etc/systemd/system/mobacraft.service
printf 'MOBACRAFT_WT_URL=https://%s:4433/grimcraft\n' "$host" > /etc/mobacraft/server.env
printf 'restrict,command="/usr/local/bin/mobacraft-receive" %s %s\n' "$key_type" "$key_blob" \
  > /var/lib/mobacraft-deploy/.ssh/authorized_keys
chmod 644 /var/lib/mobacraft-deploy/.ssh/authorized_keys

sudoers_file=$(mktemp)
trap 'rm -f -- "$sudoers_file"' EXIT
printf '%s\n' 'mobacraft-deploy ALL=(root) NOPASSWD: /usr/bin/systemctl restart mobacraft.service, /usr/bin/systemctl stop mobacraft.service' > "$sudoers_file"
visudo -cf "$sudoers_file"
install -m 440 "$sudoers_file" /etc/sudoers.d/mobacraft-deploy
systemctl daemon-reload
systemctl enable mobacraft.service
