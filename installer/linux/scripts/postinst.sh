#!/bin/sh
# Post-install script for .deb / .rpm: ensure permissions and hint desktop launcher
set -e
if command -v update-desktop-database >/dev/null 2>&1; then
  update-desktop-database /usr/share/applications >/dev/null 2>&1 || true
fi
echo "Score Maker Hub installed to /opt/score-maker-hub."
echo "Run 'score-maker-hub' to launch. User data and Python venvs will be stored under ~/.local/share/score-maker-hub/."
exit 0
