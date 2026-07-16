FROM golang:1.25.6-alpine AS builder

RUN apk add --no-cache git make protoc curl

WORKDIR /app

RUN go env -w GOPRIVATE=go-clean-architecture && \
    go env -w GONOSUMDB=go-clean-architecture

COPY Makefile ./
COPY lib/tools/ ./lib/tools/
COPY lib/ ./lib/
COPY third_party/ ./third_party/
COPY services/ ./services/

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    cd /app && \
    echo 'go 1.24' > go.work && \
    echo '' >> go.work && \
    echo 'use (' >> go.work && \
    echo '    ./lib/db' >> go.work && \
    echo '    ./lib/env' >> go.work && \
    echo '    ./lib/helper' >> go.work && \
    echo '    ./lib/logger' >> go.work && \
    echo '    ./lib/oauth2' >> go.work && \
    echo '    ./lib/proto' >> go.work && \
    echo '    ./lib/sdk' >> go.work && \
    echo '    ./lib/tools' >> go.work && \
    echo '    ./services/__SERVICE__' >> go.work && \
    echo ')' >> go.work && \
    go work sync && \
    cd /app/services/__SERVICE__ && go mod download

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/app/.cache/protoc \
    cd /app && make init-project && \
    mkdir -p services/__SERVICE__/auth-options && \
    cp lib/proto/auth-options/auth-options.proto services/__SERVICE__/auth-options/

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    --mount=type=cache,target=/app/.cache/protoc \
    cd /app && make protov2 SERVICE=__SERVICE__

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    cd /app/services/__SERVICE__ && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -ldflags="-w -s" -o /bin/__SERVICE__ ./main.go

FROM gcr.io/distroless/base-debian12 AS runtime

COPY --from=builder /bin/__SERVICE__ /bin/__SERVICE__
COPY --from=builder /app/services/__SERVICE__/swagger-ui ./services/__SERVICE__/swagger-ui
COPY --from=builder /app/services/__SERVICE__/swagger ./services/__SERVICE__/swagger

EXPOSE 28100 29000

USER 65534:65534

ENTRYPOINT ["/bin/__SERVICE__"]
