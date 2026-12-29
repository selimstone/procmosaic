#!/usr/bin/env bash

if [ -z "${BASH_VERSION:-}" ]; then
  printf "This installer must be sourced from Bash.\n" >&2
  return 1 2>/dev/null || exit 1
fi

if [[ "${BASH_SOURCE[0]}" == "$0" ]]; then
  printf "Run this installer with: source ./scripts/install.sh\n" >&2
  exit 1
fi

_pm_script_path="${BASH_SOURCE[0]}"
_pm_script_dir="$(cd -- "$(dirname -- "$_pm_script_path")" && pwd)"
_pm_repo_root="$(cd -- "$_pm_script_dir/.." && pwd)"

_pm_install() (
  set -euo pipefail

  local install_dir="$HOME/.local/bin"
  local target_binary="$install_dir/procmosaic"
  local temp_binary
  local temp_collector
  local path_marker="# ProcMosaic user binaries"
  local path_line='case ":$PATH:" in *":$HOME/.local/bin:"*) ;; *) export PATH="$HOME/.local/bin:$PATH" ;; esac'
  local rc_file

  if ! command -v go >/dev/null 2>&1; then
    printf "Go 1.26 or later is required. Install Go and run this installer again.\n" >&2
    exit 1
  fi
  if ! command -v systemctl >/dev/null 2>&1; then
    printf "systemd is required to install the ProcMosaic Collector service.\n" >&2
    exit 1
  fi

  mkdir -p "$install_dir"
  temp_binary="$(mktemp "$install_dir/.procmosaic.XXXXXX")"
  temp_collector="$(mktemp "${TMPDIR:-/tmp}/procmosaic-collector.XXXXXX")"
  trap 'rm -f "$temp_binary" "$temp_collector"' EXIT

  (
    cd "$_pm_repo_root"
    go build -trimpath -o "$temp_binary" ./cmd/procmosaic
    go build -trimpath -o "$temp_collector" ./cmd/procmosaic-collector
  )

  chmod 0755 "$temp_binary"
  mv -f "$temp_binary" "$target_binary"

  sudo groupadd --system --force procmosaic
  sudo usermod -aG procmosaic "$USER"
  sudo install -D -m 0755 "$temp_collector" /usr/local/lib/procmosaic/procmosaic-collector
  sudo install -m 0644 "$_pm_repo_root/scripts/procmosaic-collector.service" \
    /etc/systemd/system/procmosaic-collector.service
  sudo systemctl daemon-reload
  sudo systemctl enable procmosaic-collector.service
  sudo systemctl restart procmosaic-collector.service

  for rc_file in "$HOME/.profile" "$HOME/.bashrc"; do
    touch "$rc_file"
    if ! grep -Fq "$path_marker" "$rc_file"; then
      printf '\n%s\n%s\n' "$path_marker" "$path_line" >> "$rc_file"
    fi
  done

  printf "ProcMosaic installed to: %s\n" "$target_binary"
  printf "ProcMosaic Collector service installed and started.\n"
)

if _pm_install; then
  case ":$PATH:" in
    *":$HOME/.local/bin:"*) ;;
    *) export PATH="$HOME/.local/bin:$PATH" ;;
  esac

  printf "The current Bash session PATH has been updated.\n"
  printf "The PATH change has been saved for future sessions.\n"
  printf "Log out and back in once to activate Collector group access.\n"
  printf "Run: procmosaic --help\n"
else
  _pm_status=$?
  unset -f _pm_install
  unset _pm_script_path _pm_script_dir _pm_repo_root
  return "$_pm_status"
fi

unset -f _pm_install
unset _pm_script_path _pm_script_dir _pm_repo_root
