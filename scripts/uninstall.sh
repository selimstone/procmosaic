#!/usr/bin/env bash
set -euo pipefail

if ! command -v sudo >/dev/null 2>&1; then
  printf "sudo is required to remove the system Collector service.\n" >&2
  exit 1
fi

if sudo systemctl cat procmosaic-collector.service >/dev/null 2>&1; then
  sudo systemctl disable --now procmosaic-collector.service
fi

sudo rm -f /etc/systemd/system/procmosaic-collector.service
sudo systemctl daemon-reload
sudo rm -f /usr/local/lib/procmosaic/procmosaic-collector
sudo rmdir /usr/local/lib/procmosaic 2>/dev/null || true
if getent group procmosaic >/dev/null 2>&1; then
  sudo groupdel procmosaic
fi

rm -f "$HOME/.local/bin/procmosaic"
for rc_file in "$HOME/.profile" "$HOME/.bashrc"; do
  if [ -f "$rc_file" ]; then
    sed -i '/^# ProcMosaic user binaries$/,+1d' "$rc_file"
  fi
done
printf "ProcMosaic CLI and Collector service removed.\n"
