# syntax=docker/dockerfile:1
FROM golang:1.27.4 AS build

WORKDIR /src
COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/lcp ./cmd/lcp/lcp.go

FROM alpine:3.20.2

RUN apk update && apk add --no-cache ca-certificates=20261020-r0 tzdata=2026b-r0

WORKDIR /src
COPY --from=build /bin/lcp /bin/lcp

CMD ["/bin/lcp"]
