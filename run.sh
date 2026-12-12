#!/bin/sh
set -a
. ./.env
set +a
mkdir -p data
exec ./absensi-server "$@"
