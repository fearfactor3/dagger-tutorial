# ---- build stage ----
FROM golang:1.26 AS builder

WORKDIR /src

# Cache dependencies before copying source
COPY go.mod go.sum* ./
RUN go mod download

COPY . .

# Inject version + build timestamp at compile time
ARG VERSION=dev
ARG BUILD_TIME=unknown
ARG GIT_COMMIT=unknown

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags "-s -w \
      -X main.version=${VERSION} \
      -X main.buildTime=${BUILD_TIME} \
      -X main.gitCommit=${GIT_COMMIT}" \
    -o /out/api \
    ./cmd/api

# ---- runtime stage ----
FROM gcr.io/distroless/static:nonroot

COPY --from=builder /out/api /app/api

# distroless/static:nonroot defaults to uid 65532; explicit USER satisfies scanners.
USER nonroot:nonroot

EXPOSE 8080
ENTRYPOINT ["/app/api"]
