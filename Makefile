# Makefile for go-cloud-backup-cli

# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
BINARY_NAME=go-backup
CMD_PATH=./cmd/go-cloud-backup-cli
INSTALL_PATH=/usr/local/bin

# Default target executed when you run "make"
all: build

# Build the binary for the current OS/architecture
build:
	@echo "Tidying dependencies..."
	@$(GOCMD) mod tidy
	@echo "Building $(BINARY_NAME)..."
	@$(GOBUILD) -o $(BINARY_NAME) $(CMD_PATH)
	@echo "$(BINARY_NAME) built successfully."

# Install the binary to the system
install: build
	@echo "Installing $(BINARY_NAME) to $(INSTALL_PATH)..."
	@sudo mv $(BINARY_NAME) $(INSTALL_PATH)/$(BINARY_NAME)
	@echo "$(BINARY_NAME) installed successfully."

# Uninstall the binary from the system
uninstall:
	@echo "Uninstalling $(BINARY_NAME) from $(INSTALL_PATH)..."
	@sudo rm -f $(INSTALL_PATH)/$(BINARY_NAME)
	@echo "$(BINARY_NAME) uninstalled successfully."

# Clean up the built binary
clean:
	@echo "Cleaning up..."
	@rm -f $(BINARY_NAME)

.PHONY: all build install uninstall clean
