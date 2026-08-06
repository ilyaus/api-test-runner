#!/usr/bin/env bash
set -euo pipefail

repo_root=$(cd -- "$(dirname -- "$0")/.." && pwd)
state_dir="$repo_root/.local/mock-notes-service"
pid_file="$state_dir/pid"
log_file="$state_dir/service.log"
listen_addr="${MOCK_NOTES_LISTEN_ADDR:-127.0.0.1:18080}"
health_url="http://${listen_addr}/healthz"

mkdir -p "$state_dir"

if [[ -f "$pid_file" ]]; then
	pid=$(<"$pid_file")
	if kill -0 "$pid" 2>/dev/null; then
		echo "mock-notes-service already running on $listen_addr (pid $pid)"
		exit 0
	fi
	rm -f "$pid_file"
fi

cd "$repo_root"
nohup env MOCK_NOTES_LISTEN_ADDR="$listen_addr" go run ./cmd/mock-notes-service >"$log_file" 2>&1 &
pid=$!
echo "$pid" >"$pid_file"

for _ in {1..50}; do
	if curl -fsS "$health_url" >/dev/null 2>&1; then
		echo "mock-notes-service started on $listen_addr"
		exit 0
	fi
	if ! kill -0 "$pid" 2>/dev/null; then
		echo "mock-notes-service failed to start; see $log_file" >&2
		exit 1
	fi
	perl -e 'select(undef, undef, undef, 0.1)'
done

echo "mock-notes-service did not become healthy; see $log_file" >&2
exit 1
