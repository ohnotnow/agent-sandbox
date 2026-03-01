FROM node:25-trixie

WORKDIR /workspace

ENV TERM=xterm-256color

RUN apt-get update && apt-get install -y bash ca-certificates curl git golang-go && \
    mkdir -p /home/dev && \
    rm -rf /var/lib/apt/lists/*
