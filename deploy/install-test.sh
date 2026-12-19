#!/bin/sh
# make install-test: install.sh in a debian:13-slim container with systemd, against releases served over HTTP
# (08-git-and-ci.md, "Makefile targets"). Needs Docker, python3, Go, and bin/release from make release-artifacts.
set -eu

cd "$(dirname "$0")/.."
work=bin/install-test
port=18484
releases=http://host.docker.internal:$port
image=wtrain-install-test
cid=
server=

fail() {
	echo "install-test: FAIL: $*" >&2
	if [ -n "$cid" ]; then
		docker exec "$cid" journalctl --no-pager -n 40 -u wtrain.service -u wtrain-backup.service >&2 || true
	fi
	exit 1
}

cleanup() {
	if [ -n "$cid" ]; then docker rm -f "$cid" > /dev/null 2>&1 || true; fi
	if [ -n "$server" ]; then kill "$server" 2> /dev/null || true; fi
}
trap cleanup EXIT
trap 'exit 1' INT TERM

in_box() { docker exec "$cid" "$@"; }

# installer RELEASE_DIR [ARGS...]: runs install.sh in the container with WTRAIN_RELEASE_URL at bin/install-test/RELEASE_DIR.
installer() {
	dir=$1
	shift
	docker exec -e WTRAIN_RELEASE_URL="$releases/$dir/" "$cid" sh /root/install.sh "$@"
}

command -v docker > /dev/null 2>&1 || fail "Docker is needed to run a Debian container with systemd"

new_tarball=$(find bin/release -name 'wtrain_*_linux_amd64.tar.gz' | head -n 1)
[ -n "$new_tarball" ] || fail "no linux/amd64 tarball in bin/release; run make release-artifacts first"

rm -rf "$work"
mkdir -p "$work/new" "$work/old" "$work/tampered" "$work/old-build"

# The release under test.
cp "$new_tarball" bin/release/SHA256SUMS "$work/new/"

# The same tarball with one byte appended, listed with its true checksum.
cp "$new_tarball" bin/release/SHA256SUMS "$work/tampered/"
printf 'x' >> "$work/tampered/$(basename "$new_tarball")"

# An older release, one schema version behind: the commit before the newest migration was added.
newest_migration=$(git log -1 --diff-filter=A --format=%H HEAD -- 'internal/database/migrations/0*.go')
[ -n "$newest_migration" ] || fail "no commit adds a migration; fetch the full history (fetch-depth: 0)"
src=$work/old-src
mkdir -p "$src"
git archive "$newest_migration^" | tar -x -C "$src"
make -s -C "$src" dist-stub COMMIT=old
main_pkg=.; [ -d "$src/cmd/wtrain" ] && main_pkg=./cmd/wtrain
(cd "$src" && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags "-X main.version=v0.0.0-old -X github.com/spushjo/wtrain/internal/cli.Version=v0.0.0-old" -o ../old-build/wtrain "$main_pkg")
rm -rf "$src"
cp deploy/systemd/wtrain.service deploy/systemd/wtrain-backup.service deploy/systemd/wtrain-backup.timer "$work/old-build/"
tar -czf "$work/old/wtrain_0.0.0-old_linux_amd64.tar.gz" -C "$work/old-build" wtrain wtrain.service wtrain-backup.service wtrain-backup.timer
(cd "$work/old" && sha256sum wtrain_0.0.0-old_linux_amd64.tar.gz > SHA256SUMS)

python3 -m http.server "$port" --bind 0.0.0.0 --directory "$work" > "$work/http.log" 2>&1 &
server=$!

