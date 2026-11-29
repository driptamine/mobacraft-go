#!/bin/bash
set -euo pipefail
umask 077

if [[ ! ${SSH_ORIGINAL_COMMAND:-} =~ ^deploy\ ([0-9a-f]{64})$ ]]; then
  echo 'Expected deploy followed by the binary SHA-256.' >&2
  exit 2
fi
checksum=${BASH_REMATCH[1]}

cd /opt/mobacraft/bin
exec 9>deploy.lock
flock -w 60 9

staging=$(mktemp -d)
swapped=false
cleanup() {
  local result=$?
  if "$swapped" && (( result != 0 )); then
    if [[ -f "$staging/previous" ]]; then
      mv -f -- "$staging/previous" mobacraft-server
      sudo -n /usr/bin/systemctl restart mobacraft.service
    else
      sudo -n /usr/bin/systemctl stop mobacraft.service
      rm -f -- mobacraft-server
    fi
    echo 'Deployment failed. Restored the previous service state.' >&2
  fi
  rm -rf -- "$staging"
}
trap cleanup EXIT

timeout 90 head -c 33554433 > "$staging/new"
if (( $(stat -c '%s' "$staging/new") > 33554432 )); then
  echo 'Server binary exceeds 32 MiB.' >&2
  exit 1
fi
printf '%s  %s\n' "$checksum" "$staging/new" | sha256sum --check --status
chmod 755 "$staging/new"
if [[ -f mobacraft-server ]]; then
  ln -- mobacraft-server "$staging/previous"
fi
mv -f -- "$staging/new" mobacraft-server
swapped=true
sudo -n /usr/bin/systemctl restart mobacraft.service

for attempt in {1..15}; do
  if curl --fail --silent --max-time 1 http://127.0.0.1:8080/api/health >/dev/null; then
    echo "Deployed SHA-256 $checksum."
    exit 0
  fi
  sleep 1
done
echo 'Mobacraft did not pass its health check.' >&2
exit 1
