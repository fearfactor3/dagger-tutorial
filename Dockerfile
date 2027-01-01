# ---- build stage ----
FROM golang:1.27 AS builder

WORKDIR /src

# Only what the build needs, so that local files never get in
COPY go.mod go.sum ./
COPY cmd/ cmd/
COPY internal/ internal/

# Inject version + build timestamp at compile time
ARG VERSION=dev
ARG BUILD_TIME=unknown
ARG GIT_COMMIT=unknown

# The caches stay between builds. Modules are downloaded here, and only those that the API uses.
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build \
    -ldflags "-s -w \
      -X main.version=${VERSION} \
      -X main.buildTime=${BUILD_TIME} \
      -X main.gitCommit=${GIT_COMMIT}" \
    -o /out/api \
    ./cmd/api

# ---- runtime stage ----
FROM gcr.io/distroless/static:nonroot

COPY --from=builder /out/api /app/api

# The nonroot user of distroless; numeric, so that the host can check it is not root.
USER 65532:65532

EXPOSE 8080
ENTRYPOINT ["/app/api"]
