FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
ARG TARGETOS
ARG TARGETARCH

WORKDIR /app

COPY go.mod .
COPY go.sum .
COPY main.go .
COPY cmd/ cmd/
COPY apis/ apis/
COPY metrics/ metrics/

RUN go mod download

RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags="-s -w" -o upaqmetrics .

FROM alpine:3

WORKDIR /app

COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /app/upaqmetrics .

EXPOSE 9090
CMD ["/app/upaqmetrics", "serve"]
