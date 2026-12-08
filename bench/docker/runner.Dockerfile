# The load generator: oha, and measure.py to read the server's CPU and memory from /proc.
FROM python:3-slim
ARG TARGETARCH
ADD --chmod=755 https://github.com/hatoo/oha/releases/download/v1.17.0/oha-linux-${TARGETARCH} /usr/local/bin/oha
COPY docker/measure.py /measure.py
