# ── Build stage ────────────────────────────────────────────────
FROM golang:1.26-alpine3.23 AS build
WORKDIR /src

# Cache dependencies first
COPY go.mod go.sum ./
RUN go mod download

COPY . .
# CGO_ENABLED=0 → fully static binary (no libc dependency)
RUN CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags="-s -w" -o /app .

# ── Final stage ────────────────────────────────────────────────
# scratch = zero OS layer
FROM scratch
LABEL maintainer="M Kumaran"

COPY --from=build /app /

# Pull in CA certs so TLS to Azure/Postgres works
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

EXPOSE 8080

ENTRYPOINT ["/app"]
