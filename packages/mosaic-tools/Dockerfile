FROM alpine:3.20

RUN apk add --no-cache ca-certificates

COPY bin/mosaic-tools.sh /usr/local/bin/mosaic-tools
RUN chmod 0755 /usr/local/bin/mosaic-tools

ENTRYPOINT ["mosaic-tools"]
