#!/bin/sh
# Runs on the server, called over SSH by .github/workflows/docker.yml:
#   deploy.sh <env> <image-tag> <domain> <port>
# Writes the environment's .env, pulls the image and recreates the container.
set -eu

env_name="$1"
image_tag="$2"
domain="$3"
port="$4"

case "$env_name" in
  prod|hml) ;;
  *) echo "unknown environment: $env_name" >&2; exit 1 ;;
esac

dir="/opt/docker/quickcast/$env_name"
mkdir -p "$dir"
cp "$(dirname "$0")/docker-compose.yml" "$dir/docker-compose.yml"

# Settings that are not managed by the deploy (TURN, limits) go in
# $dir/override.env and survive every deploy.
touch "$dir/override.env"
{
  cat "$dir/override.env"
  echo "ENV_NAME=$env_name"
  echo "IMAGE_TAG=$image_tag"
  echo "DOMAIN=$domain"
  echo "APP_PORT=$port"
} > "$dir/.env"

cd "$dir"
docker compose -p "quickcast-$env_name" pull
docker compose -p "quickcast-$env_name" up -d --remove-orphans

# Wait for the image healthcheck.
i=0
while [ $i -lt 30 ]; do
  status="$(docker inspect -f '{{.State.Health.Status}}' "quickcast-$env_name" 2>/dev/null || echo none)"
  if [ "$status" = "healthy" ]; then
    echo "quickcast-$env_name healthy ($image_tag)"
    docker image prune -f >/dev/null
    exit 0
  fi
  i=$((i + 1))
  sleep 2
done
echo "quickcast-$env_name not healthy after 60s (status: $status)" >&2
docker logs --tail 50 "quickcast-$env_name" >&2 || true
exit 1
