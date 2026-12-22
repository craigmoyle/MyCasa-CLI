# Release build (craigmoyle fork)

`release/build.sh` builds `dist/linux-amd64-casaos-cli-<release/VERSION>.tar.gz` (+ `.sha256`), laid out like the
upstream asset (`build/sysroot/{etc/bash_completion.d,usr/bin}`), without upx.

## Generated API clients

`codegen/` is gitignored and produced by `go generate` (see `main.go`) at build time, from the OpenAPI specs
committed in `specs/`. Those specs are the ones at the service tags this fork targets (not upstream `main`):

| spec | source |
|---|---|
| app_management.yaml | CasaOS-AppManagement v0.4.10-alpha2 |
| casaos.yaml | CasaOS v0.4.15 |
| local_storage.yaml | CasaOS-LocalStorage v0.4.4 |
| message_bus.yaml | CasaOS-MessageBus v0.4.4-3-alpha2 |
| user_service.yaml | CasaOS-UserService v0.4.8 |

`specs/app_management.yaml` has two `CLI-LOCAL` edits: `ComposeApp` and `ContainerSummary` no longer map to
compose-go / docker-compose Go types (this drops docker, moby, distribution and compose from the binary and their
advisories). `ContainerSummary` is `internal/composeapi`.
`go generate` runs `oapi-codegen@v1.16.3` through the Go module proxy, so the build needs network access.
When bumping a service, refresh its spec in `specs/`.
