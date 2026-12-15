# syntax=docker/dockerfile:1

# ---- build stage ----
FROM --platform=$BUILDPLATFORM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
ARG TARGETOS TARGETARCH
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/crudify .

# ---- runtime stage ----
FROM gcr.io/distroless/static-debian12:nonroot
# Links the image to your repo on GHCR (edit OWNER/REPO).
LABEL org.opencontainers.image.source="https://github.com/rizkyjayusman/crudify"
COPY --from=build /out/crudify /crudify
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/crudify"]
