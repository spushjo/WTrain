#!/bin/sh
# make docker: the image of 06-architecture.md, "Packaging and installation", and docker-compose.yml started
# from a copy in bin/docker-test (08-git-and-ci.md, "Makefile targets"). Needs Docker with Compose and curl.
set -eu

cd "$(dirname "$0")/.."
image=${1:?usage: deploy/docker-test.sh IMAGE}
base=gcr.io/distroless/static-debian12:nonroot
max_bytes=30000000
work=bin/docker-test
project=wtrain-docker-test
created=

fail() {
	echo "docker-test: FAIL: $*" >&2
	if [ -f "$work/docker-compose.yml" ]; then
		(cd "$work" && docker compose -p "$project" logs --no-color) >&2 || true
	fi
	exit 1
}

cleanup() {
	if [ -n "$created" ]; then docker rm -f "$created" > /dev/null 2>&1 || true; fi
	if [ -f "$work/docker-compose.yml" ]; then
		# On Linux ./data belongs to the image's user, so only a container can empty it.
		(cd "$work" && docker compose -p "$project" run --rm cleanup && docker compose -p "$project" down --volumes) > /dev/null 2>&1 || true
	fi
}
trap cleanup EXIT
trap 'exit 1' INT TERM

inspect() { docker image inspect --format "$1" "$image"; }

# export_of IMAGE FILE: writes the file system of a container made from IMAGE to the tar FILE.
export_of() {
	created=$(docker create "$1" never-started)
	docker export --output "$2" "$created"
	docker rm "$created" > /dev/null
	created=
}

echo "docker-test: the image's configuration"
case $(inspect '{{json .Config.Env}}') in
	*'"WTRAIN_DATA_DIR=/data"'*) ;;
	*) fail "the image does not set WTRAIN_DATA_DIR=/data" ;;
esac
volumes=$(inspect '{{json .Config.Volumes}}')
[ "$volumes" = '{"/data":{}}' ] || fail "the image's volumes are '$volumes', not /data alone"
ports=$(inspect '{{json .Config.ExposedPorts}}')
[ "$ports" = '{"8484/tcp":{}}' ] || fail "the image exposes '$ports', not 8484/tcp alone"
health=$(inspect '{{if .Config.Healthcheck}}{{json .Config.Healthcheck.Test}}{{end}}')
[ "$health" = '["CMD","/wtrain","healthcheck"]' ] || fail "the image's health check is '$health', not wtrain healthcheck"

echo "docker-test: the final stage is $base with only the binary"
docker pull --quiet "$base" > /dev/null
mkdir -p "$work"
export_of "$base" "$work/base.tar"
export_of "$image" "$work/image.tar"
tar -tf "$work/base.tar" | sort > "$work/base.files"
tar -tf "$work/image.tar" | sort > "$work/image.files"
removed=$(comm -23 "$work/base.files" "$work/image.files")
[ -z "$removed" ] || fail "the image lacks files of $base: $removed"
added=$(comm -13 "$work/base.files" "$work/image.files" | tr '\n' ' ')
[ "$added" = "data/ wtrain " ] || fail "the image adds '$added' to $base, not the binary and the data directory alone"

echo "docker-test: non-root and under 30 MB"
user=$(inspect '{{.Config.User}}')
case $user in
	'' | 0 | 0:* | root | root:*) fail "the image runs as root (user '$user')" ;;
esac
# The download size (I52-2): docker save writes compressed or plain layers, depending on the image store.
size=$(docker save "$image" | gzip -c | wc -c | tr -d ' ')
[ "$size" -lt "$max_bytes" ] || fail "the compressed image is $size bytes, not under 30 MB"
unpacked=$(wc -c < "$work/image.tar" | tr -d ' ')
echo "docker-test: user $user, $size bytes compressed, $unpacked bytes unpacked"

echo "docker-test: docker compose up from the repository's docker-compose.yml"
[ -f docker-compose.yml ] || fail "the repository has no docker-compose.yml"
cleanup
rm -rf "$work"
mkdir -p "$work"
cp docker-compose.yml "$work/"
# Compose merges this file into docker-compose.yml by its name: the image under test, a free port, and a way to empty ./data.
cat > "$work/docker-compose.override.yml" << EOF
services:
  wtrain:
    image: $image
    ports: !override
      - "127.0.0.1::8484"
  cleanup:
    image: busybox:1.37.0
    profiles: [cleanup]
    command: ["find", "/data", "-mindepth", "1", "-delete"]
    volumes:
      - ./data:/data
EOF
start=$(date +%s)
(cd "$work" && docker compose -p "$project" up --detach --wait --wait-timeout 120) \
	|| fail "the service did not become healthy within 120 s"
echo "docker-test: healthy after $(($(date +%s) - start)) s"
[ -f "$work/data/wtrain.db" ] || fail "./data/wtrain.db was not created on the host"
address=$(cd "$work" && docker compose -p "$project" port wtrain 8484)
curl -fsS "http://$address/healthz" > /dev/null || fail "http://$address/healthz does not answer from the host"
(cd "$work" && docker compose -p "$project" logs --no-color wtrain) | grep -q 'Password: ' \
	|| fail "the first start did not print the owner's password to the log"
process_user=$(cd "$work" && docker compose -p "$project" top wtrain \
	| awk 'NR == 1 { for (i = 1; i <= NF; i++) if ($i == "UID") col = i; next } /wtrain run/ { print $col }')
case $process_user in
	'' | 0 | root) fail "the server process runs as '$process_user'" ;;
esac

echo "docker-test: PASS"
