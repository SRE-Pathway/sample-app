# Cross-compiles natively on the build host for each target platform (no QEMU emulation of the Go build).
FROM --platform=$BUILDPLATFORM golang:1.26 AS build
ARG TARGETOS TARGETARCH APP_VERSION=unknown
WORKDIR /src
COPY go.mod ./
COPY *.go ./
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w -X main.version=${APP_VERSION}" -o /out/sample-app .

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/sample-app /sample-app
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/sample-app"]
