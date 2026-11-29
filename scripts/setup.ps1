<#
.SYNOPSIS
Installs se's git hooks (public-safety check) into a repository: se itself by default, or -Repo,
such as a project that uses se as a module; -Copilot (opt-in) then installs SE for GitHub Copilot
there. Every step is scripts/se_setup.py's, whose docstring owns them; this hands it the repository
and the switch, as .githooks/se-script runs a script. Twin of setup.sh.
#>
param([string]$Repo, [switch]$Copilot)

$arguments = @()
if ($Repo) { $arguments += $Repo }
if ($Copilot) { $arguments += '--copilot' }
$script = Join-Path $PSScriptRoot 'se_setup.py'
if (Get-Command uv -ErrorAction SilentlyContinue) {
    uv run --no-project --quiet python $script @arguments
} else {
    python $script @arguments
}
exit $LASTEXITCODE
