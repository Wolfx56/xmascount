FROM node:24-alpine AS web
WORKDIR /src/web
RUN corepack enable
COPY web/package.json web/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm build

FROM golang:1.26-alpine AS build
WORKDIR /src
ARG VERSION=dev
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/dist ./web/dist
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath \
    -ldflags="-s -w -X github.com/Wolfx56/xmascount/internal/version.Version=${VERSION}" \
    -o /out/xmascount ./cmd/server

FROM gcr.io/distroless/static-debian12
COPY --from=build /out/xmascount /xmascount
VOLUME ["/data"]
ENV XMAS_DB=/data/xmascount.db
EXPOSE 8080
ENTRYPOINT ["/xmascount"]
