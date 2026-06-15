# simple-http

A minimal HTTP server built with [Echo v5](https://github.com/labstack/echo) that responds with the pod hostname. Used as a test workload in a local k3s cluster.

## What it does

- Listens on port `8080`
- `GET /` returns `Hello, World from: <hostname>`
- Graceful shutdown on `SIGINT` / `SIGTERM`

## Docker image

Images are published to the GitHub Container Registry on every version tag:

```
ghcr.io/<owner>/simple-http:<version>
```

Platforms: `linux/arm64`

## Releasing a new version

1. Tag the commit with a semver version:

   ```sh
   git tag v1.2.3
   git push origin v1.2.3
   ```

2. GitHub Actions (`.github/workflows/release.yml`) triggers automatically and pushes these tags to `ghcr.io`:
   - `v1.2.3`
   - `v1.2`
   - `latest`

## k3s usage

```yaml
image: ghcr.io/<owner>/simple-http:latest
```