docker build --quiet --tag "$image" - > /dev/null << 'EOF'
FROM debian:13-slim
RUN apt-get update && apt-get install --yes --no-install-recommends systemd systemd-sysv curl ca-certificates \
	&& rm -rf /var/lib/apt/lists/*
CMD ["/lib/systemd/systemd"]
EOF
cid=$(docker run --detach --privileged --cgroupns=host --volume /sys/fs/cgroup:/sys/fs/cgroup:rw \
	--tmpfs /run --tmpfs /run/lock --add-host=host.docker.internal:host-gateway "$image")
docker cp install.sh "$cid:/root/install.sh"

booted=
for _ in $(seq 60); do
	state=$(in_box systemctl is-system-running 2> /dev/null || true)
	if [ "$state" = running ] || [ "$state" = degraded ]; then
		booted=yes
		break
	fi
	sleep 1
done
[ -n "$booted" ] || fail "systemd in the container did not finish booting within 60 s (state: ${state:-none})"

echo "install-test: a tampered tarball is refused before anything is installed"
if installer tampered > "$work/tampered.out" 2>&1; then
	cat "$work/tampered.out" >&2
	fail "install.sh accepted a tarball whose checksum does not match SHA256SUMS"
fi
grep -qi 'checksum' "$work/tampered.out" || { cat "$work/tampered.out" >&2; fail "the refusal does not name the checksum failure"; }
for path in /usr/local/bin/wtrain /etc/default/wtrain /var/lib/wtrain /etc/systemd/system/wtrain.service; do
	if in_box test -e "$path"; then fail "a refused install left $path behind"; fi
done
if in_box id wtrain > /dev/null 2>&1; then fail "a refused install created the wtrain user"; fi

echo "install-test: first install of the older release"
start=$(date +%s)
installer old > "$work/install.out" 2>&1 || { cat "$work/install.out" >&2; fail "install.sh failed on a fresh system"; }
password=$(sed -n 's/^|  Password: \([^ ]*\) *|$/\1/p' "$work/install.out")
[ -n "$password" ] || { cat "$work/install.out" >&2; fail "install.sh printed no generated password"; }
# shellcheck disable=SC2016 # expanded inside the container
env_line=$(in_box sh -c '. /etc/default/wtrain && echo "$WTRAIN_LISTEN $WTRAIN_BASE_PATH"')
listen=${env_line% *}
base=${env_line#* }
app_port=${listen#:}
case $app_port in
	'' | *[!0-9]*) fail "WTRAIN_LISTEN is not :<port>, got $listen" ;;
esac
if [ "$app_port" -lt 20000 ] || [ "$app_port" -gt 60000 ]; then fail "the port $app_port is outside 20000-60000"; fi
printf '%s\n' "$base" | grep -Eq '^/[a-z0-9]{8}/$' || fail "WTRAIN_BASE_PATH is not a random 8-character path, got $base"
grep -q ":$app_port$base" "$work/install.out" || { cat "$work/install.out" >&2; fail "install.sh did not print the URL with port $app_port and base path $base"; }
login() {
	in_box curl -fsS -o /dev/null -H 'Content-Type: application/json' \
		-d "{\"username\":\"owner\",\"password\":\"$password\"}" "http://127.0.0.1:$app_port${base}api/v1/auth/login"
}
login || fail "the printed credentials do not log in"
elapsed=$(($(date +%s) - start))
[ "$elapsed" -le 120 ] || fail "the first install took ${elapsed} s to a working login, over 120 s"
echo "install-test: installed and logged in after ${elapsed} s"

[ "$(in_box stat -c '%a %U' /var/lib/wtrain)" = "700 wtrain" ] || fail "/var/lib/wtrain is not 0700 and owned by wtrain"
[ "$(in_box stat -c '%U' /var/lib/wtrain/wtrain.db)" = wtrain ] || fail "the database is not owned by the wtrain user"
in_box test -x /usr/local/bin/wtrain || fail "/usr/local/bin/wtrain is missing"
in_box systemctl is-enabled --quiet wtrain.service || fail "wtrain.service is not enabled"
in_box systemctl is-enabled --quiet wtrain-backup.timer || fail "wtrain-backup.timer is not enabled"
in_box systemctl is-active --quiet wtrain-backup.timer || fail "wtrain-backup.timer is not started"
in_box /usr/local/bin/wtrain version | grep -q '^wtrain 0.0.0-old ' || fail "the installed binary is not the older release"

if installer new > "$work/reinstall.out" 2>&1; then fail "a second install without --upgrade went ahead over an installed system"; fi

echo "install-test: upgrade to the release under test"
env_before=$(in_box sha256sum /etc/default/wtrain)
installer new --upgrade > "$work/upgrade.out" 2>&1 || { cat "$work/upgrade.out" >&2; fail "install.sh --upgrade failed"; }
[ "$(in_box sha256sum /etc/default/wtrain)" = "$env_before" ] || fail "the upgrade changed /etc/default/wtrain"
if in_box /usr/local/bin/wtrain version | grep -q '^wtrain 0.0.0-old '; then fail "the upgrade did not replace the binary"; fi
in_box systemctl is-active --quiet wtrain.service || fail "wtrain.service is not running after the upgrade"
# shellcheck disable=SC2016 # expanded inside the container
in_box sh -c 'ls /var/lib/wtrain/backups/wtrain-pre-v*.db' > /dev/null 2>&1 \
	|| fail "no pre-migration backup in /var/lib/wtrain/backups after an upgrade that changed the schema"
login || fail "the owner's password no longer logs in after the upgrade"

echo "install-test: the scheduled backup runs"
in_box systemctl start wtrain-backup.service || fail "wtrain-backup.service failed"
# shellcheck disable=SC2016 # expanded inside the container
in_box sh -c 'ls /var/lib/wtrain/backups/wtrain-backup-*.db' > /dev/null 2>&1 || fail "wtrain-backup.service wrote no backup"

echo "install-test: PASS"
