#!/usr/bin/env bash
set -euo pipefail

if [[ $# != 1 || -z $1 || $1 == -* ]]; then
    printf 'Использование: %s user@host\n' "$0" >&2
    exit 2
fi

host=$1
cd -- "$(dirname -- "${BASH_SOURCE[0]}")"

arch=$(ssh -T "$host" 'docker info >/dev/null && uname -m')
case "$arch" in
    x86_64) platform=linux/amd64 ;;
    aarch64|arm64) platform=linux/arm64 ;;
    *) printf 'Неподдерживаемая архитектура VDS: %s\n' "$arch" >&2; exit 1 ;;
esac

docker build --platform "$platform" --tag lab1-server:deploy .
docker image save lab1-server:deploy | gzip -c | ssh -T "$host" 'docker image load'

ssh -T "$host" 'sh -se' <<'REMOTE'
if docker container inspect lab1-server >/dev/null 2>&1; then
    docker container rm -f lab1-server
fi
docker run -d --name lab1-server --restart unless-stopped \
    -p 127.0.0.1:8080:8080 lab1-server:deploy
REMOTE
