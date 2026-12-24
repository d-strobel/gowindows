FROM mcr.microsoft.com/devcontainers/base:trixie

RUN apt-get update && apt-get install -y \
    fish \
    && rm -rf /var/lib/apt/lists/*

# Switch to user
USER vscode

# Install mise, the tools are defined in mise.toml
RUN curl -fsSL https://mise.run | sh

# Shims make the tools available to non-interactive processes like the IDE
ENV PATH="/home/vscode/.local/share/mise/shims:/home/vscode/.local/bin:${PATH}"
