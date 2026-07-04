<img src="/.github/assets/banner.svg" width="400px" align="right" />

### go-bd-gravityzone

Go CLI and library for the Bitdefender GravityZone Public API. Built on JSON-RPC 2.0 over HTTP Basic auth, with a cobra-based command surface and a typed Go client you can import standalone.

## Why it's useful

- **Typed Go client.** Every API method is a generic `jsonrpc.Request[T]` with a typed params struct and a typed response decoder. No `map[string]any` in user code; the compiler checks your params.
- **Subcommand CLI.** `endpoints list`, `groups tree`, `scans create`, `policies assign`, etc. Persistent `--api-key`/`--company-id` flags, `--format text|json` on every output, `--verbose` to dump wire traffic.
- **Compound workflows.** Two real-world operations that would otherwise be shell scripts are first-class subcommands:
  - `endpoints label-csv --csv users.csv` — match MACs to endpoint IDs and apply username labels in one pass.
  - `groups reconfigure --group <id> --module antimalware=on` — fan a reconfigure task across every endpoint in a group.
- **Stable output.** Group trees and endpoint lists sort deterministically (by name then ID), so output diffs cleanly between runs.
- **Module-aware.** Bitdefender organizes the API into modules (`network`, `policies`, `quarantine`, `packages`, …). Each module gets its own package with its API-path const; the dispatcher (`gz.NewRequest`) takes the path as a parameter, so new modules drop in without touching the core.

## Install

```
go install github.com/coval3nte/go-bd-gravityzone@latest
```

## Usage

```
bitdefender --api-key $KEY --company-id $CID groups tree
bitdefender --api-key $KEY --company-id $CID endpoints list --all --format json | jq 'length'
bitdefender --api-key $KEY --company-id $CID endpoints label-csv --csv users.csv --dry-run
bitdefender --api-key $KEY --company-id $CID groups reconfigure --group $GID --module antimalware=on --module firewall=on
bitdefender --api-key $KEY --company-id $CID scans create --ids $ID --type 1
bitdefender --api-key $KEY --company-id $CID policies assign --policy $PID --ids $ID
```

Global flags: `--api-key`, `--company-id`, `--api-url`, `--format text|json`, `--verbose`.

## Library

```go
import (
    "github.com/coval3nte/go-bd-gravityzone/gz"
    "github.com/coval3nte/go-bd-gravityzone/network"
)

client := gz.NewGravityZone("https://cloudgz.gravityzone.bitdefender.com/api", apiKey)
req := network.NewEndpointsList()
req.Params.SetCompany(companyId)
req.Params.SetPage(1)
req.Params.SetItemsPerPage(100)
resp, err := gz.NewRequest(client, network.GetApi(), req, nil)
list, err := network.DecodeEndpointsList(resp)
```

## Layout

```
cmd/        cobra subcommands (endpoints, groups, scans, policies)
gz/         GravityZone client + JSON-RPC dispatcher
network/    request/response types for the network API module
policies/   request/response types for the policies API module
jsonrpc/    generic Request[T] / Response[T] envelope
format/     text/json output formatter
helpers/    small shared utilities
```

## License

[MIT](./LICENSE)
