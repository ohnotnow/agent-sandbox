RUN curl -fsSL https://claude.ai/install.sh -o install.sh && \
    bash install.sh && \
    ln -sf /root/.local/bin/claude /usr/local/bin/claude && \
    rm -f install.sh
