#!/usr/bin/env bash
# Release script for E-2673's post-land item P9: tags go-cliutil v0.7.0 by
# dispatching the repo's Release workflow (release.yml) on main.
#
# E-2673 adds four methods to the cliutil.Writer interface, which breaks every
# other implementer, so the release bumps the minor version over v0.6.0. The
# script refuses to run unless v0.6.0 is still the latest remote tag, so it
# cannot tag v0.7.0 over a release made since.
#
# It runs gh with an emptied environment (only HOME, PATH, USER and TERM), so
# no GH_TOKEN or GITHUB_TOKEN overrides the credentials gh keeps in the macOS
# keychain.
set -euo pipefail

REPO="mikeschinkel/go-cliutil"
REF="main"
WORKFLOW="release.yml"
EXPECT_LATEST="v0.6.0"
VERSION="v0.7.0"

# shellcheck disable=SC2016 # the backticks are Markdown, not shell
DESCRIPTION='Adds `Quiet()`, `Verbosity()`, `WithQuiet(bool)` and `WithVerbosity(Verbosity)` to the `cliutil.Writer` interface, a breaking change for any other implementer of it (go-testutil v0.4.0'"'"'s `BufferedWriter` already has them). `WithQuiet` and `WithVerbosity` return a new Writer over the same streams and leave the original unchanged; `WriterLogger` gains both too, keeping its Logger. The Writers from `V2()` and `V3()` now carry the quiet setting, so `-q` silences `-v` output, and a `Loud()` Writer prints whatever its quiet setting. Verbosity 0 (`NoVerbosity`) is now a real level: `NewWriter`, `WithVerbosity` and `--verbosity 0` accept it, and at 0 `Printf` prints nothing while `Errorf` and `Loud()` still print.'

# clean_gh runs gh without the caller's environment.
clean_gh() {
	env -i HOME="$HOME" PATH="$PATH" USER="${USER:-}" TERM="${TERM:-dumb}" gh "$@"
}

# release.yml pastes the description into `echo "..."` in a run step, so the
# shell would treat a backtick as command substitution and drop the code
# spans. Escaping \ " ` and $ makes the shell print them literally.
shell_escape() {
	printf '%s' "$1" | sed 's/[\\"`$]/\\&/g'
}

latest=$(git ls-remote --tags --refs "https://github.com/${REPO}.git" 'v*' |
	sed 's|.*refs/tags/||' |
	grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' |
	sort -V | tail -n 1)
if [[ "$latest" != "$EXPECT_LATEST" ]]; then
	echo "Latest tag on ${REPO} is ${latest:-none}, not ${EXPECT_LATEST}; not releasing ${VERSION}." >&2
	exit 1
fi

echo "Latest tag: ${latest}"
echo "New tag:    ${VERSION}"
echo "Ref:        ${REF} @ $(git ls-remote "https://github.com/${REPO}.git" "refs/heads/${REF}" | cut -c1-7)"
echo
read -r -p "Dispatch ${WORKFLOW} for ${VERSION}? [y/N] " answer
if [[ "$answer" != [yY] ]]; then
	echo "Not dispatched."
	exit 0
fi

clean_gh workflow run "$WORKFLOW" \
	--repo "$REPO" \
	--ref "$REF" \
	-f version="$VERSION" \
	-f description="$(shell_escape "$DESCRIPTION")"

# gh workflow run does not print the run it started, so wait for it to appear.
sleep 5
run_id=$(clean_gh run list --repo "$REPO" --workflow "$WORKFLOW" \
	--event workflow_dispatch --limit 1 --json databaseId --jq '.[0].databaseId')
clean_gh run watch "$run_id" --repo "$REPO" --exit-status

git ls-remote --tags "https://github.com/${REPO}.git" "$VERSION"
