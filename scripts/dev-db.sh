#!/bin/sh
# Starter eller stopper en lokal PostgreSQL kun til projektet (macOS/Homebrew).
set -eu
bin=${PG_BIN:-$(brew --prefix postgresql@18)/bin}
dir=${DEV_DB_DIR:-$HOME/Library/Caches/fortidsminder-dev}
port=5433
case "${1:-start}" in
start)
	mkdir -p "$dir"
	[ -d "$dir/pg" ] || "$bin/initdb" -D "$dir/pg" -U fortidsminder -A trust -E UTF8 --locale=C >/dev/null
	"$bin/pg_ctl" -D "$dir/pg" status >/dev/null ||
		"$bin/pg_ctl" -D "$dir/pg" -l "$dir/pg.log" -w -o "-p $port -c listen_addresses=127.0.0.1 -c unix_socket_directories=''" start
	for db in fortidsminder fortidsminder_test; do
		"$bin/psql" -h 127.0.0.1 -p $port -U fortidsminder -d postgres -Atc "SELECT 1 FROM pg_database WHERE datname = '$db'" | grep -q 1 ||
			"$bin/createdb" -h 127.0.0.1 -p $port -U fortidsminder "$db"
	done
	echo "DATABASE_URL=postgres://fortidsminder@127.0.0.1:$port/fortidsminder"
	;;
stop) "$bin/pg_ctl" -D "$dir/pg" -m fast stop ;;
*) echo "brug: $0 start|stop" >&2; exit 2 ;;
esac
