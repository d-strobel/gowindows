FROM mcr.microsoft.com/devcontainers/base:trixie

ARG GO_VERSION
ARG GO_ARCH

RUN apt-get update && apt-get install -y \
    fish \
    && rm -rf /var/lib/apt/lists/*

# Install Go
RUN wget --quiet https://go.dev/dl/go${GO_VERSION}.${GO_ARCH}.tar.gz \
    && tar -C /usr/local/ -xzf go${GO_VERSION}.${GO_ARCH}.tar.gz

# Switch to user
USER vscode

# Add go to PATH
ENV PATH="/usr/local/go/bin:/home/vscode/go/bin:${PATH}"

# Install go tooling
RUN go install golang.org/x/tools/gopls@latest
