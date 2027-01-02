# MyCasa-CLI

[![CI](https://github.com/craigmoyle/MyCasa-CLI/actions/workflows/ci.yml/badge.svg)](https://github.com/craigmoyle/MyCasa-CLI/actions/workflows/ci.yml)

This is the MyCasa fork of IceWhale's [CasaOS-CLI](https://github.com/IceWhaleTech/CasaOS-CLI). [MyCasa](https://github.com/craigmoyle/MyCasa) is a maintained fork of CasaOS, which is end-of-life upstream. It is not affiliated with or endorsed by IceWhale.

`casaos-cli` is a command-line tool to interact with the CasaOS API, for testing and diagnosing.

## Version

v0.4.20, based on upstream tag `v0.4.4-3-alpha1`. Release: [v0.4.20](https://github.com/craigmoyle/MyCasa-CLI/releases/tag/v0.4.20); asset `linux-amd64-casaos-cli-v0.4.20.tar.gz` (with a `.sha256` file next to it). There was no v0.4.18.

## What MyCasa changed

- Dependencies raised, Go 1.26 (needed by `golang.org/x/net` v0.65.0). No advisory counts are recorded for this component.
- `casaos-cli message-bus subscribe stream` replaces `subscribe socketio`: Socket.IO is gone. It needs MyCasa-MessageBus with `/v2/message_bus/stream`.
- The generated API clients come from OpenAPI specs pinned in `specs/` at the service tags MyCasa targets, not from upstream `main`. The compose and docker types were dropped from the AppManagement spec, which removes docker, moby, distribution and compose from the binary. See [release/README.md](release/README.md).
- Reproducible build, release workflow, Dependabot, actions on Node 24.

## Usage

```text
casaos-cli [command]

Services
  app-management All compose app management and store related commands
  local-storage  All local storage related commands
  message-bus    All message bus related commands

Additional Commands:
  completion     Generate the autocompletion script for the specified shell
  help           Help about any command
  version        Show version

Flags:
  -h, --help              help for casaos-cli
  -u, --root-url string   root url of CasaOS API (default "localhost:80")
```

Also: `casaos-cli gateway` and `casaos-cli user`. Use `casaos-cli [command] --help`.

## Build

`release/build.sh` builds `dist/linux-amd64-casaos-cli-<version>.tar.gz` and its `.sha256`. `go generate` needs network access (it runs oapi-codegen through the Go module proxy). In Docker:

```bash
docker run --rm --platform linux/amd64 -v "$PWD":/src -w /src \
  -e COMMIT=$(git rev-parse --short HEAD) -e SOURCE_DATE_EPOCH=$(git log -1 --format=%ct) \
  golang:1 release/build.sh
```

## Release

Push a tag `v*` that matches `release/VERSION`. The workflow `.github/workflows/release-craig.yml` builds the tarball and uploads it, with its `.sha256`, to the GitHub release for that tag. Upstream's workflows are disabled (`*.disabled`).

## Install and update

This component is installed as part of the MyCasa release set, not on its own. On an existing CasaOS install:

```bash
curl -fsSLo update.sh https://raw.githubusercontent.com/craigmoyle/MyCasa/main/update.sh
sudo bash update.sh --check
sudo bash update.sh
```

See the [MyCasa README](https://github.com/craigmoyle/MyCasa#readme) for scope, what is tested, rollback, and the other components.
Binaries, services, config paths (`/etc/casaos`, `/var/lib/casaos`), Go module paths and release asset names keep the CasaOS names on purpose, so existing installs and updates keep working.

## Credits and licence

CasaOS was created by IceWhale Technology and its contributors. MyCasa keeps upstream's history and licence: Apache License 2.0, in [LICENSE](LICENSE). Not endorsed by IceWhale. Upstream: <https://github.com/IceWhaleTech/CasaOS-CLI>.
