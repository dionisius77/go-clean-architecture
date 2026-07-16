FROM golang:1.25-bookworm

# Install required system packages and Docker CLI
RUN apt-get update && apt-get install -y --no-install-recommends \
    protobuf-compiler \
    git \
    make \
    curl \
    jq \
    ca-certificates \
    && install -m 0755 -d /etc/apt/keyrings \
    && curl -fsSL https://download.docker.com/linux/debian/gpg -o /etc/apt/keyrings/docker.asc \
    && chmod a+r /etc/apt/keyrings/docker.asc \
    && echo "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.asc] \
       https://download.docker.com/linux/debian bookworm stable" > /etc/apt/sources.list.d/docker.list \
    && apt-get update \
    && apt-get install -y --no-install-recommends docker-ce-cli docker-buildx-plugin \
    && rm -rf /var/lib/apt/lists/*

# Install Go linter and formatter utilities
RUN go install mvdan.cc/gofumpt@latest && \
    go install golang.org/x/tools/cmd/goimports@latest && \
    go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# Install protobuf plugins
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@latest && \
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest && \
    go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest && \
    go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@latest && \
    go install github.com/envoyproxy/protoc-gen-validate@latest

# Install deployment tool
RUN go install github.com/dionisius77/dply/dply@v1.5.1

# Ensure GOPATH binaries are in system-wide PATH
ENV PATH="/go/bin:${PATH}"

# Disable Git ownership safety checks to support GHA container mount environments seamlessly
RUN git config --global --add safe.directory '*'

WORKDIR /workspace
