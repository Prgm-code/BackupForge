#!/usr/bin/env sh
set -eu
docker build -f docker/Dockerfile.runner -t convex-backup-runner:local .
