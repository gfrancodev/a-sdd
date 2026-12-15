#!/usr/bin/env bash
# Installs the asdd runtime and the A-SDD package of the harnesses found on this machine.
#
# The binary comes from a release, checked against its SHA256SUMS, or is built from a source
# directory with Go. Each harness package is first shown with a dry run and written only after
# the person confirms, through asdd install, which keeps a backup of every file it replaces and a
# manifest that uninstall.sh reads. Nothing downloaded is ever executed before its checksum passes.
set -Eeuo pipefail

# Each harness and the executable that tells it is installed, in the same order. Plain arrays,
# because macOS still ships bash 3.2.
readonly HARNESS_TARGETS=(antigravity claude-code codex copilot cursor grok-build opencode openclaw zeroclaw)
readonly HARNESS_EXECUTABLES=(agy claude codex copilot cursor-agent grok opencode openclaw zeroclaw)

REPOSITORY="gfrancodev/a-sdd"
VERSION=""
BIN_DIRECTORY="${HOME}/.local/bin"
SOURCE_DIRECTORY=""
SCOPE="user"
INSTALL_DIRECTORY="${HOME}"
DRY_RUN="false"
ASSUME_YES="false"
SELECTED_TARGETS=()
WORK_DIRECTORY=""

usage() {
  cat <<'TEXT'
Usage: install.sh [options]

  --version VERSION     release to install, such as 0.1.0; defaults to the latest release
  --repository OWNER/NAME
                        GitHub repository of the releases (default gfrancodev/a-sdd)
  --from-source DIR     build the binary from this source directory with Go instead of downloading
  --bin-dir DIR         directory that receives the asdd binary (default ~/.local/bin)
  --harness NAME        install only this harness package, repeatable; default: every harness found
  --scope user|project  install for the user or for one project (default user)
  --project DIR         project directory, with --scope project
  --dry-run             show what would change and write nothing
  --yes                 do not ask before writing
  --help                show this text
TEXT
}

fail() {
  printf 'install.sh: %s\n' "$1" >&2
  exit "${2:-1}"
}

say() {
  printf '%s\n' "$1"
}

cleanup() {
  [[ -n "${WORK_DIRECTORY}" && -d "${WORK_DIRECTORY}" ]] && rm -rf -- "${WORK_DIRECTORY}"
  return 0
}

