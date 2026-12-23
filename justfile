set shell := ["bash", "-cu"]

default:
    @just --list

# Install agent-board to GOBIN or GOPATH/bin from this checkout.
install:
    go install ./cmd/agent-board

# Open the Agent Board desktop window (no subcommands).
run:
    go run ./cmd/agent-board

# Print the local checkout path of github.com/egoist/mygo (for reading MyGo docs).
mygo-module-dir:
    go list -m -json github.com/egoist/mygo | python3 -c "import json,sys; print(json.load(sys.stdin)['Dir'])"

# Static checks and tests (used by CONTRIBUTING and MyGo maintenance skills).
vet:
    go tool mygo vet .

test:
    CGO_ENABLED=0 go test ./...

migrate-ui:
    go tool mygo migrate-ui .

migrate-ui-write:
    go tool mygo migrate-ui -write .

# Production binary for screenshot capture (see scripts/update_screenshots.py).
build-screenshot OUT="/tmp/agent-board-screenshots":
    go build -tags e2e -o {{OUT}} ./cmd/agent-board

# Copy docs/cli.md into the agent-board embed tree.
sync-cli-doc:
    cp docs/cli.md cmd/agent-board/referencedoc/cli.md

# Copy MyGo skills into .agents/skills and refresh embedded agent-board reference.
sync-skills:
    bash scripts/sync-skills.sh

# Start the MyGo development app with live reload.
dev:
    go tool mygo dev

# List board items.
list:
    go run ./cmd/agent-board list

# Move a board item. Example: just move SCRUM-8 "In Review"
move key status:
    go run ./cmd/agent-board move {{key}} "{{status}}"

# Print agent guide from the agent-board CLI.
board-skills:
    go run ./cmd/agent-board skills get core

# Refresh README screenshots (display, agent-browser on PATH).
update-screenshots:
    python3 scripts/update_screenshots.py

# Exercise CLI forwarding and board updates against a running dev app.
check:
    go run ./cmd/agent-board list
    go run ./cmd/agent-board move AGENT-3 "In Review"
    go run ./cmd/agent-board list