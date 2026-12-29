FROM golang:1.27-alpine AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/procmosaic ./cmd/procmosaic

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=build /out/procmosaic /usr/local/bin/procmosaic
ENTRYPOINT ["procmosaic"]
