# syntax=docker/dockerfile:1.7
FROM golang:1.25 AS builder

ARG TARGETOS
ARG TARGETARCH
ENV GOOS=$TARGETOS
ENV GOARCH=$TARGETARCH

WORKDIR /src

COPY cmd ./cmd
COPY pkg ./pkg
COPY internal ./internal
COPY config.yaml ./
COPY go.mod go.sum ./

RUN --mount=type=secret,id=github_user \
    --mount=type=secret,id=github_password \
    export GITHUB_USER=$(cat /run/secrets/github_user) && \
    export GITHUB_PASSWORD=$(cat /run/secrets/github_password) && \
    echo -e "machine github.com\nlogin ${GITHUB_USER}\npassword ${GITHUB_PASSWORD}" > "${HOME}/.netrc" && \
    chmod 600 "${HOME}/.netrc" && \
    go mod download && \
    rm -f "${HOME}/.netrc"

RUN CGO_ENABLED=0 go build -a -o application cmd/app/main.go

FROM alpine AS main

WORKDIR /

COPY --from=builder /src/application .
COPY --from=builder /src/config.yaml .

ENTRYPOINT ["./application"]