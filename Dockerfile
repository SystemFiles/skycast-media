# Official Docker Library Go image, pulled from the public ECR mirror so a
# daemonless build does not depend on Docker Hub. The binary is static.
FROM public.ecr.aws/docker/library/golang:1.27.4-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,id=gomod,target=/go/pkg/mod \
    go mod download
COPY . .
RUN --mount=type=cache,id=gomod,target=/go/pkg/mod \
    --mount=type=cache,id=gobuild,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/skycast-media-mcp ./cmd/skycast-media-mcp

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/skycast-media-mcp /skycast-media-mcp
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/skycast-media-mcp"]
