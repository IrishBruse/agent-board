set shell := ["bash", "-cu"]

default:
    @just --list

# Start the MyGo development app with live reload.
dev:
    go tool mygo dev

# List board items through the same executable used by the desktop app.
list:
    go run ./cmd/localboard list

# Move a board item. Example: just move SCRUM-8 "In Review"
move key status:
    go run ./cmd/localboard move {{key}} "{{status}}"

# Exercise CLI forwarding and board updates against a running dev app.
check:
    go run ./cmd/localboard list
    go run ./cmd/localboard move SCRUM-8 "In Review"
    go run ./cmd/localboard list
