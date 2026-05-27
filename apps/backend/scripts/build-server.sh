#!/usr/bin/env sh
set -eu
docker build -f docker/Dockerfile.server -t backup-server:local .
