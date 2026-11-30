#!/usr/bin/env bash
# The session's start up to an interpreter; safe to run again after an interruption.
#
# Run at every session start by the Claude Code plugin and by Copilot's hooks (.github/hooks/se.json)
# with --hook, by SE on its first start elsewhere, and with --binary by RUNME (se.toml [runme]), which
# places `se` once. It holds only what runs before Python exists (docs/install.md "Install"):
#   git      required; cannot be installed without admin rights, so it names the one line to run
#   uv       installed into the user's home (~/.local/bin) from astral.sh when missing
#   Python   3.11 or newer, installed by uv into the user's home when missing
# then hands over, with its arguments, its standard input and the lines it said (--said), to
# scripts/se_bootstrap.py, which owns every step after: the se binary, the components, the
# identity, the core, the hooks and the greeting.
# Exit code 1 where a step here needs the person: the lines on stdout say what to run and why (the
# plugin's hook passes them on to the session); otherwise se_bootstrap.py's.
set -u
# uv's deprecated UV_NATIVE_TLS, which cloud environments set, becomes UV_SYSTEM_CERTS for all this
# runs, the core and the components it places with `uv run` among them: core.log stays free of
# uv's deprecation notice (as the render component's obs door does for the docs build, components/render/obs).
if [ -n "${UV_NATIVE_TLS:-}" ]; then
  export UV_SYSTEM_CERTS="${UV_SYSTEM_CERTS:-$UV_NATIVE_TLS}"
  unset UV_NATIVE_TLS
fi
se_root="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
uv_url="https://astral.sh/uv/install.sh"
uv_ps_url="https://astral.sh/uv/install.ps1"
python_version="3.11"
said=()
say() { said+=("se bootstrap: $*"); }
need() {
  say "$*"
  printf '%s\n' "${said[@]}"
  exit 1
}
windows=false
case "$(uname -s 2>/dev/null)" in MINGW* | MSYS* | CYGWIN*) windows=true ;; esac

# git: the one tool that needs the person.
if ! command -v git >/dev/null 2>&1; then
  if $windows; then
    need "git is missing; se's tools run git. Run: winget install --id Git.Git -e"
  elif [ "$(uname -s)" = Darwin ]; then
    need "git is missing; se's tools run git. Run: xcode-select --install"
  else
    need "git is missing; se's tools run git. Run: sudo apt-get install -y git (or your package manager's git)"
  fi
fi

# uv: into the user's home, no admin rights.
export PATH="$HOME/.local/bin:$HOME/.cargo/bin:$PATH"
if ! command -v uv >/dev/null 2>&1; then
  say "installing uv into $HOME/.local/bin (se's scripts run with it)"
  if $windows; then
    powershell -NoProfile -ExecutionPolicy ByPass -c "irm $uv_ps_url | iex" >/dev/null 2>&1
  elif command -v curl >/dev/null 2>&1; then
    curl -LsSf "$uv_url" | sh >/dev/null 2>&1
  elif command -v wget >/dev/null 2>&1; then
    wget -qO- "$uv_url" | sh >/dev/null 2>&1
  else
    need "uv is missing and neither curl nor wget is here to fetch it. Run: pip install --user uv"
  fi
  command -v uv >/dev/null 2>&1 ||
    need "installing uv failed (offline?). Run this again when online, or install it by hand: curl -LsSf $uv_url | sh"
fi

# Later shells of this Claude Code session find uv too.
if [ -n "${CLAUDE_ENV_FILE:-}" ]; then
  printf 'export PATH="%s:$PATH"\n' "$(dirname "$(command -v uv)")" >>"$CLAUDE_ENV_FILE"
fi

# Python: uv installs a managed one when none fits.
if ! uv python find ">=$python_version" >/dev/null 2>&1; then
  say "installing Python $python_version with uv (se's scripts need $python_version or newer)"
  uv python install "$python_version" >/dev/null 2>&1 ||
    need "installing Python with uv failed (offline?). Run this again when online: uv python install $python_version"
fi

# The hand-over: everything after runs in-process (scripts/se_bootstrap.py).
handed=()
for line in ${said[@]+"${said[@]}"}; do handed+=(--said "$line"); done
exec uv run --no-project --python ">=$python_version" python "$se_root/scripts/se_bootstrap.py" "$@" \
  ${handed[@]+"${handed[@]}"}
