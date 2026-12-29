#!/usr/bin/env bash
set -euo pipefail

repo_root="$(cd -- "$(dirname -- "$0")/.." && pwd)"
install_dir="$HOME/.local/bin"
target_binary="$install_dir/procmosaic"

if ! command -v go >/dev/null 2>&1; then
  echo "Go 1.26 or later is required. Install Go and run this script again." >&2
  exit 1
fi

mkdir -p "$install_dir"
temp_binary="$(mktemp "$install_dir/.procmosaic.XXXXXX")"
trap 'rm -f "$temp_binary"' EXIT

(
  cd "$repo_root"
  go build -trimpath -o "$temp_binary" ./cmd/procmosaic
)

chmod 0755 "$temp_binary"
mv -f "$temp_binary" "$target_binary"
trap - EXIT

path_marker="# ProcMosaic user binaries"
path_line='case ":$PATH:" in *":$HOME/.local/bin:"*) ;; *) export PATH="$HOME/.local/bin:$PATH" ;; esac'

for rc_file in "$HOME/.profile" "$HOME/.bashrc"; do
  touch "$rc_file"
  if ! grep -Fq "$path_marker" "$rc_file"; then
    printf '\n%s\n%s\n' "$path_marker" "$path_line" >> "$rc_file"
  fi
done

if [ -f "$HOME/.zshrc" ] && ! grep -Fq "$path_marker" "$HOME/.zshrc"; then
  printf '\n%s\n%s\n' "$path_marker" "$path_line" >> "$HOME/.zshrc"
fi

case ":$PATH:" in
  *":$install_dir:"*) ;;
  *) export PATH="$install_dir:$PATH" ;;
esac

echo "ProcMosaic installed to: $target_binary"
echo "Open a new terminal, or run: source ~/.bashrc"
echo "Then use: procmosaic --help"
