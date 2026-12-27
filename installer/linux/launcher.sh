#!/bin/sh
# System launcher for Score Maker Hub on Linux (Debian/Ubuntu & Fedora)
set -e
export SMH_INSTALL_DIR="/opt/score-maker-hub"
exec /opt/score-maker-hub/bin/ScoreMakerHub "$@"
