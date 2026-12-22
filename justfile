set shell := ["bash", "-cu"]

default:
    @just --list

# Copy docs/cli.md into the board embed tree.
sync-cli-doc:
    cp docs/cli.md cmd/board/referencedoc/cli.md

# Start the MyGo development app with live reload.
dev:
    go tool mygo dev

# List board items.
list:
    go run ./cmd/board list

# Move a board item. Example: just move SCRUM-8 "In Review"
move key status:
    go run ./cmd/board move {{key}} "{{status}}"

# Print agent guide from the board CLI.
board-skills:
    go run ./cmd/board skills get core

# Exercise CLI forwarding and board updates against a running dev app.
check:
    go run ./cmd/board list
    go run ./cmd/board move SCRUM-8 "In Review"
    go run ./cmd/board list
