#!/usr/bin/env bash
# install.sh — minimalist installer for pkt-git.
# Supports both local repository builds and standalone `curl | bash` installs.
set -Eeuo pipefail

REPO="${PKTG_REPO:-MarkOne-dev/pkt-git}"
BIN_DIR="${PKTG_BIN_DIR:-${HOME}/.local/bin}"
WITH_FONTS="${PKTG_WITH_FONTS:-0}"
NONINTERACTIVE="${PKTG_NONINTERACTIVE:-0}"

SCRIPT_DIR=""
ROOT_DIR=""
if [[ -n "${BASH_SOURCE[0]:-}" && -f "${BASH_SOURCE[0]}" ]]; then
    SCRIPT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
    ROOT_DIR="$(cd -- "$SCRIPT_DIR/.." && pwd)"
fi

TMP_WORK=""
cleanup() {
    [[ -n "${TMP_WORK}" && -d "${TMP_WORK}" ]] && rm -rf "${TMP_WORK}" || true
}
trap cleanup EXIT

# --- Minimalist UI helpers ----------------------------------------------------
USE_COLOR=0
if [[ -t 1 && -z "${NO_COLOR:-}" && "${TERM:-}" != "dumb" ]]; then
    USE_COLOR=1
fi

if [[ "${USE_COLOR}" -eq 1 ]]; then
    BOLD=$'\033[1m'
    DIM=$'\033[2m'
    CYAN=$'\033[36m'
    GREEN=$'\033[32m'
    YELLOW=$'\033[33m'
    RED=$'\033[31m'
    RESET=$'\033[0m'
    SYM_INFO="${CYAN}ℹ${RESET}"
    SYM_OK="${GREEN}✔${RESET}"
    SYM_WARN="${YELLOW}⚠${RESET}"
    SYM_ERR="${RED}✖${RESET}"
else
    BOLD="" DIM="" CYAN="" GREEN="" YELLOW="" RED="" RESET=""
    SYM_INFO="[info]"
    SYM_OK="[ok]"
    SYM_WARN="[warn]"
    SYM_ERR="[err]"
fi

ui_info() { printf "  %s %s\n" "${SYM_INFO}" "$*"; }
ui_ok()   { printf "  %s %s\n" "${SYM_OK}" "$*"; }
ui_warn() { printf "  %s %s\n" "${SYM_WARN}" "$*" >&2; }
ui_err()  { printf "  %s %s\n" "${SYM_ERR}" "$*" >&2; }

die() {
    ui_err "$*"
    exit 1
}

run_step() {
    local label="$1"
    shift

    local log_file
    log_file="$(mktemp "${TMPDIR:-/tmp}/pkt-step.XXXXXX")"

    if [[ "${USE_COLOR}" -eq 1 ]] && command -v gum >/dev/null 2>&1; then
        if gum spin --spinner dot --title "  ${label}..." -- "$@" >"${log_file}" 2>&1; then
            rm -f "${log_file}"
            ui_ok "${label}"
            return 0
        else
            local rc=$?
            ui_err "${label}"
            cat "${log_file}" >&2 || true
            rm -f "${log_file}"
            return "${rc}"
        fi
    fi

    if [[ "${USE_COLOR}" -eq 1 ]]; then
        "$@" >"${log_file}" 2>&1 &
        local pid=$!
        local frames=('⠋' '⠙' '⠹' '⠸' '⠼' '⠴' '⠦' '⠧' '⠇' '⠏')
        local i=0
        while kill -0 "${pid}" 2>/dev/null; do
            printf "\r  ${CYAN}%s${RESET} %s..." "${frames[$((i % 10))]}" "${label}"
            i=$((i + 1))
            sleep 0.08
        done
        local rc=0
        wait "${pid}" || rc=$?
        printf "\r\033[K"
        if [[ "${rc}" -eq 0 ]]; then
            rm -f "${log_file}"
            ui_ok "${label}"
            return 0
        fi
        ui_err "${label}"
        cat "${log_file}" >&2 || true
        rm -f "${log_file}"
        return "${rc}"
    fi

    if "$@" >"${log_file}" 2>&1; then
        rm -f "${log_file}"
        ui_ok "${label}"
        return 0
    fi
    local rc=$?
    ui_err "${label}"
    cat "${log_file}" >&2 || true
    rm -f "${log_file}"
    return "${rc}"
}

usage() {
    cat <<EOF
Usage: install.sh [options]

Options:
  --bin-dir <dir>     Install pkt into <dir> (default: ~/.local/bin)
  --with-fonts        Install JetBrainsMono Nerd Font (optional)
  --non-interactive   Skip interactive prompts
  -h, --help          Show this help message
EOF
}

