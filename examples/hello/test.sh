#!/bin/sh
# Starts the example, tests it in Chrome and stops it.
set -eu
./hello -addr localhost:8099 &
server=$!
trap 'kill $server' EXIT
for _ in 1 2 3 4 5 6 7 8 9 10; do
  curl -sf -o /dev/null http://localhost:8099/ && break
  sleep 0.5
done
node test.mjs http://localhost:8099
