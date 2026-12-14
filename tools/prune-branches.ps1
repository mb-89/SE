# Prune the remote branches of mb-89/SE.
# Run it from anywhere: right-click the file, then "Run with PowerShell". It needs Git for Windows and
# your GitHub sign-in (Git Credential Manager asks once if needed). It does not touch any local clone:
# it works in a temporary bare clone and removes it at the end.
#
# 1. A branch whose tip is already in a kept branch is deleted: nothing is lost.
# 2. A child session's report branch (one report file, its findings already applied) is kept as the
#    tag archive/<branch>, then deleted. To get one back:
#    git push origin archive/<branch>:refs/heads/<branch>
# 3. Every other branch stays and is listed.
#
# It first shows what it would do and asks you to type YES. Anything else stops it with no change.

$ErrorActionPreference = 'Continue'  # native git errors are checked through $LASTEXITCODE
$Repo = 'https://github.com/mb-89/SE.git'
$Keep = @('main', 'claude/happy-tesla-va0d5i', 'claude/happy-tesla-va0d5i-night')
$Reports = @(
  'claude/check-62', 'claude/contract-language-research', 'claude/keen-newton-fko91v',
  'claude/project-thread-e64949', 'claude/project-thread-ulmpyl', 'claude/review-63', 'gate5-round2-review',
  'claude/gate5-review', 'claude/project-thread-12xpm0', 'claude/project-thread-19d4l3',
  'claude/project-thread-1mg5ye', 'claude/project-thread-a8bquq', 'claude/project-thread-atth1d',
  'claude/project-thread-ftwpjt', 'claude/project-thread-i067s6', 'claude/project-thread-q58tqz',
  'claude/project-thread-qq6n5e', 'claude/project-thread-yp0eok', 'claude/round2-delta-1797154404',
  'claude/scoring-9a-delta', 'claude/project-thread-4aj5ek'
)

function Stop-WithPause([string]$Text) {
  Write-Host $Text
  Read-Host 'Press Enter to close' | Out-Null
  exit
}

if (-not (Get-Command git -ErrorAction SilentlyContinue)) { Stop-WithPause 'Git is not installed or not on PATH.' }

$Tmp = Join-Path ([IO.Path]::GetTempPath()) ('se-prune-' + [Guid]::NewGuid().ToString('N').Substring(0, 8))
try {
  Write-Host "Reading the branches of $Repo ..."
  git clone --bare --filter=blob:none --quiet $Repo $Tmp
  if ($LASTEXITCODE -ne 0) { Stop-WithPause 'The clone failed. Check your network and GitHub sign-in.' }

  $all = @(git -C $Tmp for-each-ref --format='%(refname:strip=2)' refs/heads/)
  $merged = @(); $archive = @(); $other = @()
  foreach ($b in $all) {
    if ($Keep -contains $b) { continue }
    $isMerged = $false
    foreach ($k in $Keep) {
      git -C $Tmp merge-base --is-ancestor "refs/heads/$b" "refs/heads/$k" 2>$null
      if ($LASTEXITCODE -eq 0) { $isMerged = $true; break }
    }
    if ($isMerged) { $merged += $b }
    elseif ($Reports -contains $b) { $archive += $b }
    else { $other += $b }
  }

  Write-Host ''
  Write-Host "Branches now: $($all.Count)"
  Write-Host "Delete, fully merged: $($merged.Count)"
  $merged | ForEach-Object { Write-Host "  $_" }
  Write-Host "Keep as tag archive/<branch>, then delete: $($archive.Count)"
  $archive | ForEach-Object { Write-Host "  $_" }
  Write-Host "Keep, not merged (iteration 1 and benchmark work; your call): $($other.Count)"
  $other | ForEach-Object { Write-Host "  $_" }
  Write-Host ''

  if (($merged.Count + $archive.Count) -eq 0) { Stop-WithPause 'Nothing to prune.' }
  $answer = Read-Host 'Type YES to do this, anything else to stop'
  if ($answer -cne 'YES') { Stop-WithPause 'Stopped. Nothing changed.' }

  if ($archive.Count -gt 0) {
    foreach ($b in $archive) { git -C $Tmp tag -f "archive/$b" "refs/heads/$b" | Out-Null }
    git -C $Tmp push --quiet origin ($archive | ForEach-Object { "refs/tags/archive/$_" })
    if ($LASTEXITCODE -ne 0) { Stop-WithPause 'Pushing the archive tags failed. No branch was deleted.' }
  }
  $del = @($merged + $archive)
  git -C $Tmp push --quiet origin --delete $del
  if ($LASTEXITCODE -ne 0) { Stop-WithPause 'Deleting the branches failed. The archive tags are kept.' }

  $left = @(git ls-remote --heads $Repo).Count
  Stop-WithPause "Done. Deleted $($del.Count) branches; $left remain."
}
finally {
  if (Test-Path $Tmp) { Remove-Item -Recurse -Force $Tmp -ErrorAction SilentlyContinue }
}
