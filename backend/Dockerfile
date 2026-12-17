# Optional Linux image. The Windows exe and installer stay the main way to
# ship; see README.md. DZI mode 4 is refused here, since extractCSV only has
# a Windows build.

FROM golang:1.22-bookworm AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/vid2canvas ./cmd/server

# Ubuntu (Debian-based) rather than Alpine: ffmpeg and the vips command-line
# tools come straight from apt, at the versions the tests ran with
# (ffmpeg 6.1, vips 8.15).
FROM ubuntu:24.04
RUN apt-get update \
	&& apt-get install -y --no-install-recommends ffmpeg libvips-tools ca-certificates \
	&& rm -rf /var/lib/apt/lists/* \
	&& useradd --system --home-dir /app app \
	&& mkdir -p /data /app/build \
	&& chown app /data /app/build
WORKDIR /app
COPY --from=build /out/vid2canvas /app/vid2canvas

# config.json is optional: mount one at /app/config.json for the stream URLs.
ENV DATA_PATH=/data \
	APP_PORT=8081 \
	BUILD_DIR=/app/build
USER app
EXPOSE 8081
VOLUME ["/data"]
ENTRYPOINT ["/app/vid2canvas"]