parse_args() {
    while [[ $# -gt 0 ]]; do
        case "$1" in
            --bin-dir)
                [[ $# -lt 2 ]] && die "--bin-dir requires a directory argument"
                BIN_DIR="$2"
                shift 2
                ;;
            --with-fonts)
                WITH_FONTS=1
                shift
                ;;
            --non-interactive)
                NONINTERACTIVE=1
                shift
                ;;
            -h|--help)
                usage
                exit 0
                ;;
            *)
                die "unknown option: $1 (run with --help)"
                ;;
        esac
    done
}

detect_platform() {
    local os arch
    os="$(uname -s 2>/dev/null || echo unknown)"
    arch="$(uname -m 2>/dev/null || echo unknown)"

    case "${os}" in
        Linux)  PLATFORM_OS="linux" ;;
        Darwin) PLATFORM_OS="darwin" ;;
        *)      die "unsupported operating system: ${os}" ;;
    esac

    case "${arch}" in
        x86_64|amd64)  PLATFORM_ARCH="amd64" ;;
        aarch64|arm64) PLATFORM_ARCH="arm64" ;;
        *)             die "unsupported architecture: ${arch}" ;;
    esac
}

install_git_if_missing() {
    if command -v git >/dev/null 2>&1; then
        return 0
    fi

    ui_info "Git not found; attempting automatic installation"
    local sudo_cmd=""
    if [[ "${EUID:-$(id -u)}" -ne 0 ]] && command -v sudo >/dev/null 2>&1; then
        sudo_cmd="sudo"
    fi

    if command -v apt-get >/dev/null 2>&1; then
        run_step "Installing Git via apt-get" bash -c "${sudo_cmd} apt-get update -qq && ${sudo_cmd} apt-get install -y -qq git" || true
    elif command -v dnf >/dev/null 2>&1; then
        run_step "Installing Git via dnf" ${sudo_cmd} dnf install -y -q git || true
    elif command -v pacman >/dev/null 2>&1; then
        run_step "Installing Git via pacman" ${sudo_cmd} pacman -Sy --noconfirm --quiet git || true
    elif command -v zypper >/dev/null 2>&1; then
        run_step "Installing Git via zypper" ${sudo_cmd} zypper install -y -q git || true
    elif command -v brew >/dev/null 2>&1; then
        run_step "Installing Git via Homebrew" brew install git || true
    else
        ui_warn "Could not auto-install Git; please install Git manually."
    fi
}

configure_git_identity_if_needed() {
    command -v git >/dev/null 2>&1 || return 0

    local user_name user_email
    user_name="$(git config user.name 2>/dev/null || true)"
    user_email="$(git config user.email 2>/dev/null || true)"
    [[ -n "${user_name}" && -n "${user_email}" ]] && return 0

    if [[ -t 0 && "${CI:-0}" != "1" && "${NONINTERACTIVE}" != "1" ]]; then
        printf "\n"
        ui_info "Git identity is not configured yet (needed for commits)."
        if [[ -z "${user_name}" ]]; then
            read -r -p "    Name : " user_name || true
            [[ -n "${user_name}" ]] && git config --global user.name "${user_name}"
        fi
        if [[ -z "${user_email}" ]]; then
            read -r -p "    Email: " user_email || true
            [[ -n "${user_email}" ]] && git config --global user.email "${user_email}"
        fi
    fi
}

