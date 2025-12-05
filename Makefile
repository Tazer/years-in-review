.PHONY: all build frontend backend sync server dev clean

# Default org - override with: make sync ORG=your-org-name
ORG ?=

all: build

# Install all dependencies
deps:
	cd web && npm install
	go mod download

# Build everything
build: frontend backend

# Build frontend
frontend:
	cd web && npm run build

# Build backend binaries
backend:
	go build -o bin/server ./cmd/server
	go build -o bin/sync ./cmd/sync

# Sync GitHub data (requires GITHUB_TOKEN env var)
sync:
ifndef ORG
	@echo "Usage: make sync ORG=your-org-name"
	@echo "       Or set GITHUB_ORG environment variable"
	@exit 1
endif
	GITHUB_ORG=$(ORG) ./bin/sync -org $(ORG)

# Run the server
server:
	./bin/server

# Development mode - run frontend dev server with hot reload
dev:
	cd web && npm run dev

# Clean build artifacts
clean:
	rm -rf bin/
	rm -rf cmd/server/dist/
	rm -rf data/
	rm -rf web/node_modules/

# Full rebuild
rebuild: clean deps build
