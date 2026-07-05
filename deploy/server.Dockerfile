# Multi-stage build for the Statly server.
#
# Later milestones add a web build stage:
#   FROM node:22 AS web  -> build SvelteKit -> copy dist into the Go embed dir
# For now this builds the pure-Go server binary.

FROM golang:1.26 AS build
WORKDIR /src

# Cache module downloads.
COPY go.mod go.sum* ./
RUN go mod download

# Build.
COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux go build \
	-ldflags "-s -w -X main.version=${VERSION}" \
	-o /out/statly ./server/cmd/statly

# Minimal runtime image: no shell, no package manager, non-root.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/statly /usr/local/bin/statly
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/statly"]
