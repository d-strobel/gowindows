# Terminal colors
NO_COLOR=\033[0m
OK_COLOR=\033[32;01m
ERROR_COLOR=\033[31;01m
WARN_COLOR=\033[33;01m

# Source .env file if available
ifneq ("$(wildcard .env)","")
	include .env
else
	include ./docker/test.env
endif

# Format code
.PHONY: format
format:
	@printf "$(OK_COLOR)==> Format code$(NO_COLOR)\n"
	@go fmt ./...

# Download dependencies
.PHONY: dependencies
dependencies:
	@printf "$(OK_COLOR)==> Install dependencies$(NO_COLOR)\n"
	@go mod tidy

.PHONY: generate
generate: dependencies
	@printf "$(OK_COLOR)==> Go generate$(NO_COLOR)\n"
	@go generate

# Compose command, e.g. "make docker-up COMPOSE='podman compose'"
COMPOSE ?= docker compose

# Start the Windows test machines with dockur/windows (requires KVM)
.PHONY: docker-up
docker-up:
	@printf "$(OK_COLOR)==> Start Windows test machines (progress: http://127.0.0.1:8006 and :8007)$(NO_COLOR)\n"
	@$(COMPOSE) -f docker/compose.yml up -d

# Remove the Windows test machines including their disks
.PHONY: docker-down
docker-down:
	@printf "$(OK_COLOR)==> Remove Windows test machines$(NO_COLOR)\n"
	@$(COMPOSE) -f docker/compose.yml down --volumes

# Unit tests
.PHONY: test
test: dependencies
	@printf "$(OK_COLOR)==> Run unit tests$(NO_COLOR)\n"
	@go test -short ./...

# Acceptance tests
.PHONY: testacc
testacc: dependencies
	@printf "$(OK_COLOR)==> Run acceptance tests$(NO_COLOR)\n"
	@go test ./...

.PHONY: check-env
check-env:
	@printf "$(OK_COLOR)==> Environment variables for default Windows test machine$(NO_COLOR)\n"
	@echo "Host: $(GOWINDOWS_TEST_HOST)"
	@echo "Username: $(GOWINDOWS_TEST_USERNAME)"
	@echo "Password: $(if $(GOWINDOWS_TEST_PASSWORD),(set),(not set))"
	@echo "SSH Port: $(GOWINDOWS_TEST_SSH_PORT)"
	@echo "SSH private key path to ed25519: $(GOWINDOWS_TEST_SSH_PRIVATE_KEY_ED25519_PATH)"
	@echo "SSH private key path to rsa: $(GOWINDOWS_TEST_SSH_PRIVATE_KEY_RSA_PATH)"
	@echo "WinRM http port: $(GOWINDOWS_TEST_WINRM_HTTP_PORT)"
	@echo "WinRM https port: $(GOWINDOWS_TEST_WINRM_HTTPS_PORT)"
	@echo "WinRM client certificate path: $(GOWINDOWS_TEST_WINRM_CLIENT_CERT_PATH)"
	@echo "WinRM client key path: $(GOWINDOWS_TEST_WINRM_CLIENT_KEY_PATH)"
	@printf "\n$(OK_COLOR)==> Environment variables for Active-Directory Windows test machine$(NO_COLOR)\n"
	@echo "Host: $(GOWINDOWS_TEST_AD_HOST)"
	@echo "Username: $(GOWINDOWS_TEST_AD_USERNAME)"
	@echo "Password: $(if $(GOWINDOWS_TEST_AD_PASSWORD),(set),(not set))"
	@echo "SSH Port: $(GOWINDOWS_TEST_AD_SSH_PORT)"
	@echo "WinRM http port: $(GOWINDOWS_TEST_AD_WINRM_HTTP_PORT)"
	@echo "WinRM https port: $(GOWINDOWS_TEST_AD_WINRM_HTTPS_PORT)"
