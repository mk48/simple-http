# simple-http

A minimal HTTP server built with [Echo v5](https://github.com/labstack/echo) that responds with the pod hostname. Used as a test workload in a local k3s cluster.

## What it does

- Listens on port `8080`
- `GET /` returns `Hello, World from: <hostname>`
- Graceful shutdown on `SIGINT` / `SIGTERM`

## Docker image

Images are published to the GitHub Container Registry on every push to `main`:

```
ghcr.io/<owner>/simple-http:<build-number>
ghcr.io/<owner>/simple-http:latest
```

Platforms: `linux/arm64`

## Releasing

Push to `main` — GitHub Actions (`.github/workflows/release.yml`) triggers automatically and publishes the image tagged with the workflow run number and `latest`.

## k3s usage

```yaml
image: ghcr.io/<owner>/simple-http:latest
```
