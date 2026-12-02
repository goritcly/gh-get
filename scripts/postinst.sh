#!/bin/sh
# deb postinst: register gh-get itself in state so update/upgrade can manage it.
# Runs as root on any deb install path (install.sh, dpkg -i, gh-get install).
set -e
if [ -x /usr/bin/gh-get ]; then
  /usr/bin/gh-get self-register || true
fi