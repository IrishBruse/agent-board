set shell := ["bash", "-cu"]

default:
    @just --list

# Copy docs/cli.md into the agent-board embed tree.
sync-cli-doc:
    cp docs/cli.md cmd/agent-board/referencedoc/cli.md

# Start the MyGo development app with live reload.
dev:
    ./bin/agent-board-dev

# List board items.
list:
    ./bin/agent-board list

# Move a board item. Example: just move SCRUM-8 "In Review"
move key status:
    ./bin/agent-board move {{key}} "{{status}}"

# Print agent guide from the agent-board CLI.
board-skills:
    ./bin/agent-board skills get core

# Exercise CLI forwarding and board updates against a running dev app.
check:
    ./bin/agent-board list
    ./bin/agent-board move SCRUM-8 "In Review"
    ./bin/agent-board list