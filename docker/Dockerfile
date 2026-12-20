# Container images for Aurora Media Server (target "aurora") and Aurora Requests (target
# "requests"). The release workflow builds the Linux programs into dist/ first, so the images
# only add what the programs need around them.
#
#   docker build -f docker/Dockerfile --target aurora -t aurora .
FROM debian:bookworm-slim AS base
RUN apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates tzdata \
 && rm -rf /var/lib/apt/lists/*
# AURORA_DOCKER: updates come as a new image, and a restart is done by exiting (the container's
# restart policy starts it again).
ENV AURORA_DOCKER=1
VOLUME /data
LABEL org.opencontainers.image.source="https://github.com/johnny4091-allstar/Aurora-Media-server"

FROM base AS aurora
ARG TARGETARCH
# ffmpeg converts what a browser or TV cannot play; the VA-API drivers let Intel and AMD
# graphics cards do that work when /dev/dri is passed to the container.
RUN apt-get update \
 && extra="" \
 && if [ "$TARGETARCH" = amd64 ]; then extra="intel-media-va-driver mesa-va-drivers"; fi \
 && apt-get install -y --no-install-recommends ffmpeg $extra \
 && rm -rf /var/lib/apt/lists/*
COPY dist/aurora-linux-${TARGETARCH} /usr/local/bin/aurora
LABEL org.opencontainers.image.title="Aurora Media Server" \
      org.opencontainers.image.description="Your own streaming service for movies, shows, music and live TV."
EXPOSE 2026 2027 1900/udp
ENTRYPOINT ["/usr/local/bin/aurora", "-data", "/data"]

FROM base AS requests
ARG TARGETARCH
COPY dist/aurora-requests-linux-${TARGETARCH} /usr/local/bin/aurora-requests
LABEL org.opencontainers.image.title="Aurora Requests" \
      org.opencontainers.image.description="Lets the people who use your Aurora find and request movies and series."
EXPOSE 2028
ENTRYPOINT ["/usr/local/bin/aurora-requests", "-data", "/data"]
