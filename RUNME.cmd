:<<"::SH"
@echo off
setlocal
rem RUNME: SE's entry point (C21), one file for cmd, PowerShell and sh (C14, IN1.1). cmd runs this batch part;
rem PowerShell runs it through cmd; sh skips it as a here-document and runs the sh part below. The batch part has
rem no labels: cmd finds labels in a file with LF line ends only in its first 512 bytes. Lines are LF, ASCII.
rem The host may have only winget (F1, IF2): RUNME installs Git, and Go when the copy has no build. winget does
rem not change the PATH of this run, so RUNME adds the Path values of the registry after an install.
set "here=%~dp0"
set "winget=winget install --exact --silent --accept-package-agreements --accept-source-agreements --id"
set "machine=HKLM\SYSTEM\CurrentControlSet\Control\Session Manager\Environment"
where git >nul 2>nul || (
  where winget >nul 2>nul || (
    >&2 echo RUNME: refused: Git is missing and there is no winget to install it; remedy: install Git, then run RUNME again
    exit /b 2
  )
  >&2 echo RUNME: installing Git ^(winget^)
  %winget% Git.Git >nul
  for /f "skip=2 tokens=2,*" %%a in ('reg query "%machine%" /v Path 2^>nul') do set "mpath=%%b"
  for /f "skip=2 tokens=2,*" %%a in ('reg query HKCU\Environment /v Path 2^>nul') do set "upath=%%b"
  call set "PATH=%%PATH%%;%%mpath%%;%%upath%%"
)
where git >nul 2>nul || (
  >&2 echo RUNME: could not install Git with winget; remedy: install Git, then run RUNME again
  exit /b 1
)
set "bin=%here%bin"
if not exist "%here%bin\runme.exe" set "bin=%here%.build"
if not exist "%here%bin\runme.exe" (
  where go >nul 2>nul || (
    where winget >nul 2>nul || (
      >&2 echo RUNME: refused: Go is missing and there is no winget to install it; remedy: install Go, then run RUNME again
      exit /b 2
    )
    >&2 echo RUNME: installing Go ^(winget^)
    %winget% GoLang.Go >nul
    for /f "skip=2 tokens=2,*" %%a in ('reg query "%machine%" /v Path 2^>nul') do set "mpath=%%b"
    for /f "skip=2 tokens=2,*" %%a in ('reg query HKCU\Environment /v Path 2^>nul') do set "upath=%%b"
    call set "PATH=%%PATH%%;%%mpath%%;%%upath%%"
    where go >nul 2>nul || (
      >&2 echo RUNME: could not install Go with winget; remedy: install Go, then run RUNME again
      exit /b 1
    )
  )
)
rem GOTOOLCHAIN=auto: an older Go fetches the Go version that se\go.mod names. -buildvcs=false: a downloaded copy
rem has no .git. The output folder ends with "/": a "\" before the closing quote would escape the quote.
if not exist "%here%bin\runme.exe" (
  pushd "%here%se" || exit /b 1
  set "GOTOOLCHAIN=auto"
  go build -buildvcs=false -o "%here%.build/" ./installer/cmd/runme ./cmd/se ./cmd/se-hook || (
    popd
    exit /b 1
  )
  popd
)
"%bin%\runme.exe" %*
exit /b %errorlevel%
::SH
# RUNME: SE's entry point (C21). It runs the runme program of this copy of SE, from any branch.
# The host may have only the package manager (F1, IF2): RUNME installs Git first when it is missing, since SE may
# have been downloaded as a ZIP. A copy that carries a build (bin/runme and bin/se) uses it. Any other copy builds
# SE from se/ with Go first, and installs Go when it is missing. This script is the bootstrap: it runs before SE
# exists, so it is not in Go. The batch part above is the same for cmd and PowerShell (IN1.1).
set -eu
here="$(CDPATH='' cd -- "$(dirname -- "$0")" && pwd)"
sudo=""; [ "$(id -u)" = 0 ] || sudo="sudo"

# need <package> <name>: installs a missing program through apt, with a progress line. A first failure may be an
# empty package list (a fresh host), so RUNME updates the list once and tries again. apt's output is shown only on
# a failure: its first error line.
need() {
  if ! command -v apt-get >/dev/null 2>&1; then
    echo "RUNME: refused: $2 is missing and there is no apt to install it; remedy: install $2, then run RUNME again" >&2
    exit 2
  fi
  echo "RUNME: installing $2 (apt)" >&2
  apt="$sudo env DEBIAN_FRONTEND=noninteractive apt-get"
  if ! out=$($apt install -y -qq "$1" 2>&1); then
    $apt update -qq >/dev/null 2>&1 || true
    out=$($apt install -y -qq "$1" 2>&1) || {
      echo "RUNME: could not install $2 with apt ($(printf '%s\n' "$out" | grep '^E:' | head -n 1)); remedy: install $2, then run RUNME again" >&2
      exit 1
    }
  fi
}

command -v git >/dev/null 2>&1 || need git Git
bin="$here/bin"
if [ ! -x "$bin/runme" ]; then
  command -v go >/dev/null 2>&1 || need golang-go Go
  bin="$here/.build"
  # GOTOOLCHAIN=auto: an older Go (such as Ubuntu's) fetches the Go version that se/go.mod names.
  # -buildvcs=false: a downloaded copy has no .git, and the build needs no Git.
  (cd "$here/se" && GOTOOLCHAIN=auto go build -buildvcs=false -o "$bin/" ./installer/cmd/runme ./cmd/se ./cmd/se-hook)
fi
exec "$bin/runme" "$@"
