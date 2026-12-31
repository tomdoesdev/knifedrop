#!/bin/sh
# Runs when Claude is about to stop. If the code has changed since it last passed,
# it's checked again, and Claude has to deal with anything that fails.
PATH="$PATH:/opt/homebrew/bin:$HOME/.local/bin"
input=$(cat)
cd "${CLAUDE_PROJECT_DIR:-.}" || exit 0

# Everything the checks depend on, including files that aren't in Git yet.
passed="$(git rev-parse --git-dir)/checks-passed"
now=$(git ls-files -z --cached --others --exclude-standard -- '*.go' '*.md' '*.mdc' .cursorrules go.mod go.sum .golangci.yml mise.toml assets cmd/studio '*testdata/*' |
	xargs -0 shasum 2>/dev/null | shasum)
[ "$now" = "$(cat "$passed" 2>/dev/null)" ] && exit 0

if output=$(mise run check 2>&1); then
	echo "$now" >"$passed"
	exit 0
fi

# Only send Claude back once, so a problem it can't fix doesn't go round forever.
if echo "$input" | grep -q '"stop_hook_active": *true'; then
	echo '{"systemMessage": "mise run check still fails. Run it to see why."}'
	exit 0
fi
{
	echo "mise run check fails. Fix lint warnings in code, including pre-existing ones. Report any remaining failures."
	echo "$output" | tail -60
} >&2
exit 2
