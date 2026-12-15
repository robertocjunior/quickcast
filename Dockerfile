# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG VERSION=dev
ARG CODENAME=
ARG TARGETOS=linux
ARG TARGETARCH=amd64

RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -trimpath \
    -ldflags="-s -w -X main.version=${VERSION} -X 'main.codename=${CODENAME}'" \
    -o /out/quickcast .

FROM gcr.io/distroless/static-debian12:nonroot

LABEL org.opencontainers.image.title="QuickCast" \
      org.opencontainers.image.description="Minimal WebRTC screen sharing with 9-digit shortened links" \
      org.opencontainers.image.source="https://github.com/robertocjunior/quickcast" \
      org.opencontainers.image.licenses="AGPL-3.0-or-later"

ENV PORT=8080

COPY --from=builder /out/quickcast /quickcast

EXPOSE 8080

USER nonroot:nonroot

HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD ["/quickcast", "-healthcheck"]

ENTRYPOINT ["/quickcast"]
