FROM golang:1.25.4 AS builder

WORKDIR /src

COPY go.mod go.sum ./

RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download

COPY . .

ENV CGO_ENABLED=0 GOOS=linux

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go build -o /bin/control ./cmd/control/main.go && \
    go build -o /bin/decide ./cmd/decide/main.go && \
    go build -o /bin/events ./cmd/events/main.go && \
    go build -o /bin/notif ./cmd/notif/main.go

FROM debian:trixie-slim AS final

ENV TZ=UTC LANG=C.UTF-8

RUN --mount=type=cache,target=/var/cache/apt \
    --mount=type=cache,target=/var/lib/apt/lists \
    apt-get update && \
    apt-get install -y --no-install-recommends ca-certificates curl tzdata && \
    rm -rf /var/lib/apt/lists/*

ARG UID=10001
RUN useradd -u ${UID} -r -g root -s /sbin/nologin appuser

COPY --from=builder --chown=appuser:root /bin/control /bin/control
COPY --from=builder --chown=appuser:root /bin/decide /bin/decide
COPY --from=builder --chown=appuser:root /bin/events /bin/events
COPY --from=builder --chown=appuser:root /bin/notif /bin/notif
COPY --from=builder --chown=appuser:root /src/docs /docs

USER appuser

EXPOSE 8080

CMD ["/bin/control"]