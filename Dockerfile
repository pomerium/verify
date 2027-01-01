# The UI output is plain JS, so build it once on the native platform.
FROM --platform=$BUILDPLATFORM node:26.15.1-bookworm@sha256:46b1474ea201f33d5e7e48161021d9951de265d886ec0e638ebfb430ac3e84be AS ui
WORKDIR /build

COPY Makefile ./Makefile
COPY scripts/npm-ci-if-needed ./scripts/npm-ci-if-needed

COPY ./ui/ ./ui/
RUN --mount=type=cache,target=/root/.npm \
    make build-ui

# Go cross-compiles natively, so build on the native platform for the target.
FROM --platform=$BUILDPLATFORM golang:1.27.5-bookworm@sha256:d545147393d9f53226bb60624f0f53a6173493c9d3eb456ec800e15b9152036e AS build
WORKDIR /build

COPY . .
COPY --from=ui /build/ui/dist ./ui/dist
ARG TARGETOS TARGETARCH
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH make build-verify

FROM gcr.io/distroless/base-debian12:debug@sha256:0a5b69081973d7069cbeab49c24851dd517887767e934fc8e6f808ea08770ef4
COPY --from=build /build/bin/* /bin/
ENTRYPOINT ["/bin/verify"]
