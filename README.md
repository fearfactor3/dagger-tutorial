# dagger-tutorial

A minimal Go HTTP API demonstrating a production-grade CI/CD setup with [Dagger](https://dagger.io), Docker, and GitHub Actions.

## Endpoints

| Method | Path       | Description                          |
|--------|------------|--------------------------------------|
| GET    | `/health`  | Liveness check — returns `status: ok` + timestamp |
| GET    | `/version` | Build version, git commit, build time |
| GET    | `/info`    | Hostname, Go version, OS/arch        |

## Requirements

- Go 1.22+
- Docker (for `make docker-build` / `make pipeline`)
- [Dagger CLI](https://docs.dagger.io/install) (for `make pipeline`)
- [golangci-lint](https://golangci-lint.run/usage/install/) (for `make lint`)

## Quick start

```bash
# run locally
make run

# smoke-test
curl localhost:8080/health
curl localhost:8080/version
curl localhost:8080/info
```

## Make targets

```text
make              # lint + test + build
make build        # compile binary to bin/api
make test         # go test -race + coverage summary
make lint         # golangci-lint
make fmt          # gofmt -w -s
make tidy         # go mod tidy + verify
make run          # build and start server on :8080
make clean        # remove bin/, coverage.out
make docker-build # build Docker image
make docker-run   # build + run Docker image on :8080
make pipeline     # run full Dagger CI pipeline locally
make help         # list all targets
```

## Project layout

```text
.
├── cmd/api/
│   ├── main.go          # server wiring, graceful shutdown
│   ├── handlers.go      # HTTP handlers + response types
│   └── handlers_test.go # table-driven tests
├── ci/
│   └── main.go          # Dagger pipeline (test → build → publish)
├── .github/workflows/
│   ├── ci.yml           # runs the Dagger pipeline
│   ├── lint.yml         # runs the pre-commit hooks
│   └── pr-title.yml     # checks the PR title and adds a label
├── Dockerfile            # multi-stage: builder → distroless
├── Makefile
└── go.mod
```

## CI/CD

### Dagger pipeline (`ci/main.go`)

Runs three stages, with test and vet in parallel:

1. **Test** — `go test -race ./...`
2. **Vet** — `go vet ./...`
3. **Build** — static binary with `-trimpath` and `-ldflags`
4. **Publish** — pushes to registry if `REGISTRY` env var is set; otherwise exports a local tarball

Run it locally:

```bash
make pipeline

# push to a registry
REGISTRY=ghcr.io/yourorg/dagger-tutorial IMAGE_TAG=v1.0.0 make pipeline
```

### GitHub Actions (`.github/workflows/ci.yml`)

| Trigger        | Action                                          |
|----------------|-------------------------------------------------|
| Pull request   | Run the Dagger pipeline, including the image build |
| Push to `main` | The same                                        |

CI builds the image but never pushes it to a registry.

### Linting

The hooks in `.pre-commit-config.yaml` run on each commit and in CI (`lint.yml`). The workflows for linting and pull request titles are shared from [github-configurations](https://github.com/fearfactor3/github-configurations). The Dockerfile hook needs Docker.

```bash
make pre-commit-install # once
make pre-commit         # run all hooks on all files
```

## Configuration

| Variable    | Default | Description            |
|-------------|---------|------------------------|
| `PORT`      | `8080`  | HTTP listen port       |
| `REGISTRY`  | —       | Image registry (Dagger push) |
| `IMAGE_TAG` | `latest`| Image tag              |
| `GIT_COMMIT`| `unknown` | Injected at build time |
| `BUILD_TIME`| `unknown` | Injected at build time |

## Docker

```bash
# build
docker build \
  --build-arg VERSION=v1.0.0 \
  --build-arg GIT_COMMIT=$(git rev-parse --short HEAD) \
  --build-arg BUILD_TIME=$(date -u +%Y-%m-%dT%H:%M:%SZ) \
  -t dagger-tutorial:v1.0.0 .

# run
docker run --rm -p 8080:8080 dagger-tutorial:v1.0.0
```

The runtime image is `gcr.io/distroless/static:nonroot` (~2 MB, no shell).
