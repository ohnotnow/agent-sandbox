RUN curl -fsSL https://claude.ai/install.sh -o install.sh && \
    bash install.sh && \
    cp "$(readlink -f /root/.local/bin/claude)" /usr/local/bin/claude && \
    rm -f install.sh
