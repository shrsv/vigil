# The build machine for local AppImages; matches the release workflow.
FROM ubuntu:22.04
ARG GO_VERSION
ARG NODE_VERSION
ARG WAILS_VERSION
RUN apt-get update && DEBIAN_FRONTEND=noninteractive apt-get install -y --no-install-recommends \
    build-essential pkg-config ca-certificates curl wget file xz-utils patchelf desktop-file-utils \
    libgtk-3-dev libwebkit2gtk-4.1-dev librsvg2-dev libx11-dev libxi-dev
RUN curl -fsSL "https://go.dev/dl/go${GO_VERSION}.linux-amd64.tar.gz" | tar -xz -C /usr/local \
    && curl -fsSL "https://nodejs.org/dist/v${NODE_VERSION}/node-v${NODE_VERSION}-linux-x64.tar.xz" | tar -xJ -C /usr/local --strip-components=1
ENV PATH=/usr/local/go/bin:/go/bin:$PATH GOPATH=/go
RUN go install "github.com/wailsapp/wails/v3/cmd/wails3@${WAILS_VERSION}" && chmod -R a+rwX /go
