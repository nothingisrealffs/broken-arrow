# Docker File Server (minimal memory footprint)

This project is a tiny static file server written in Go and packaged with a small multi-stage Dockerfile. It is optimized to produce a small, low-memory runtime container.

- Files to serve should be bind-mounted into the container at `/app`.
- The server will force downloads with `Content-Disposition` so browsers download files instead of attempting to preview them.

Quick start (from project root):

Build the image:

```bash
# from /Users/michael/games/docker-fileserver
docker build -t docker-fileserver:latest .
```

docker run --rm -p 8080:8080 -v "$(pwd)/files:/app:ro" docker-fileserver:latest
Run the container, mounting your `files/` directory into `/app` (now uses port `8085`):

```bash
# assume you have a local folder ./files with content
docker run --rm -p 8085:8085 -v "$(pwd)/files:/app:ro" docker-fileserver:latest
```

Then open `http://localhost:8085/` in a browser or `curl -O http://localhost:8085/yourfile.ext` to download.

- Options:
- Change the listening address: `-addr ":8085"` (default)
- Change the root directory inside the container: `-root "/app"` (default)

Advanced: produce an even smaller image with `scratch` or `distroless` if you need absolute minimal image size. The current `alpine` runtime is a pragmatic balance between tiny size and compatibility.

Security note: bind-mounting host directories into containers gives the container access to those files. Only mount directories you trust.

docker compose build
docker compose up -d
docker network create proxy
Docker Compose
----------------

A simplified `docker-compose.yml` is included for local or server use. By default it publishes port `8085` to the host so you can access the service directly at `http://localhost:8085/`.

Example workflow:

```bash
# from project root
docker compose build
docker compose up -d
```

Notes:
- The compose file publishes port `8085` to the host (`8085:8085`) for straightforward Docker/Podman access.
- If you prefer to run the service purely behind an existing reverse proxy that handles TLS and auth (Cloudflare, Traefik, Caddy, nginx), edit `docker-compose.yml` to remove the `ports:` line and attach the service to your proxy's Docker network instead.
