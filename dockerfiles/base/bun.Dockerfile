FROM node:25-trixie

WORKDIR /workspace

ENV TERM=xterm-256color

RUN apt-get update && apt-get install -y bash ca-certificates curl git unzip && \
    curl -fsSL https://bun.sh/install | bash && \
    ln -sf /root/.bun/bin/bun /usr/local/bin/bun && \
    ln -sf /root/.bun/bin/bunx /usr/local/bin/bunx && \
    mkdir -p /home/dev && \
    rm -rf /var/lib/apt/lists/*
