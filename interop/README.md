# Interop matrix

Pairs the evcc-io stack with the enbility stack in one test binary, over real
SHIP on the local machine (mDNS discovery, TLS, websocket). Each scenario runs
in four combinations of server and client stack:

| server \ client | fork | upstream |
| --------------- | ---- | -------- |
| fork            | fork regression | wire incompatibility |
| upstream        | wire incompatibility | upstream bug |

A scenario that fails in only one cell points at the side named there.

## Run

```sh
go test -race -count=1 .                  # whole matrix
INTEROP_ROUNDS=50 go test -race -run TestStress .
INTEROP_LOG=1 go test -run TestLPC -v .   # print the stacks' error logs
```

## Layout

- `fork/node.go`: one EEBUS service per role (`cs`, `eg`, `mu`, `gcp`, `ma`)
  behind an API of plain Go values. Written against `github.com/evcc-io/*`.
- `upstream/node.go`: generated from it by `go generate` with the import path
  rewritten to `github.com/enbility/*`. Do not edit.
- `matrix_test.go`: scenarios and the stress overlay. Uses only the plain API,
  so one scenario drives both stacks.

The enbility version under test is the `github.com/enbility/eebus-go` line in
`go.mod`. Bump it with `go get github.com/enbility/eebus-go@dev`.

## Coverage

Use cases where both stacks implement both actors: LPC and LPP (`cs`/`eg`),
MPC (`mu`/`ma`), MGCP (`gcp`/`ma`). Use cases with only a client actor need a
simulated device and are not covered.

A use case API that differs between the stacks breaks `go generate`'s output at
compile time. That is a finding too: record it, then narrow the wrapper.
