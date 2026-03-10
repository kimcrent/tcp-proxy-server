# Docker + GitHub Actions deploy

## 1) Add GitHub repository secrets

- `SERVER_HOST` = `82.40.38.98`
- `SERVER_USER` = `k1epa`
- `SERVER_SSH_KEY` = private key for GitHub Actions access to the server
- `GHCR_USERNAME` = your GitHub username
- `GHCR_TOKEN` = GitHub PAT with `read:packages`

## 2) How deploy works

- Push to `main` triggers `.github/workflows/deploy.yml`
- CI builds and pushes two images to GHCR:
  - `ghcr.io/<owner>/tcp-proxy-server-app:latest`
  - `ghcr.io/<owner>/tcp-proxy-server-app:<commit_sha>`
  - `ghcr.io/<owner>/tcp-echo-server:latest`
  - `ghcr.io/<owner>/tcp-echo-server:<commit_sha>`
- CD logs into the server, updates `/home/k1epa/tcp-proxy-server/docker-compose.yml`, pulls both images and restarts containers.

## 3) Manual check on server

```bash
ssh k1epa@82.40.38.98
cd /home/k1epa/tcp-proxy-server
docker compose ps
docker logs --tail=100 tcp-proxy-server
docker logs --tail=100 tcp-echo-server
```
