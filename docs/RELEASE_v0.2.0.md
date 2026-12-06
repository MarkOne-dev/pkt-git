# pkt-git 0.2.0 — Workflow Ergonomics, Semantic Diffs & Minimalist Installer

`0.2.0` is a minor feature release focused on zero-friction onboarding, human-readable network diffs, safer topology validation, and a modern minimalist installation and setup experience.

## What's New

### 1. One-Step Initialization & Zero-Arg Auto-Detection
- **All-in-One `pkt init`**: Automatically runs `git init` when executed outside an existing Git repository, scaffolds `topologia/`, configures `.gitattributes`, installs `.githooks/`, and exports detected `.pkt`/`.pka` files in a single command.
- **Automatic Topology & Snapshot Discovery**: `pkt build`, `pkt inspect`, `pkt sync`, and `pkt verify` now auto-detect a single `.pkt`/`.pka` or `snapshot/*/base.snapshot.xml` when called without path arguments.

### 2. Semantic Network Diff (`pkt diff`)
- **Human-Readable Topology & IOS Config Diffs**: Added `pkt diff [ref1] [ref2]` to compare working snapshots against `HEAD` (or between Git refs/files), filtering out Packet Tracer coordinates and internal XML noise.
- **Separated Views**: Added `--topology` (devices and cables only) and `--configs` (per-device IOS running-config changes with semantic highlights for IP addressing, routing, VLANs, interfaces, and link state).

### 3. Familiar Workflow & Commit Guidance
- **Unified Status (`pkt status`)**: Shows binary vs. snapshot synchronization state, pending network changes against `HEAD`, and active merge conflicts.
- **Intuitive Command Aliases**: Added `pack` (`build`), `unpack` (`export`), and `check` (`verify`).
- **Guided Commit Messages (`prepare-commit-msg`)**: Installed automatically by `pkt init` to inject a commented semantic summary of staged network changes into the Git commit editor.

### 4. Safer Repackaging & Device-Scoped Conflict Resolution
- **Topology Structural Validation**: `pkt build` and `pkt verify` now validate link endpoints and port bindings to prevent orphan `<LINK>` references or duplicate port connections from producing broken `.pkt` files.
- **Device-Scoped Conflict Reporting**: `pkt resolve` now inspects conflict markers in `base.snapshot.xml` and `configs/*.cfg` to identify the exact affected devices and topology links.

### 5. Actionable Errors & Real-World Help Examples
- **Localized Remediation Hints**: Expanded English and Spanish (`en`/`es`) error hints for container truncation, invalid XML/topology structure, missing merge state, and locked files.
- **Practical CLI Examples**: Added real-world networking examples across `--help` output for core and inspection commands.

### 6. Minimalist Installer, TUI Setup Wizard & Self-Updater
- **Minimalist Installers (`install.sh` / `install.ps1`)**: Clean `uv`/`bun`-style ANSI output with spinners, standalone GitHub Releases download support (`curl | bash` / `irm | iex`), and opt-in Nerd Font installation (`--with-fonts` / `-WithFonts`).
- **Interactive Setup Wizard (`pkt setup`)**: Built with `charmbracelet/huh` for cross-platform configuration of interface language (`en`/`es`), global Git author identity, and bundled AI agent skills, with `--non-interactive` fallback for CI.
- **Self-Update (`pkt update`)**: Checks GitHub Releases (`--check`) and atomically updates the `pkt` binary for the current OS and architecture.
