#!/usr/bin/env bash
# A-SDD hook entry for bash.
#
# It finds the asdd binary and forwards the hook call of a harness to it: the arguments
# as they came and the payload on the standard input. It decides nothing. The runtime
# (asdd hook dispatch) reads the payload and answers in the protocol of the harness.
#
# The binary is looked up in this order: the ASDD_BIN variable, the bin directory of the
# plugin, the PATH. When it is missing, the script prints a message for the harness on the
# standard error and ends with exit code 1. No harness reads 1 as "allow": Claude Code,
# Cursor and Grok Build show it as a hook error that does not block, Copilot denies a
# preToolUse call whose hook failed, and for Codex the meaning is not documented.
set -Eeuo pipefail

readonly BINARY_NAME="asdd"
readonly MISSING_BINARY_EXIT_CODE=1

plugin_bin_directory() {
  local script_directory
  script_directory="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
  printf '%s\n' "${script_directory}/../../bin"
}

find_binary() {
  if [[ -n "${ASDD_BIN:-}" && -x "${ASDD_BIN}" ]]; then
    printf '%s\n' "${ASDD_BIN}"
    return 0
  fi
  local candidate
  for candidate in "$(plugin_bin_directory)/${BINARY_NAME}" "$(plugin_bin_directory)/${BINARY_NAME}.exe"; do
    if [[ -x "${candidate}" ]]; then
      printf '%s\n' "${candidate}"
      return 0
    fi
  done
  if command -v "${BINARY_NAME}" >/dev/null 2>&1; then
    command -v "${BINARY_NAME}"
    return 0
  fi
  return 1
}

report_missing_binary() {
  printf '%s\n' "A-SDD: the ${BINARY_NAME} binary was not found, so this hook did not run and nothing was judged." >&2
  printf '%s\n' "A-SDD: set ASDD_BIN, place the binary in $(plugin_bin_directory), or put ${BINARY_NAME} on the PATH." >&2
}

main() {
  local binary
  if ! binary="$(find_binary)"; then
    report_missing_binary
    exit "${MISSING_BINARY_EXIT_CODE}"
  fi
  exec "${binary}" hook dispatch "$@"
}

main "$@"
