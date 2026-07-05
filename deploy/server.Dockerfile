# Multi-stage build for the Statly server with the embedded dashboard.

# 1) Build the SvelteKit dashboard.
FROM node:22 AS web
WORKDIR /web
COPY web/package.json web/package-lock.json* ./
RUN npm ci || npm install
COPY web/ ./
RUN npm run build

# 2) Build the Go server, embedding the dashboard (-tags embedweb).
FROM golang:1.26 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /web/build ./web/build
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux go build -tags embedweb \
	-ldflags "-s -w -X main.version=${VERSION}" \
	-o /out/statly ./server/cmd/statly

# 3) Minimal runtime image: no shell, no package manager, non-root.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/statly /usr/local/bin/statly
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/statly"]
