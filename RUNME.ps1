# RUNME.ps1: SE's entry point on Windows (C21), the same as the RUNME script on Linux.
# The host may have only winget (F1, IF2): RUNME installs Git first when it is missing, since SE may have been
# downloaded as a ZIP. A copy that carries a build (bin\runme.exe and bin\se.exe) uses it. Any other copy builds SE
# from se\ with Go first, and installs Go when it is missing. This script is the bootstrap: it runs before SE
# exists, so it is not in Go.
# Run it so: powershell -ExecutionPolicy Bypass -File <SE folder>\RUNME.ps1 setup install
$ErrorActionPreference = 'Stop'
$here = Split-Path -Parent $MyInvocation.MyCommand.Path

# Has tells whether a program is on PATH.
function Has([string]$name) {
  return [bool](Get-Command $name -ErrorAction SilentlyContinue)
}

# Need installs a missing program through winget, with a progress line. winget does not change the PATH of this
# session, so RUNME reads PATH again from the registry after the install.
function Need([string]$id, [string]$name, [string]$program) {
  if (-not (Has 'winget')) {
    [Console]::Error.WriteLine("RUNME: refused: $name is missing and there is no winget to install it; remedy: install $name, then run RUNME again")
    exit 2
  }
  [Console]::Error.WriteLine("RUNME: installing $name (winget)")
  & winget install --id $id --exact --silent --accept-package-agreements --accept-source-agreements | Out-Null
  $machine = [Environment]::GetEnvironmentVariable('Path', 'Machine')
  $user = [Environment]::GetEnvironmentVariable('Path', 'User')
  $env:Path = "$machine;$user"
  if (-not (Has $program)) {
    [Console]::Error.WriteLine("RUNME: could not install $name with winget; remedy: install $name, then run RUNME again")
    exit 1
  }
}

if (-not (Has 'git')) { Need 'Git.Git' 'Git' 'git' }
$bin = Join-Path $here 'bin'
if (-not (Test-Path (Join-Path $bin 'runme.exe'))) {
  if (-not (Has 'go')) { Need 'GoLang.Go' 'Go' 'go' }
  $bin = Join-Path $here '.build'
  # GOTOOLCHAIN=auto: an older Go fetches the Go version that se\go.mod names.
  # -buildvcs=false: a downloaded copy has no .git, and the build needs no Git.
  $env:GOTOOLCHAIN = 'auto'
  Push-Location (Join-Path $here 'se')
  try {
    & go build -buildvcs=false -o "$bin\" ./cmd/runme ./cmd/se ./cmd/se-hook
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
  } finally {
    Pop-Location
  }
}
& (Join-Path $bin 'runme.exe') @args
exit $LASTEXITCODE
