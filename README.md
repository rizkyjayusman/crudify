# crudify

A small CRUD REST API in Go (standard library only, in-memory storage),
packaged as a ~8 MB distroless Docker image and published to GitHub
Container Registry (GHCR).

## API

| Method | Path          | Description      | Success |
|--------|---------------|------------------|---------|
| GET    | `/healthz`    | Health check     | 200     |
| GET    | `/items`      | List items       | 200     |
| POST   | `/items`      | Create item      | 201     |
| GET    | `/items/{id}` | Get one item     | 200     |
| PUT    | `/items/{id}` | Replace item     | 200     |
| DELETE | `/items/{id}` | Delete item      | 204     |

Body for POST/PUT: `{"name": "Pen", "description": "blue", "price": 1.5}`
(`name` is required, `price` must be >= 0).

> Data lives in memory, so it resets on restart. Swap `internal/store` for a
> Postgres/SQLite implementation when you need persistence.

## Run locally

```sh
go test ./...
go run .                      # listens on :8080 (override with PORT=...)

curl -X POST localhost:8080/items -d '{"name":"Pen","price":1.5}'
curl localhost:8080/items
curl -X PUT localhost:8080/items/1 -d '{"name":"Pencil","price":0.5}'
curl -X DELETE localhost:8080/items/1
```

## Build the Docker image

```sh
docker build -t crudify:local .
docker run --rm -p 8080:8080 crudify:local
```

The Dockerfile has two stages. The first compiles a static binary with
`golang:1.24-alpine`. The second copies that binary into
`gcr.io/distroless/static-debian12:nonroot`, which has no shell or package
manager and runs as a non-root user.

## Publish to GHCR manually

### 1. Create a Personal Access Token (classic)

GitHub → Settings → Developer settings → Personal access tokens → Tokens (classic)
→ Generate new token. Select the scopes **`write:packages`** and **`read:packages`**
(add `delete:packages` if you want to delete images). Copy the token.

### 2. Log in

```sh
export GH_USER=your-github-username      # must be lowercase in image names
export CR_PAT=ghp_xxx                    # the token from step 1
echo "$CR_PAT" | docker login ghcr.io -u "$GH_USER" --password-stdin
```

### 3. Tag and push

```sh
docker tag crudify:local ghcr.io/$GH_USER/crudify:0.1.0
docker tag crudify:local ghcr.io/$GH_USER/crudify:latest
docker push ghcr.io/$GH_USER/crudify:0.1.0
docker push ghcr.io/$GH_USER/crudify:latest
```

**Apple Silicon note:** a plain `docker build` on an M-series Mac produces an
`arm64` image, which won't run on most `amd64` servers. Push a multi-arch image
instead:

```sh
docker buildx build --platform linux/amd64,linux/arm64 \
  -t ghcr.io/$GH_USER/crudify:0.1.0 \
  -t ghcr.io/$GH_USER/crudify:latest \
  --push .
```

### 4. Make it public (optional)

New packages start **private**. Go to `https://github.com/$GH_USER?tab=packages`
→ crudify → Package settings → Change visibility → Public. On the same page,
"Connect repository" links the package to your repo. The `LABEL
org.opencontainers.image.source` in the Dockerfile does this automatically;
change `OWNER` there to your username.

### 5. Pull and run from anywhere

```sh
docker pull ghcr.io/$GH_USER/crudify:latest
docker run --rm -p 8080:8080 ghcr.io/$GH_USER/crudify:latest
```

## Publish automatically with GitHub Actions

`.github/workflows/docker.yml` runs the tests, builds a multi-arch image
(amd64 and arm64) and pushes it to `ghcr.io/<owner>/<repo>`. It uses the built-in
`GITHUB_TOKEN`, so you don't need a PAT.

| Trigger             | Tags pushed                          |
|---------------------|--------------------------------------|
| push to `main`      | `main`, `latest`, `sha-<short>`      |
| push tag `v1.2.3`   | `1.2.3`, `sha-<short>`               |
| pull request        | builds only, doesn't push            |

Set it up:

```sh
git init && git add . && git commit -m "Initial commit"
gh repo create crudify --public --source=. --push     # or create on github.com and push
git tag v0.1.0 && git push origin v0.1.0               # release build
```

If the push step fails with `403 permission_denied`, go to repo Settings →
Actions → General → Workflow permissions and select "Read and write
permissions". If the package was first pushed manually, also go to Package
settings → Manage Actions access and add the repo with the **Write** role.
