# ---- build stage ----
FROM golang:1.27 AS builder

WORKDIR /src

# Cache dependencies before copying source
COPY go.mod go.sum* ./
RUN go mod download

# Only what the build needs, so that local files never get in
COPY cmd/ cmd/
COPY internal/ internal/

# Inject version + build timestamp at compile time
ARG VERSION=dev
ARG BUILD_TIME=unknown
ARG GIT_COMMIT=unknown

RUN CGO_ENABLED=0 GOOS=linux go build \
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
