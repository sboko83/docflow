#!/bin/bash
# Compare CLI calls in fresh fixtures at the same absolute path.
set -euo pipefail

if [ "$#" -lt 1 ] || [ "$#" -gt 2 ]; then
    echo "usage: $0 <reference> [candidate]" >&2
    exit 2
fi

source_root="$(cd "$(dirname "$0")/../.." && pwd -P)"
# Keep the Go caches outside the disposable sandbox, as test-install.sh does:
# a fresh HOME would download the modules again and the concurrent "go:
# downloading" lines are not ordered, so two identical runs would differ.
go_cache=$(go env GOCACHE)
go_mod_cache=$(go env GOMODCACHE)

binary_path() {
    if [ ! -f "$1" ] || [ ! -x "$1" ]; then
        echo "parity: not an executable file: $1" >&2
        return 2
    fi
    # Keep symlinks: the CLI itself resolves its executable for --version.
    printf '%s/%s\n' "$(cd "$(dirname "$1")" && pwd -P)" "$(basename "$1")"
}

reference="$(binary_path "$1")"
if [ "$#" -eq 2 ]; then
    candidate="$(binary_path "$2")"
else
    (cd "$source_root" && go build -o bin/docflow-go ./cmd/docflow)
    candidate="$source_root/bin/docflow-go"
fi

work="$(mktemp -d "${TMPDIR:-/tmp}/docflow-parity.XXXXXX")"
work="$(cd "$work" && pwd -P)"
cleanup() { rm -rf "$work"; }
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

# Windows programs need these to find the system, a temp directory and the
# user profile; env -i drops them. USERPROFILE and TMP follow the sandbox.
win_env=()
case "$(uname -s)" in
    MINGW*|MSYS*|CYGWIN*)
        win_env=("SYSTEMROOT=${SYSTEMROOT:-}" "COMSPEC=${COMSPEC:-}"
            "PATHEXT=${PATHEXT:-}" "WINDIR=${WINDIR:-}" "MSYS=winsymlinks:nativestrict")
        ;;
esac

run_scenario() {
    local binary="$1" scenario="$2" output="$3" baseline="$4" peer="$5"
    local code=0 win_sandbox=()
    if [ "${#win_env[@]}" -gt 0 ]; then
        win_sandbox=("USERPROFILE=$work/sandbox/home" "TMP=$work/sandbox/tmp" "TEMP=$work/sandbox/tmp")
    fi
    # Recreate HOME, CODEX_HOME and the fixture at identical paths, including
    # between scenarios. Logs live outside the disposable sandbox.
    rm -rf "$work/sandbox"
    mkdir -p "$work/sandbox/home" "$work/sandbox/codex" \
        "$work/sandbox/tmp" "$work/sandbox/repo" "$output"
    (
        cd "$work/sandbox/repo"
        env -i PATH="$PATH" HOME="$work/sandbox/home" \
            CODEX_HOME="$work/sandbox/codex" TMPDIR="$work/sandbox/tmp" \
            ${win_env[@]+"${win_env[@]}"} ${win_sandbox[@]+"${win_sandbox[@]}"} \
            XDG_CONFIG_HOME="$work/sandbox/home/.config" \
            GOCACHE="$go_cache" GOMODCACHE="$go_mod_cache" \
            LC_ALL=C TZ=UTC TERM=dumb DOCFLOW_NOTIFY=0 DOCFLOW_SKILLS_CHECK=0 \
            GIT_CONFIG_NOSYSTEM=1 GIT_CONFIG_GLOBAL=/dev/null \
            GIT_AUTHOR_NAME='docflow parity' GIT_AUTHOR_EMAIL=parity@example.invalid \
            GIT_COMMITTER_NAME='docflow parity' GIT_COMMITTER_EMAIL=parity@example.invalid \
            GIT_AUTHOR_DATE=2000-01-01T00:00:00+0000 \
            GIT_COMMITTER_DATE=2000-01-01T00:00:00+0000 \
            /bin/bash "$source_root/tools/parity/driver.sh" \
            "$binary" "$scenario" "$output" "$baseline" "$peer" </dev/null
    ) >"$output/scenario.stdout" 2>"$output/scenario.stderr" || code=$?
    if [ "$code" -ne 0 ]; then
        cat "$output/scenario.stdout"
        cat "$output/scenario.stderr" >&2
        local status
        status=$(ls "$output"/[0-9][0-9][0-9][0-9].status 2>/dev/null | tail -n 1) || true
        if [ -n "$status" ]; then
            local stem=${status%.status}
            printf 'parity: last call %s (exit %s):\n' "$(basename "$stem")" \
                "$(cat "$status")" >&2
            cat "$stem.stdout" >&2
            cat "$stem.stderr" >&2
        fi
        local iso="$work/sandbox/home/home with spaces/isolated path"
        if [ -d "$iso" ]; then
            printf 'parity: isolated path probe:\n' >&2
            env -i PATH="$iso" ${win_env[@]+"${win_env[@]}"} \
                USERPROFILE="$work/sandbox/home/home with spaces" \
                TMP="$work/sandbox/tmp" TEMP="$work/sandbox/tmp" \
                MSYS=winsymlinks:nativestrict \
                /bin/bash -c '
                    echo "PATHEXT=$PATHEXT"
                    command -v dirname
                    d=$(command -v dirname)
                    dirname /c/foo/bar; echo "name exit $?"
                    "$d" /c/foo/bar; echo "path exit $?"
                    "$d.exe" /c/foo/bar; echo "exe exit $?"
                    /usr/bin/dirname /c/foo/bar; echo "usrbin exit $?"
                ' >&2 || true
        fi
    fi
    return "$code"
}

passed=0
failed=0
skipped=0
for scenario in "$source_root"/tools/parity/scenarios/*.sh; do
    [ -f "$scenario" ] || continue
    name="$(basename "$scenario" .sh)"
    skip=0
    # Split only on whitespace; do not expand wildcard characters in names.
    set -f
    for excluded in ${PARITY_SKIP:-}; do
        if [ "$excluded" = "$name" ]; then skip=1; fi
    done
    set +f
    if [ "$skip" -eq 1 ]; then
        echo "parity: SKIP $name"
        skipped=$((skipped + 1))
        continue
    fi
    baseline="$work/reference/$name"
    actual="$work/candidate/$name"
    # A failed scenario does not stop the run: report it and go on.
    if ! run_scenario "$reference" "$scenario" "$baseline" '' "$candidate"; then
        echo "parity: FAIL $name (reference scenario)" >&2
        failed=$((failed + 1))
        continue
    fi
    if ! run_scenario "$candidate" "$scenario" "$actual" "$baseline" "$reference"; then
        echo "parity: FAIL $name (candidate scenario)" >&2
        failed=$((failed + 1))
        continue
    fi
    echo "parity: OK $name ($(cat "$baseline/count") calls)"
    passed=$((passed + 1))
done

total=$((passed + failed))
if [ "$total" -eq 0 ]; then
    echo "parity: no scenarios ran ($skipped skipped)" >&2
    exit 2
fi
if [ "$failed" -gt 0 ]; then
    echo "parity: $failed of $total failed" >&2
    exit 1
fi
echo "parity: $passed scenarios passed, $skipped skipped"
