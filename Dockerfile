# syntax=docker/dockerfile:1
# Image of 06-architecture.md, "Packaging and installation". Both build stages run on the
# build platform and cross-compile, so a multi-platform build needs no emulation.

FROM --platform=$BUILDPLATFORM node:26.15.0-alpine AS frontend
WORKDIR /src
COPY frontend/package.json frontend/package-lock.json frontend/
RUN cd frontend && npm ci
COPY . .
RUN cd frontend && npm run build

FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine AS backend
ARG TARGETOS TARGETARCH VERSION=dev COMMIT=
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /src/internal/web/dist internal/web/dist
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath \
		-ldflags "-s -w -X github.com/spushjo/wtrain/internal/cli.Version=$VERSION -X github.com/spushjo/wtrain/internal/cli.Commit=$COMMIT" -o /out/wtrain ./cmd/wtrain \
	&& mkdir /out/data

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=backend /out/wtrain /wtrain
# A new volume copies this directory's owner, so the nonroot user can write /data.
COPY --from=backend --chown=65532:65532 /out/data /data
ENV WTRAIN_DATA_DIR=/data
VOLUME /data
EXPOSE 8484
HEALTHCHECK CMD ["/wtrain", "healthcheck"]
ENTRYPOINT ["/wtrain"]
CMD ["run"]
