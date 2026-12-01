#!/usr/bin/env bash
# One-line installer for gh-get.
#   curl -fsSL https://raw.githubusercontent.com/goritcly/gh-get/main/install.sh | bash
# Options via environment:
#   GH_GET_MIRROR_URL  mirror template, e.g. 'https://ghfast.top/{url}'
#   VERSION            release tag to install (default: latest)
set -euo pipefail

repo="goritcly/gh-get"
arch="$(dpkg --print-architecture)"

tag="${VERSION:-}"
if [ -z "$tag" ]; then
  tag="$(curl -fsSI "https://github.com/$repo/releases/latest" | tr -d '\r' | awk -F'/tag/' '/^location:/ {print $2}')"
  if [ -z "$tag" ]; then
    echo "error: cannot resolve latest release tag" >&2
    exit 1
  fi
fi
version="${tag#v}"

url="https://github.com/$repo/releases/download/$tag/gh-get_${version}_${arch}.deb"
if [ -n "${GH_GET_MIRROR_URL:-}" ]; then
  url="${GH_GET_MIRROR_URL//\{url\}/$url}"
fi

tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT
echo "==> Downloading $url"
curl -fL --retry 3 -o "$tmp/gh-get.deb" "$url"
echo "==> Installing gh-get $version"
if [ "$(id -u)" -eq 0 ]; then
  apt-get install -y "$tmp/gh-get.deb"
else
  sudo apt-get install -y "$tmp/gh-get.deb"
fi
gh-get version