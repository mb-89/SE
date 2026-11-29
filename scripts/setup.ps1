<#
.SYNOPSIS
Installs se's git hooks (public-safety check) into a repository: se itself by default, or -Repo,
such as a project SE works on. All of it is the checkout's local configuration, never a file the
project commits (docs/method.md "What CI still checks"): it ignores the public check's local list
(.public-check.local, never checked in) in the checkout's info/exclude where no .gitignore of it
does, installs the merge driver of generated files (merge.se-generated), and sets the repository's
commit identity as work_tickets.py sync does, so its first commit already carries it. In se's own
checkout it then installs obs's adapter component obs-html where it is missing, which the docs
and decks build with (`build_docs.py --install-html`).

With -Copilot (opt-in) it then installs SE for GitHub Copilot there: `copilot.py install`
(docs/copilot.md, "Another repository"). Without it nothing else changes. Twin of setup.sh.
#>
param([string]$Repo, [switch]$Copilot)

# Runs se's script scripts/<first argument> with the remaining arguments, as .githooks/se-script does.
function Invoke-SeScript {
    $script = Join-Path $PSScriptRoot $args[0]
    $rest = @($args | Select-Object -Skip 1)
    if (Get-Command uv -ErrorAction SilentlyContinue) {
        uv run --no-project --quiet python $script @rest
    } else {
        python $script @rest
    }
}

# Its git goes through se's git door (scripts/git_door.py).
$seRoot = Invoke-SeScript git_door.py -C (Join-Path $PSScriptRoot '..') rev-parse --show-toplevel
if ($LASTEXITCODE -ne 0) { exit 1 }
if (-not $Repo) { $Repo = $seRoot }
$target = Invoke-SeScript git_door.py -C $Repo rev-parse --show-toplevel
if ($LASTEXITCODE -ne 0) { exit 1 }
if ($target -eq $seRoot) { $hooks = '.githooks' } else { $hooks = "$seRoot/.githooks" }
# The checkout's own hooks that stop running once core.hooksPath names se's are named first, by the
# se binary SE's checkout pins (se_modules.py app-binary, components/start), which bootstrap.sh
# --binary places where it is missing.
$spec = -split (Invoke-SeScript se_modules.py --root $seRoot app-binary --project $seRoot)
if ($LASTEXITCODE -ne 0) { exit 1 }
$seBin = Join-Path $HOME ".se/bin/$($spec[0])-$($spec[1]).exe"
if (-not (Test-Path $seBin)) {
    bash (Join-Path $PSScriptRoot 'bootstrap.sh') --binary | Write-Host
    if ($LASTEXITCODE -ne 0) { exit 1 }
}
& $seBin stopped-hooks --repo $target --hooks $hooks
Invoke-SeScript git_door.py -C $target config core.hooksPath $hooks
if ($LASTEXITCODE -ne 0) { exit 1 }
Write-Output "core.hooksPath of $target set to $hooks"
# The merge driver of the generated files a merge regenerates (.gitattributes merge=se-generated):
# it keeps our side, and the merge's commit hooks regenerate them (scripts/generated.py "The merge").
Invoke-SeScript git_door.py -C $target config merge.se-generated.name "a generated file: keep ours, the merge's commit hooks regenerate it"
if ($LASTEXITCODE -ne 0) { exit 1 }
Invoke-SeScript git_door.py -C $target config merge.se-generated.driver true
if ($LASTEXITCODE -ne 0) { exit 1 }
Write-Output "merge driver se-generated of $target set"
$localList = '.public-check.local'
$exclude = Invoke-SeScript git_door.py -C $target rev-parse --path-format=absolute --git-path info/exclude
if ($LASTEXITCODE -ne 0) { exit 1 }
$ignored = $false
foreach ($file in @((Join-Path $target '.gitignore'), $exclude)) {
    $lines = if (Test-Path $file) { [IO.File]::ReadAllText($file) -split "`r?`n" } else { @() }
    if ($lines -contains $localList -or $lines -contains "/$localList") { $ignored = $true }
}
if (-not $ignored) {
    $text = if (Test-Path $exclude) { [IO.File]::ReadAllText($exclude) } else { '' }
    if ($text -and -not $text.EndsWith("`n")) { $text += "`n" }
    New-Item -ItemType Directory -Force -Path (Split-Path $exclude) | Out-Null
    [IO.File]::WriteAllText($exclude, "$text$localList`n", (New-Object Text.UTF8Encoding $false))
    Write-Output "$localList added to $exclude"
}
Invoke-SeScript work_tickets.py identity --worktree $target
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
if ($target -eq $seRoot) {
    Invoke-SeScript build_docs.py --install-html
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
}
if ($Copilot) {
    Invoke-SeScript copilot.py install --repo $target
    if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
}
