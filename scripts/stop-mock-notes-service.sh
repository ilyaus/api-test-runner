#!/usr/bin/env bash
set -euo pipefail

repo_root=$(cd -- "$(dirname -- "$0")/.." && pwd)
pid_file="$repo_root/.local/mock-notes-service/pid"

if [[ ! -f "$pid_file" ]]; then
	echo "mock-notes-service not running"
	exit 0
fi

pid=$(<"$pid_file")
if kill -0 "$pid" 2>/dev/null; then
	kill "$pid"
	for _ in {1..50}; do
		if ! kill -0 "$pid" 2>/dev/null; then
			rm -f "$pid_file"
			echo "mock-notes-service stopped"
			exit 0
		fi
		perl -e 'select(undef, undef, undef, 0.1)'
	done
	kill -9 "$pid" 2>/dev/null || true
fi

rm -f "$pid_file"
echo "mock-notes-service stopped"
