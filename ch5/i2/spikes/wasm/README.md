# Spike: WebAssembly modules in the hub (measurement for DEC-U44)

Bottom line: a module in wazero is about 12 times slower than native Go for a 1 KB JSON message. An empty call is near free. A module fault does not stop the host.

## How to run

1. `cd guest && GOOS=wasip1 GOARCH=wasm go build -buildmode=c-shared -o ../host/guest.wasm .`
2. `cd host && go run .`

The guest is a wasip1 reactor. It exports `bufptr`, `handle`, `compute` and `noop`. The host is wazero v1.12.0 with the compiler engine.

## Numbers (managed Linux cloud container, 4 cores)

| Measure | Result |
|---|---|
| 1 KB JSON message, decode, change, encode | native 22 µs, wasm 256 µs (about 12 times) |
| Sieve to 5,000,000 | wasm 1.4 to 7 times slower (noisy) |
| Empty call into a module | 0.03 µs |
| Compile the module | 0.9 s; from the compile cache 36 ms |
| Start one instance | 4.4 ms |
| Swap an instance (new instance, drop the old one) | 5.8 ms |
| Linear memory per instance | 8 MB |
| 4 instances on 4 goroutines | 3.9 times the throughput of one |
| Module fault (panic in the guest) | the call returns an error; the host stays alive |

## Limits

- `//go:wasmexport` functions must not block. A module cannot wait on a door or a timer inside a call.
- Not the reference machine. Windows numbers are open.