require_value() {
  [[ $# -ge 2 && -n "$2" && "$2" != --* ]] || fail "$1 needs a value" 64
}

# One function for each option that takes a value, named after the option.
option_version() { VERSION="${1#v}"; }
option_repository() { [[ "$1" =~ ^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$ ]] || fail "invalid repository $1" 64; REPOSITORY="$1"; }
option_from_source() { SOURCE_DIRECTORY="$1"; }
option_bin_dir() { BIN_DIRECTORY="$1"; }
option_harness() { SELECTED_TARGETS+=("$1"); }
option_scope() { [[ "$1" == "user" || "$1" == "project" ]] || fail "--scope is user or project" 64; SCOPE="$1"; }
option_project() { INSTALL_DIRECTORY="$1"; }

parse_arguments() {
  local handler
  while [[ $# -gt 0 ]]; do
    [[ "$1" == "--help" ]] && { usage; exit 0; }
    [[ "$1" == "--dry-run" ]] && { DRY_RUN="true"; shift; continue; }
    [[ "$1" == "--yes" ]] && { ASSUME_YES="true"; shift; continue; }
    handler="option_$(printf '%s' "${1#--}" | tr '-' '_')"
    [[ "$1" == --* ]] && declare -F "${handler}" >/dev/null || fail "unknown option $1; see --help" 64
    require_value "$@"
    "${handler}" "$2"
    shift 2
  done
}

harness_executable() {
  local index
  for index in "${!HARNESS_TARGETS[@]}"; do
    [[ "${HARNESS_TARGETS[$index]}" == "$1" ]] && { printf '%s' "${HARNESS_EXECUTABLES[$index]}"; return 0; }
  done
  return 1
}

check_arguments() {
  [[ "${SCOPE}" == "project" && "${INSTALL_DIRECTORY}" == "${HOME}" ]] && fail "--scope project needs --project DIR" 64
  [[ -d "${INSTALL_DIRECTORY}" ]] || fail "the directory ${INSTALL_DIRECTORY} does not exist" 66
  [[ -z "${SOURCE_DIRECTORY}" || -f "${SOURCE_DIRECTORY}/go.mod" ]] || fail "${SOURCE_DIRECTORY} is not the A-SDD source directory" 66
  local target
  for target in ${SELECTED_TARGETS[@]+"${SELECTED_TARGETS[@]}"}; do
    harness_executable "${target}" >/dev/null || fail "unknown harness ${target}; known: ${HARNESS_TARGETS[*]}" 64
  done
}

require_tools() {
  local tool
  for tool in "$@"; do
    command -v "${tool}" >/dev/null 2>&1 || fail "${tool} is required and was not found on the search path" 69
  done
}

confirm() {
  [[ "${ASSUME_YES}" == "true" ]] && return 0
  [[ -t 0 ]] || fail "confirmation needed; run in a terminal or pass --yes" 77
  local answer
  read -r -p "$1 [y/N] " answer
  [[ "${answer}" == "y" || "${answer}" == "Y" ]]
}

platform() {
  local system machine
  system="$(uname -s | tr '[:upper:]' '[:lower:]')"
  machine="$(uname -m)"
  [[ "${machine}" == "x86_64" ]] && machine="amd64"
  [[ "${machine}" == "aarch64" ]] && machine="arm64"
  [[ "${system}" == "linux" || "${system}" == "darwin" ]] || fail "unsupported system ${system}; use install.ps1 on Windows" 69
  [[ "${machine}" == "amd64" || "${machine}" == "arm64" ]] || fail "unsupported processor ${machine}" 69
  printf '%s-%s' "${system}" "${machine}"
}

resolve_version() {
  [[ -n "${VERSION}" ]] && return 0
  local location
  location="$(curl --proto '=https' --tlsv1.2 -fsSLI -o /dev/null -w '%{url_effective}' "https://github.com/${REPOSITORY}/releases/latest")"
  VERSION="${location##*/v}"
  [[ "${VERSION}" =~ ^[0-9]+\.[0-9]+\.[0-9]+([.-][0-9A-Za-z.-]+)?$ ]] || fail "the latest release of ${REPOSITORY} could not be found" 69
}

download_binary() {
  require_tools curl
  resolve_version
  local asset base
  asset="asdd-${VERSION}-$(platform)"
  base="https://github.com/${REPOSITORY}/releases/download/v${VERSION}"
  say "downloading ${asset} from ${base}"
  curl --proto '=https' --tlsv1.2 -fsSL -o "${WORK_DIRECTORY}/${asset}" "${base}/${asset}"
  curl --proto '=https' --tlsv1.2 -fsSL -o "${WORK_DIRECTORY}/SHA256SUMS" "${base}/SHA256SUMS"
  verify_checksum "${asset}"
  mv -- "${WORK_DIRECTORY}/${asset}" "${WORK_DIRECTORY}/asdd"
}

verify_checksum() {
  local expected actual
  expected="$(awk -v name="$1" '$2 == name || $2 == "*"name { print $1 }' "${WORK_DIRECTORY}/SHA256SUMS")"
  [[ -n "${expected}" ]] || fail "SHA256SUMS has no entry for $1" 65
  actual="$(checksum "${WORK_DIRECTORY}/$1")"
  [[ "${expected}" == "${actual}" ]] || fail "checksum mismatch for $1: expected ${expected}, got ${actual}" 65
  say "checksum verified: ${actual}"
}

checksum() {
  command -v sha256sum >/dev/null 2>&1 && { sha256sum -- "$1" | awk '{ print $1 }'; return 0; }
  require_tools shasum
  shasum -a 256 -- "$1" | awk '{ print $1 }'
}

build_binary() {
  require_tools go
  say "building asdd from ${SOURCE_DIRECTORY}"
  (cd -- "${SOURCE_DIRECTORY}" && CGO_ENABLED=0 go build -trimpath -o "${WORK_DIRECTORY}/asdd" ./runtime/cmd/asdd)
}

obtain_binary() {
  [[ -n "${SOURCE_DIRECTORY}" ]] && { build_binary; return 0; }
  download_binary
}

install_binary() {
  local destination="${BIN_DIRECTORY}/asdd"
  "${WORK_DIRECTORY}/asdd" --version >/dev/null || fail "the binary does not run on this machine" 70
  say "binary: ${destination} ($("${WORK_DIRECTORY}/asdd" --version))"
  [[ "${DRY_RUN}" == "true" ]] && return 0
  confirm "Write ${destination}?" || fail "stopped before writing the binary" 1
  mkdir -p -- "${BIN_DIRECTORY}"
  [[ -f "${destination}" ]] && cp -p -- "${destination}" "${destination}.backup-$(date +%Y%m%d%H%M%S)"
  install -m 0755 "${WORK_DIRECTORY}/asdd" "${destination}"
  "${destination}" validate >/dev/null || fail "the installed binary does not validate its own plugin sources" 70
  say "installed and validated ${destination}"
  [[ ":${PATH}:" == *":${BIN_DIRECTORY}:"* ]] || say "add ${BIN_DIRECTORY} to PATH so that the harnesses can start asdd"
}

detected_targets() {
  [[ ${#SELECTED_TARGETS[@]} -gt 0 ]] && { printf '%s\n' "${SELECTED_TARGETS[@]}"; return 0; }
  local index
  for index in "${!HARNESS_TARGETS[@]}"; do
    command -v "${HARNESS_EXECUTABLES[$index]}" >/dev/null 2>&1 && printf '%s\n' "${HARNESS_TARGETS[$index]}"
  done
  return 0
}

install_packages() {
  local binary="${WORK_DIRECTORY}/asdd" target line
  local targets=()
  [[ "${DRY_RUN}" == "true" ]] || binary="${BIN_DIRECTORY}/asdd"
  while IFS= read -r line; do targets+=("${line}"); done < <(detected_targets)
  [[ ${#targets[@]} -gt 0 ]] || { say "no harness found; install one and run this again with --harness"; return 0; }
  say "harnesses: ${targets[*]}"
  for target in "${targets[@]}"; do
    say "== ${target}"
    "${binary}" install --target "${target}" --scope "${SCOPE}" --dir "${INSTALL_DIRECTORY}" --dry-run
    [[ "${DRY_RUN}" == "true" ]] && continue
    confirm "Write the ${target} package into ${INSTALL_DIRECTORY}?" || { say "skipped ${target}"; continue; }
    "${binary}" install --target "${target}" --scope "${SCOPE}" --dir "${INSTALL_DIRECTORY}"
  done
}

main() {
  parse_arguments "$@"
  check_arguments
  require_tools uname awk mktemp install
  WORK_DIRECTORY="$(mktemp -d)"
  trap cleanup EXIT
  obtain_binary
  install_binary
  install_packages
  say "done; run asdd doctor inside a project to check the installation"
}

main "$@"
