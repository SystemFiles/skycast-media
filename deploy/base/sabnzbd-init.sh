#!/bin/bash
set -euo pipefail

ini=/config/sabnzbd.ini
if [[ ! -f "$ini" ]]; then
  mkdir -p /config
  cat > "$ini" << 'EOF'
[misc]
url_base = /sabnzbd
download_dir = /data/usenet/incomplete
complete_dir = /data/usenet/complete
EOF
fi

set_key() {
  local key="$1" value="$2"
  if grep -q "^${key} *=" "$ini"; then
    sed -i "s|^${key} *=.*$|${key} = ${value}|" "$ini"
  else
    sed -i "/^\[misc\]/a ${key} = ${value}" "$ini"
  fi
}

[[ -n "${SABNZBD__API_KEY:-}" ]] && set_key api_key "${SABNZBD__API_KEY}"
if [[ -n "${SABNZBD__HOST_WHITELIST_ENTRIES:-}" ]]; then
  set_key host_whitelist "${HOSTNAME:-sabnzbd}, ${SABNZBD__HOST_WHITELIST_ENTRIES}"
fi
set_key inet_exposure 4

exec python3 /app/sabnzbd/SABnzbd.py \
  --browser 0 \
  --server "[::]:8080" \
  --config-file /config/sabnzbd.ini \
  --console
