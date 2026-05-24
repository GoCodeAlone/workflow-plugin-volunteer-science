# CLAUDE.md — workflow-plugin-volunteer-science

External gRPC plugin for volunteer science provider catalog metadata consumed
by Workflow and `workflow-compute`.

## Build & Test

```sh
go build ./...
go test ./... -v -race -count=1
```

## Cross-compile

```sh
GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -ldflags="-s -w" -o workflow-plugin-volunteer-science ./cmd/workflow-plugin-volunteer-science/
```

## Structure

- `cmd/workflow-plugin-volunteer-science/main.go` — external plugin entrypoint
- `internal/plugin.go` — Workflow plugin manifest
- `catalog/folding.go` — public Folding@home provider catalog metadata
- `catalog/types.go` — public JSON-compatible provider catalog types
- `plugin.json` — registry-facing plugin manifest
- `.goreleaser.yaml` — GoReleaser v2 config for releases
- `.github/workflows/ci.yml` — build, test, vet, and plugin contract validation
- `.github/workflows/release.yml` — tagged release pipeline
