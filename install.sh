#!/bin/sh
# Installs or upgrades WTrain on a Linux host with systemd (06-architecture.md, "Packaging and installation").
# Usage, as root: sh install.sh [--upgrade] [--version vX.Y.Z]
set -eu

prefix=/usr/local/bin
data_dir=/var/lib/wtrain
env_file=/etc/default/wtrain
unit_dir=/etc/systemd/system
units="wtrain.service wtrain-backup.service wtrain-backup.timer"

die() {
	echo "install.sh: $*" >&2
	exit 1
}

upgrade=
version=
while [ $# -gt 0 ]; do
	case $1 in
		--upgrade) upgrade=yes ;;
		--version)
			[ $# -gt 1 ] || die "--version needs a tag such as v1.2.3"
			version=$2
			shift
			;;
		-h | --help)
			echo "usage: install.sh [--upgrade] [--version vX.Y.Z]"
			exit 0
			;;
		*) die "unknown argument $1 (usage: install.sh [--upgrade] [--version vX.Y.Z])" ;;
	esac
	shift
done

[ "$(id -u)" -eq 0 ] || die "run me as root"
for tool in curl sha256sum tar systemctl useradd runuser; do
	command -v "$tool" > /dev/null 2>&1 || die "$tool is missing; install it and run me again"
done
if [ -n "$upgrade" ]; then
	[ -f "$env_file" ] || die "WTrain is not installed here ($env_file is missing); run me without --upgrade"
else
	[ ! -e "$env_file" ] || die "WTrain is already installed ($env_file exists); run me with --upgrade"
fi

case $(uname -m) in
	x86_64 | amd64) arch=amd64 ;;
	aarch64 | arm64) arch=arm64 ;;
	armv7l | armv7*) arch=armv7 ;;
	*) die "no release for the architecture $(uname -m)" ;;
esac

if [ -n "${WTRAIN_RELEASE_URL:-}" ]; then
	release_url=$WTRAIN_RELEASE_URL
elif [ -n "$version" ]; then
	release_url=https://github.com/spushjo/wtrain/releases/download/$version/
else
	release_url=https://github.com/spushjo/wtrain/releases/latest/download/
fi

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
trap 'exit 1' INT TERM

echo "Downloading from $release_url"
curl -fsSL -o "$tmp/SHA256SUMS" "${release_url}SHA256SUMS" || die "could not download ${release_url}SHA256SUMS"
# The checksum list names every archive of the release, so it also tells the tarball's name.
tarball=$(awk '{ sub(/^\*/, "", $2); print $2 }' "$tmp/SHA256SUMS" | grep -E "^wtrain_[^_/]+_linux_${arch}\.tar\.gz$" || true)
if [ -z "$tarball" ] || [ "$(printf '%s\n' "$tarball" | wc -l)" -ne 1 ]; then
	die "SHA256SUMS lists no single tarball for linux/$arch"
fi
curl -fsSL -o "$tmp/$tarball" "$release_url$tarball" || die "could not download $release_url$tarball"
if ! (cd "$tmp" && sha256sum --check --ignore-missing --quiet SHA256SUMS); then
	die "checksum verification failed for $tarball: it does not match SHA256SUMS; nothing was installed"
fi
mkdir "$tmp/files"
tar -xzf "$tmp/$tarball" -C "$tmp/files"
for file in wtrain $units; do
	[ -f "$tmp/files/$file" ] || die "$tarball holds no $file; nothing was installed"
done

if ! id wtrain > /dev/null 2>&1; then
	useradd --system --user-group --home-dir "$data_dir" --no-create-home --shell /usr/sbin/nologin wtrain
fi
install -d -m 0700 -o wtrain -g wtrain "$data_dir"
install -m 0755 "$tmp/files/wtrain" "$prefix/wtrain.new"
mv -f "$prefix/wtrain.new" "$prefix/wtrain"
for unit in $units; do
	install -m 0644 "$tmp/files/$unit" "$unit_dir/$unit"
done
systemctl daemon-reload

# Reads /proc/net/tcp*: a port is taken when a listening socket (state 0A) holds it.
port_taken() {
	hex=$(printf '%04X' "$1")
	cat /proc/net/tcp /proc/net/tcp6 2> /dev/null | awk -v hex="$hex" '$4 == "0A" && $2 ~ (":" hex "$") { found = 1 } END { exit !found }'
}

if [ -z "$upgrade" ]; then
	port=
	for _ in 1 2 3 4 5 6 7 8 9 10; do
		candidate=$((20000 + $(od -An -N4 -tu4 /dev/urandom | tr -d ' ') % 40001))
		if ! port_taken "$candidate"; then
			port=$candidate
			break
		fi
	done
	[ -n "$port" ] || die "found no free port between 20000 and 60000"
	base_path=/$(LC_ALL=C tr -dc 'a-z0-9' < /dev/urandom | head -c 8)/
	umask 022
	printf '%s\n' "# WTrain configuration (06-architecture.md, \"Configuration\"); restart wtrain.service after a change." \
		"WTRAIN_LISTEN=:$port" "WTRAIN_BASE_PATH=$base_path" > "$env_file.new"
	mv -f "$env_file.new" "$env_file"
fi

# shellcheck disable=SC1090 # the file this script writes
. "$env_file"
port=${WTRAIN_LISTEN##*:}

# as_wtrain CMD...: runs the binary as the service does, with the service's environment.
as_wtrain() {
	(
		set -a
		# shellcheck disable=SC1090 # the file this script writes
		. "$env_file"
		exec runuser -u wtrain -- "$prefix/wtrain" "$@"
	)
}

if [ -z "$upgrade" ]; then
	# Credentials go to this terminal only, never to the journal (06-architecture.md, "Authentication and security").
	as_wtrain admin init > "$tmp/credentials" || die "wtrain admin init failed; see the message above"
	systemctl enable --now wtrain.service wtrain-backup.timer
else
	systemctl enable --now wtrain-backup.timer
	systemctl restart wtrain.service
fi

# An upgrade backs up and migrates before it serves, so give the health check time.
healthy=
for _ in $(seq 120); do
	if as_wtrain healthcheck 2> /dev/null; then
		healthy=yes
		break
	fi
	sleep 1
done
[ -n "$healthy" ] || die "wtrain.service is not healthy after 120 s; see journalctl -u wtrain.service"

installed=$("$prefix/wtrain" version)
if [ -n "$upgrade" ]; then
	echo "Upgraded: $installed. Your settings in $env_file are unchanged."
else
	echo "Installed: $installed."
	grep '^[+|]' "$tmp/credentials"
fi
scheme=http
if [ -n "${WTRAIN_TLS_CERT_FILE:-}" ]; then scheme=https; fi
echo "Open $scheme://$(uname -n):$port$WTRAIN_BASE_PATH (on this machine: $scheme://127.0.0.1:$port$WTRAIN_BASE_PATH) to log in."
