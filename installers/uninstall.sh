#!/usr/bin/env bash
# Removes the A-SDD packages that install.sh wrote and, when asked, the asdd binary.
#
# asdd uninstall reads the manifest of each installation, removes only the files it wrote and
# restores the ones it replaced. Projects keep their .sdd directory: governance, decisions,
# specifications and evidence belong to the project, not to the plugin.
set -Eeuo pipefail

readonly HARNESS_TARGETS=(antigravity claude-code codex copilot cursor grok-build opencode openclaw zeroclaw)

BIN_DIRECTORY="${HOME}/.local/bin"
INSTALL_DIRECTORY="${HOME}"
REMOVE_BINARY="false"
DRY_RUN="false"
ASSUME_YES="false"
SELECTED_TARGETS=()

usage() {
  cat <<'TEXT'
Usage: uninstall.sh [options]

  --harness NAME     remove only this harness package, repeatable; default: every harness
  --dir DIR          directory the packages were installed into (default the home directory)
  --bin-dir DIR      directory that holds the asdd binary (default ~/.local/bin)
  --remove-binary    also remove the asdd binary
  --dry-run          show what would be removed and remove nothing
  --yes              do not ask before removing
  --help             show this text
TEXT
}

fail() {
  printf 'uninstall.sh: %s\n' "$1" >&2
  exit "${2:-1}"
}

say() {
  printf '%s\n' "$1"
}

require_value() {
  [[ $# -ge 2 && -n "$2" && "$2" != --* ]] || fail "$1 needs a value" 64
}

option_harness() { SELECTED_TARGETS+=("$1"); }
option_dir() { INSTALL_DIRECTORY="$1"; }
option_bin_dir() { BIN_DIRECTORY="$1"; }

parse_arguments() {
  local handler
  while [[ $# -gt 0 ]]; do
    [[ "$1" == "--help" ]] && { usage; exit 0; }
    [[ "$1" == "--remove-binary" ]] && { REMOVE_BINARY="true"; shift; continue; }
    [[ "$1" == "--dry-run" ]] && { DRY_RUN="true"; shift; continue; }
    [[ "$1" == "--yes" ]] && { ASSUME_YES="true"; shift; continue; }
    handler="option_$(printf '%s' "${1#--}" | tr '-' '_')"
    [[ "$1" == --* ]] && declare -F "${handler}" >/dev/null || fail "unknown option $1; see --help" 64
    require_value "$@"
    "${handler}" "$2"
    shift 2
  done
}

check_arguments() {
  [[ -d "${INSTALL_DIRECTORY}" ]] || fail "the directory ${INSTALL_DIRECTORY} does not exist" 66
  [[ -x "${BIN_DIRECTORY}/asdd" ]] || fail "asdd is not in ${BIN_DIRECTORY}; pass --bin-dir" 66
}

confirm() {
  [[ "${ASSUME_YES}" == "true" ]] && return 0
  [[ -t 0 ]] || fail "confirmation needed; run in a terminal or pass --yes" 77
  local answer
  read -r -p "$1 [y/N] " answer
  [[ "${answer}" == "y" || "${answer}" == "Y" ]]
}

# Without --harness, only the harnesses whose installation manifest is in the directory.
chosen_targets() {
  [[ ${#SELECTED_TARGETS[@]} -gt 0 ]] && { printf '%s\n' "${SELECTED_TARGETS[@]}"; return 0; }
  local target
  for target in "${HARNESS_TARGETS[@]}"; do
    [[ -f "${INSTALL_DIRECTORY}/.asdd-install/${target}/manifest.json" ]] && printf '%s\n' "${target}"
  done
  return 0
}

remove_packages() {
  local target line
  local targets=()
  while IFS= read -r line; do targets+=("${line}"); done < <(chosen_targets)
  [[ ${#targets[@]} -gt 0 ]] || { say "no A-SDD package is installed in ${INSTALL_DIRECTORY}"; return 0; }
  for target in "${targets[@]}"; do
    say "== ${target}"
    [[ "${DRY_RUN}" == "true" ]] && { say "would run asdd uninstall --target ${target} --dir ${INSTALL_DIRECTORY}"; continue; }
    confirm "Remove the ${target} package from ${INSTALL_DIRECTORY}?" || { say "kept ${target}"; continue; }
    "${BIN_DIRECTORY}/asdd" uninstall --target "${target}" --dir "${INSTALL_DIRECTORY}" || say "nothing of ${target} to remove"
  done
}

remove_binary() {
  [[ "${REMOVE_BINARY}" == "true" ]] || return 0
  [[ "${DRY_RUN}" == "true" ]] && { say "would remove ${BIN_DIRECTORY}/asdd"; return 0; }
  confirm "Remove ${BIN_DIRECTORY}/asdd?" || { say "kept the binary"; return 0; }
  rm -f -- "${BIN_DIRECTORY}/asdd"
  say "removed ${BIN_DIRECTORY}/asdd; backups of earlier binaries, if any, stay as ${BIN_DIRECTORY}/asdd.backup-*"
}

main() {
  parse_arguments "$@"
  check_arguments
  remove_packages
  remove_binary
  say "done; the .sdd directory of each project was left as it was"
}

main "$@"
