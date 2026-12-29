# NoahDrive als Container für PC (amd64) und Raspberry Pi (arm64).
# Selbst bauen: docker build --pull -t noahdrive .
FROM --platform=$BUILDPLATFORM golang:1-alpine AS bau
WORKDIR /quelle
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN mkdir -p /app/lizenzen /leer && cp -r ki handbuecher /app/ && cp lizenzen/* /app/lizenzen/ && cp docker/HAFTUNG.txt /app/ \
 && go version -m /usr/local/go/bin/go | head -1 > /app/lizenzen/versionen.txt && go list -m all >> /app/lizenzen/versionen.txt \
 && sh docker/lizenzen.sh > /app/lizenzen/go-module.txt
# Das vollständige Programm für USB-Sticks, damit man NoahDrive auch aus dem Container weitergeben kann.
RUN sh bauen.sh && mkdir /app/stick && cp -r dist/NoahDrive/. /app/stick/ && rm -rf /app/stick/Inhalte dist
ARG TARGETOS TARGETARCH
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -ldflags "-s -w" -o /app/noahdrive .

FROM gcr.io/distroless/static-debian13:latest
COPY --from=bau /app /app
COPY --from=bau --chown=65532:65532 /leer /daten
# Startet als root, richtet die Rechte am Ordner ein und läuft dann ohne Root-Rechte weiter (benutzer_linux.go).
USER 0:0
ENV NOAHDRIVE_CONTAINER=1
VOLUME /daten
EXPOSE 8480 8481
HEALTHCHECK --interval=30s --timeout=6s --start-period=20s CMD ["/app/noahdrive", "-gesund"]
ENTRYPOINT ["/app/noahdrive", "-ordner", "/daten"]
LABEL org.opencontainers.image.title="NoahDrive" \
      org.opencontainers.image.description="Offline-Bibliothek mit Wikipedia, Karten, Ratgebern und KI im Browser. Keine Haftung, Nutzung auf eigene Gefahr." \
      org.opencontainers.image.source="https://github.com/cars1011/noahdrive" \
      org.opencontainers.image.licenses="GPL-3.0-only"
