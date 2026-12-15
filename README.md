# crudify

A small CRUD REST API in Go (standard library only, in-memory storage),
packaged as a ~8 MB distroless Docker image and published to GitHub
Container Registry (GHCR).

## API

| Method | Path          | Description      | Success |
|--------|---------------|------------------|---------|
| GET    | `/healthz`    | Health check     | 200     |
| GET    | `/version`    | Running version  | 200     |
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

**Multi-platform builds:** if you get `Multi-platform build is not supported
for the docker driver`, create a buildx builder once with
`docker buildx create --name multiarch --driver docker-container --use --bootstrap`.
You can instead turn on "Use containerd for pulling and storing images" in
Docker Desktop's settings.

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

## Releases and versioning (automated)

Version numbers follow [SemVer](https://semver.org) and come from
[Conventional Commits](https://www.conventionalcommits.org) via
[release-please](https://github.com/googleapis/release-please).

| Commit message                  | Next release (from 1.4.2) |
|---------------------------------|---------------------------|
| `fix: handle empty name`        | 1.4.3 (patch)             |
| `feat: add search endpoint`     | 1.5.0 (minor)             |
| `feat!: rename /items` or a `BREAKING CHANGE:` footer | 2.0.0 (major) |
| `chore:`, `docs:`, `test:` ...  | no release                |

While the version is below 1.0, a breaking change bumps the minor number instead.

How a release happens:

1. Merge commits to `main`. release-please opens or updates a
   **"chore(main): release X.Y.Z"** pull request with the next version and a
   `CHANGELOG.md` entry.
2. Merge that pull request when you're ready to ship. release-please tags
   `vX.Y.Z`, creates a GitHub Release, and calls `docker.yml` to publish the
   image.
3. The image is tagged `X.Y.Z`, `X.Y`, `X` (from 1.0 on) and `latest`. The
   binary reports the version at `GET /version` and in its startup log.

| Image tag     | Meaning                                   | Moves? |
|---------------|-------------------------------------------|--------|
| `1.4.2`       | That exact release                        | never  |
| `1.4`         | Newest 1.4.x patch                        | yes    |
| `1`           | Newest 1.x release                        | yes    |
| `latest`      | Newest release                            | yes    |
| `main`, `sha-abc1234` | Unreleased builds from `main`     | `main` moves |

Pin production to an exact version (or `@sha256:` digest), never `latest`.
Never re-push an existing version tag; ship a new patch instead.

One-time repo setting: go to Settings → Actions → General → Workflow
permissions, select **Read and write permissions**, and check **Allow GitHub
Actions to create and approve pull requests**. Without these, release-please
can't open its pull request.

Current version is tracked in `.release-please-manifest.json` (starts at
`0.1.0`). Tags created by release-please don't trigger other workflows (a
GitHub rule for `GITHUB_TOKEN`), which is why `release-please.yml` calls
`docker.yml` directly instead of relying on the tag push.

## Publish automatically with GitHub Actions

`.github/workflows/docker.yml` runs the tests, builds a multi-arch image
(amd64 and arm64) and pushes it to `ghcr.io/<owner>/<repo>`. It uses the built-in
`GITHUB_TOKEN`, so you don't need a PAT.

| Trigger                    | Tags pushed                              |
|----------------------------|------------------------------------------|
| push to `main`             | `main`, `sha-<short>`                    |
| release-please release     | `1.2.3`, `1.2`, `1`\*, `latest`          |
| manual tag `v1.2.3` push   | `1.2.3`, `1.2`, `1`\*, `latest`, `sha-<short>` |
| pull request               | builds only, doesn't push                |

\* The major-only tag is skipped for 0.x versions.

Set it up:

```sh
git init && git add . && git commit -m "Initial commit"
gh repo create crudify --public --source=. --push     # or create on github.com and push
# from now on, releases come from merging the release-please PR
```

If the push step fails with `403 permission_denied`, go to repo Settings →
Actions → General → Workflow permissions and select "Read and write
permissions". If the package was first pushed manually, also go to Package
settings → Manage Actions access and add the repo with the **Write** role.
