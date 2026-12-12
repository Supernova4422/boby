FROM golang:1.27-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY src ./src
COPY font_downloader ./font_downloader

RUN CGO_ENABLED=0 go build -trimpath -o /out/boby ./src/main

RUN mkdir -p /out/fonts && \
    if [ -f font_downloader/config.json ]; then \
        go build -o /tmp/font_download ./font_downloader && \
        /tmp/font_download font_downloader/config.json && \
        if [ -d /root/.fonts ]; then cp -r /root/.fonts/. /out/fonts/; fi; \
    fi

FROM alpine:3.25

RUN apk add --no-cache ca-certificates inkscape && \
    addgroup -S -g 1000 boby && \
    adduser -S -u 1000 -G boby boby && \
    mkdir -p /home/boby/.fonts /config && \
    chown -R boby:boby /home/boby /config

COPY --from=builder /out/boby /usr/local/bin/boby
COPY --from=builder --chown=boby:boby /out/fonts /home/boby/.fonts

USER boby
WORKDIR /home/boby

ENTRYPOINT ["/usr/local/bin/boby"]
CMD ["/config"]
