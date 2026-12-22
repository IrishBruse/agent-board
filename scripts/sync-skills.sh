#!/usr/bin/env bash
# Copy upstream MyGo agent skills into .agents/skills and refresh embedded
# agent-board skill reference (docs/cli.md).
set -euo pipefail
root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

mygo_src="$(go list -m -f '{{.Dir}}' github.com/egoist/mygo)/cmd/mygo/skills"
agents="$root/.agents/skills"

mkdir -p "$agents/mygo-maintenance" "$agents/mygo-native-modules"
cp "$mygo_src/maintenance/SKILL.md" "$agents/mygo-maintenance/SKILL.md"
cp "$mygo_src/native-modules/SKILL.md" "$agents/mygo-native-modules/SKILL.md"

# Repoint upstream MyGo skills at this repo's just recipes and agent-browser UI docs.
python3 - "$agents" <<'PY'
import pathlib
import sys

agents = pathlib.Path(sys.argv[1])
replacements = [
    (
        "go list -m -f '{{.Dir}}' github.com/egoist/mygo",
        "the path from `just mygo-module-dir`",
    ),
    (
        "`go list -m -f\n'{{.Dir}}' github.com/egoist/mygo`",
        "`just mygo-module-dir`",
    ),
    ("CGO_ENABLED=0 go test ./...", "just test"),
    ("`go tool mygo vet .`", "`just vet`"),
    ("go tool mygo vet .", "just vet"),
    ("preview with `go tool mygo migrate-ui .`, apply with `-write`", "preview with `just migrate-ui`, apply with `just migrate-ui-write`"),
    ("`go test`", "`just test`"),
    ("go test", "just test"),
]
for name in ("mygo-maintenance", "mygo-native-modules"):
    path = agents / name / "SKILL.md"
    text = path.read_text()
    for old, new in replacements:
        text = text.replace(old, new)
    if name == "mygo-maintenance":
        text = text.replace(
            "inspect rendered output or the native app when changing layout/platform behavior",
            "inspect rendered output or the native app with **agent-browser** "
            "(`agent-browser skills get electron`, plus "
            "`.agents/skills/agent-board/references/desktop-ui.md` for Agent Board) "
            "when changing layout/platform behavior",
        )
    path.write_text(text)
PY

cp "$root/docs/cli.md" "$root/cmd/agent-board/referencedoc/cli.md"

(cd "$root" && go run ./cmd/agent-board skills install) >&2

echo "Synced MyGo skills from $mygo_src"
echo "Synced agent-board skills reference (docs/cli.md -> cmd/agent-board/referencedoc/cli.md)"
echo "Linked .agents/skills/agent-board -> cmd/agent-board/skills/core"