# dagger-tutorial

A minimal Go HTTP API demonstrating a production-grade CI/CD setup with [Dagger](https://dagger.io), Docker, and GitHub Actions.

## Endpoints

| Method | Path       | Description                          |
|--------|------------|--------------------------------------|
| GET    | `/health`  | Liveness check — returns `status: ok` + timestamp |
| GET    | `/version` | Build version, git commit, build time |
| GET    | `/info`    | Hostname, Go version, OS/arch        |

## Requirements

- Go 1.27+
- Docker (for `make docker-build` / `make pipeline`)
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
make              # list all targets
make all          # lint + test + build
make build        # compile binary to bin/api
make test         # go test -race + coverage summary
make lint         # golangci-lint
make fmt          # gofmt -w -s
make tidy         # go mod tidy + verify
make run          # build and start server on :8080
make clean        # remove bin/ and coverage files
make docker-build # build Docker image
make docker-run   # build + run Docker image on :8080
make pipeline     # run full Dagger CI pipeline locally
```

## Project layout

```text
.
├── cmd/api/
│   ├── main.go          # server wiring, graceful shutdown
│   └── main_test.go     # route tests
├── internal/api/
│   ├── handlers.go      # HTTP handlers + response types
│   └── handlers_test.go # handler tests
├── ci/
│   └── main.go          # Dagger pipeline (vet + test → build → smoke test → publish)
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

Runs five stages, with vet and test in parallel:

1. **Vet** — `go vet ./...`
2. **Test** — `go test -race ./...`
3. **Build** — the image in the `Dockerfile`
4. **Smoke test** — runs the image, then checks `/health` and the version in `/version`
5. **Publish** — pushes the image if `REGISTRY`, `REGISTRY_USER` and `REGISTRY_PASSWORD` are all set; otherwise skipped

Run it locally:

```bash
make pipeline

# push to a registry, with REGISTRY_PASSWORD already exported
REGISTRY=ghcr.io/yourorg/dagger-tutorial REGISTRY_USER=you IMAGE_TAG=v1.0.0 make pipeline
```

The image is built for the processor of the machine that runs the pipeline. One published from an Apple silicon Mac does not run on an Intel or AMD server.

`dagger.lock` pins the Go image for vet and tests, but not the images in the `Dockerfile`. When you update Go, delete `dagger.lock`, run `make pipeline` and commit the new file.

### GitHub Actions (`.github/workflows/ci.yml`)

| Trigger        | Action                                          |
|----------------|-------------------------------------------------|
| Pull request   | Check the Go modules for known vulnerabilities, then run the Dagger pipeline, including the image build |
| Push to `main` | The same                                        |

CI builds the image but never pushes it to a registry.

### Linting

The hooks in `.pre-commit-config.yaml` check the files you change, on each commit and in CI (`lint.yml`). The hooks, their rules, and the workflows for linting and pull request titles are shared from [github-configurations](https://github.com/fearfactor3/github-configurations). The Dockerfile hook needs Docker.

```bash
make pre-commit-install # once
make pre-commit         # run the hooks on staged files
```

## Configuration

| Variable    | Default | Description            |
|-------------|---------|------------------------|
| `PORT`      | `8080`  | HTTP listen port       |
| `REGISTRY`  | —       | Image registry (Dagger push) |
| `REGISTRY_USER` | —   | Registry user (Dagger push) |
| `REGISTRY_PASSWORD` | — | Registry password (Dagger push) |
| `IMAGE_TAG` | from git | Image tag (`make`)    |

`make` sets the commit and build time from git and the clock.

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
