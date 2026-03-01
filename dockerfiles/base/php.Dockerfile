FROM node:25-trixie

WORKDIR /workspace

ENV TERM=xterm-256color

RUN apt-get update && apt-get install -y bash ca-certificates curl git tmux vim && \
    curl -fsSL https://php.new/install/linux/8.4 -o php.new && bash php.new && \
    mkdir -p /home/dev && \
    rm -f php.new && \
    rm -rf /var/lib/apt/lists/*
