ARG ALPINE_VERSION=3.19
ARG GO_VERSION=1.24

FROM golang:${GO_VERSION}-alpine as base

RUN apk update && apk add --no-cache postgresql git gcc libc-dev
ENV CGO_ENABLED=0
RUN go install github.com/rubenv/sql-migrate/...@v1.8.0

WORKDIR /migrations

COPY . .

CMD sh -c "sql-migrate up -env=auth -config=/migrations/dbconfig.yaml && sql-migrate up -env=messaging -config=/migrations/dbconfig.yaml"
