# MyCasa-CLI release build

`release/build.sh` builds `dist/linux-amd64-casaos-cli-<release/VERSION>.tar.gz` (+ `.sha256`), laid out like the
upstream asset (`build/sysroot/{etc/bash_completion.d,usr/bin}`), without upx.

## Generated API clients

`codegen/` is gitignored and produced by `go generate` (see `main.go`) at build time, from the OpenAPI specs
committed in `specs/`. Those specs are the ones at the upstream service tags that the MyCasa release set is based on (not upstream `main`, and not the MyCasa tags):

| spec | source |
|---|---|
| app_management.yaml | upstream CasaOS-AppManagement v0.4.10-alpha2 |
| casaos.yaml | upstream CasaOS v0.4.15 |
| local_storage.yaml | upstream CasaOS-LocalStorage v0.4.4 |
| message_bus.yaml | upstream CasaOS-MessageBus v0.4.4-3-alpha2 |
| user_service.yaml | upstream CasaOS-UserService v0.4.8 |

`specs/app_management.yaml` has two `CLI-LOCAL` edits: `ComposeApp` and `ContainerSummary` no longer map to
compose-go / docker-compose Go types (this drops docker, moby, distribution and compose from the binary and their
advisories). `ContainerSummary` is `internal/composeapi`.
`go generate` runs `oapi-codegen@v1.16.3` through the Go module proxy, so the build needs network access.
The CLI has no commands for the image update API that MyCasa-AppManagement v1.3.4 added, because its spec is the v0.4.10-alpha2 one.
When bumping a service, refresh its spec in `specs/`.
