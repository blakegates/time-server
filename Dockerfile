FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY go.mod ./
COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/timeserver-ui ./cmd/timeserver-ui

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=builder /out/timeserver-ui /usr/local/bin/timeserver-ui
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/timeserver-ui"]
CMD ["--mock", "--listen", ":8080"]
