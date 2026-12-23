# Build from the root folder of the repository: docker compose build
#
# Two variants:
#   full  with ESPHome, builds the firmware right in the web interface (large)
#   slim  just the web interface (around 10 MB)

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS build
WORKDIR /src
COPY webui/ ./
ARG TARGETOS TARGETARCH VERSION=1.0
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -mod=vendor -trimpath -ldflags "-s -w -X main.version=$VERSION" -o /brennerio .

FROM scratch AS slim
COPY --from=build /brennerio /brennerio
# For the heating oil price over https
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
EXPOSE 8080 8443
VOLUME /data
HEALTHCHECK --interval=30s --timeout=5s CMD ["/brennerio", "-healthy"]
ENTRYPOINT ["/brennerio"]

FROM ghcr.io/esphome/esphome:2026.12.2 AS full
COPY --from=build /brennerio /brennerio
COPY components /app/firmware/components
COPY packages /app/firmware/packages
# The start script of the ESPHome image keeps compilers and libraries in /cache
ENV BRENNERIO_ESPHOME=/entrypoint.sh
EXPOSE 8080 8443
VOLUME ["/data", "/cache"]
WORKDIR /
HEALTHCHECK --interval=30s --timeout=5s CMD ["/brennerio", "-healthy"]
ENTRYPOINT ["/brennerio"]
CMD []