install_nerd_font_if_requested() {
    [[ "${WITH_FONTS}" == "1" ]] || return 0
    [[ "${PKTG_SKIP_FONTS:-0}" == "1" ]] && return 0

    if command -v fc-list >/dev/null 2>&1 && fc-list : family 2>/dev/null | grep -qi "Nerd Font"; then
        ui_ok "Nerd Font already installed"
        return 0
    fi

    local os="${PLATFORM_OS}"
    if [[ "${os}" == "darwin" ]]; then
        if command -v brew >/dev/null 2>&1; then
            run_step "Installing JetBrainsMono Nerd Font via Homebrew" brew install --cask font-jetbrains-mono-nerd-font || ui_warn "Font install skipped"
        fi
        return 0
    fi

    local font_dir="${HOME}/.local/share/fonts/NerdFonts"
    if [[ -d "${font_dir}" ]] && ls "${font_dir}"/*JetBrainsMono* >/dev/null 2>&1; then
        ui_ok "JetBrainsMono Nerd Font already installed"
        return 0
    fi

    local font_url="https://github.com/ryanoasis/nerd-fonts/releases/latest/download/JetBrainsMono.tar.xz"
    local tmp_font_dir="${TMP_WORK}/fonts"
    mkdir -p "${font_dir}" "${tmp_font_dir}"

    if command -v curl >/dev/null 2>&1; then
        if run_step "Downloading JetBrainsMono Nerd Font" curl -fsSL "${font_url}" -o "${tmp_font_dir}/font.tar.xz"; then
            tar -xf "${tmp_font_dir}/font.tar.xz" -C "${tmp_font_dir}" 2>/dev/null || true
            find "${tmp_font_dir}" -name "*.ttf" -exec cp -f {} "${font_dir}/" \; 2>/dev/null || true
            command -v fc-cache >/dev/null 2>&1 && fc-cache -f "${font_dir}" >/dev/null 2>&1 || true
        else
            ui_warn "Could not download Nerd Font (install manually from https://www.nerdfonts.com)"
        fi
    else
        ui_warn "curl not found; skipping Nerd Font download"
    fi
}

resolve_binary() {
    local asset_name="pkt_${PLATFORM_OS}_${PLATFORM_ARCH}"

    if [[ -n "${PKTG_SOURCE:-}" ]]; then
        [[ -f "${PKTG_SOURCE}" ]] || die "PKTG_SOURCE binary not found: ${PKTG_SOURCE}"
        RESOLVED_BIN="${PKTG_SOURCE}"
        return 0
    fi

    if [[ -n "${ROOT_DIR}" ]]; then
        for candidate in "${ROOT_DIR}/bin/pkt" "${ROOT_DIR}/dist/${asset_name}" "${ROOT_DIR}/pkt"; do
            if [[ -x "${candidate}" ]]; then
                RESOLVED_BIN="${candidate}"
                ui_ok "Using prebuilt binary (${candidate})"
                return 0
            fi
        done

        if [[ -f "${ROOT_DIR}/go.mod" ]] && command -v go >/dev/null 2>&1; then
            local built="${TMP_WORK}/pkt"
            local version
            version="$(git -C "${ROOT_DIR}" describe --tags --always 2>/dev/null || echo "0.1.0")"
            local ldflags="-s -w -X github.com/MarkOne-dev/pkt-git/internal/config.Version=${version}"
            run_step "Building pkt (${version}) from source" bash -c "cd '${ROOT_DIR}' && CGO_ENABLED=0 go build -ldflags '${ldflags}' -o '${built}' ./cmd/pkt"
            RESOLVED_BIN="${built}"
            return 0
        fi
    fi

    command -v curl >/dev/null 2>&1 || die "no local binary found and curl is missing to download a release"
    local url="https://github.com/${REPO}/releases/latest/download/${asset_name}"
    local downloaded="${TMP_WORK}/pkt"
    run_step "Downloading ${asset_name} from GitHub Releases" curl -fsSL "${url}" -o "${downloaded}"
    chmod 0755 "${downloaded}"
    RESOLVED_BIN="${downloaded}"
}

configure_path_if_needed() {
    case ":${PATH}:" in
        *":${BIN_DIR}:"*) return 0 ;;
    esac

    local export_line="export PATH=\"\${PATH}:${BIN_DIR}\""
    local updated=0
    for rc in "${HOME}/.bashrc" "${HOME}/.zshrc" "${HOME}/.bash_profile" "${HOME}/.profile"; do
        if [[ -f "${rc}" ]] && ! grep -Fq "${BIN_DIR}" "${rc}"; then
            printf '\n# Added by pkt-git installer\n%s\n' "${export_line}" >> "${rc}"
            updated=1
        fi
    done

    if [[ "${updated}" -eq 1 ]]; then
        ui_ok "Added ${BIN_DIR} to shell profile"
    else
        ui_warn "Add ${BIN_DIR} to your PATH: ${DIM}export PATH=\"\$PATH:${BIN_DIR}\"${RESET}"
    fi
}

main() {
    parse_args "$@"
    detect_platform
    TMP_WORK="$(mktemp -d "${TMPDIR:-/tmp}/pkt-git-install.XXXXXX")"

    printf "\n  ${BOLD}pkt-git${RESET} ${DIM}installer (%s/%s)${RESET}\n\n" "${PLATFORM_OS}" "${PLATFORM_ARCH}"

    install_git_if_missing
    install_nerd_font_if_requested

    RESOLVED_BIN=""
    resolve_binary

    local target="${BIN_DIR}/pkt"
    mkdir -p "${BIN_DIR}"
    local tmp_target
    tmp_target="$(mktemp "${BIN_DIR}/.pkt.XXXXXX")"
    install -m 0755 "${RESOLVED_BIN}" "${tmp_target}"
    mv -f "${tmp_target}" "${target}"
    ui_ok "Installed binary to ${DIM}${target}${RESET}"

    if [[ -t 0 && -t 1 && "${CI:-0}" != "1" && "${NONINTERACTIVE}" != "1" ]]; then
        "${target}" setup || true
    elif [[ "${PKTG_SKIP_SKILLS:-0}" != "1" ]]; then
        if "${target}" skills >/dev/null 2>&1; then
            ui_ok "Synced agent skills"
        fi
    fi

    configure_path_if_needed

    local ver
    ver="$("${target}" --version 2>/dev/null || echo "installed")"
    printf "\n  ${GREEN}${BOLD}Done!${RESET} ${BOLD}%s${RESET} is ready.\n" "${ver}"
    printf "  ${DIM}Next:${RESET} run ${CYAN}pkt init${RESET} in your lab folder, or ${CYAN}pkt setup${RESET} anytime to reconfigure.\n\n"
}

main "$@"
