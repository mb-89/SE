#!/bin/sh
# Builds the door spike (stripped) and runs the bench. Output: results/bench.txt and results/sizes.txt.
set -e
cd "$(dirname "$0")"
B=bin; mkdir -p $B results
S='-ldflags=-s -w'
go build "$S" -o $B/base ./cmd/base
go build "$S" -o $B/client-nats ./cmd/client-nats
go build "$S" -o $B/client-unix ./cmd/client-unix
go build "$S" -o $B/client-http ./cmd/client-http
go build "$S" -tags nats -o $B/server-nats ./cmd/server
go build "$S" -tags unix_door -o $B/server-unix ./cmd/server
go build "$S" -tags http_door -o $B/server-http ./cmd/server
go build "$S" -tags "nats unix_door http_door" -o $B/server-all ./cmd/server
go build -o $B/bench ./cmd/bench
for os in linux windows; do
  for c in base client-nats client-unix client-http; do
    printf '%s %s %s\n' $os $c $(GOOS=$os go build "$S" -o /dev/stdout ./cmd/$c | wc -c)
  done
  for t in nats unix_door http_door; do
    printf '%s server-%s %s\n' $os $t $(GOOS=$os go build "$S" -tags $t -o /dev/stdout ./cmd/server | wc -c)
  done
done | tee results/sizes.txt
$B/bench $B | tee results/bench.txt
