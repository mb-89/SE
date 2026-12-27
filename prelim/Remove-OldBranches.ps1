<#
Deletes old branches on GitHub in se-flow, obs, obs-html and kern.
All their commits are in main or in a branch that stays, so no work is lost.

  .\Remove-OldBranches.ps1            shows what would go, and changes nothing
  .\Remove-OldBranches.ps1 -Delete    deletes them
  .\Remove-OldBranches.ps1 -LN24      puts the clean build of LN2.4 on work/LN2.4 in SE (issue 2614)

A branch that moved since 27 December 2026 stays. It needs git, with your GitHub sign-in.
#>
param([switch]$Delete, [switch]$LN24)
$owner = 'https://github.com/mb-89'

$list = @'
se-flow claude/overhaul-agents 72bf0e9aa1475b9ea3c3e52328f8da8b2e2535c8
se-flow claude/overhaul-bless-by-group b1ca6ae71ff3d5d6bf79bf3c35ec0d413c363052
se-flow claude/overhaul-platform-probes bab4c7ae95979d58bfd1e18f1bac91dffda4f372
se-flow provisional/47 2539e5bed819bb5a675344717df2fadbab38cfad
se-flow provisional/51 42f339f1c525585b99d2c5b1d028d998ed386419
se-flow provisional/52 dda8a23d385c681655f79d8f05fe61773d13cd76
se-flow provisional/CK2.6 e67cfa2eb5f0ed65fbf99b4304195ab4490a3398
se-flow provisional/LN1.7 ec85b1a6821df83de0d05b83f8f3d4a891189fcd
se-flow provisional/LN2.9 4b6b2fc7688d42af7b93b2eac69e6a3156f8081d
se-flow provisional/PG7 080a0fda4b485bd86783fd714ae7aac7ac9ea6b6
se-flow provisional/PS2.11 5ef2c17d9f182538c7f13d8ef4c55569d490db42
se-flow provisional/SE-1817 7a1c148f492c9f934076998346f6934d0525b9b7
se-flow provisional/SE-1820 1469b35b221cf7396933ba691aaefc3de22ebc50
se-flow provisional/SE-2172 dcbfa7c4a74f753f4d064ed0bb859301f68d3682
se-flow provisional/SE-2357 5bd70a30f76646487907339a48e0359d2be1531c
se-flow provisional/SE-2574 937da5cd0170af0bb8560674c6804b97fea2accf
se-flow provisional/T97 2af7b36516d6b5e1cffcaf865ee354aad6dac6a0
se-flow provisional/TF2 716d329ace924fee44ab1fac2830961c7bfcd248
se-flow provisional/WQ5.2 8068d8325c535ae0d05a56886b5dfe15cc6ed659
se-flow provisional/again d1ec82761f55b1ee080b876cf74383a184754a48
se-flow provisional/asks-less 484f001cb19ce7880f803c9df45f6ca82cd60a24
se-flow provisional/close-follows-moves 0062ec5e4a3879a58f51f3cb51ac20c472118ce8
se-flow provisional/cut-move a825dbdb574963b71b2ecbfd1db74da9b5f72b89
se-flow provisional/dispatcher-texts be861834664bbd92d266063f16187feba558cc1f
se-flow provisional/heard e35b1e401262d32fd936107fa3c11b689cef7721
se-flow provisional/main-next 87256560008c8977152c66de9b32352bf34032b3
se-flow provisional/main-next-2 fb308680adbf6712b494515ab35a2d7153c06023
se-flow provisional/mechanism 8e896550602acfe614299b7751b2c953f9236859
se-flow provisional/merge-cases b3bee74af8d4775d1c2ce05ae26ed3f519b0a16d
se-flow provisional/no-copy 0dc57b512b156e0cc9b41708521b1db618884a51
se-flow provisional/nothing 828d6d9dd91654670678312b492cdd3b522eae71
se-flow provisional/plan-tree 094ba1f9443fc52637634b135145ee713c62b654
se-flow provisional/runme e93568ecc3c017f8f6d2e3e245c30adde3b958cf
se-flow provisional/session-bless 41e480491e2f17481d7192e1484e84107c5c8da8
se-flow provisional/statistics-2 d328918eb15ea8e3ed9a8db0f227b98f6fe50d1b
se-flow provisional/statistics-git 13da8a203e75883288af8023752eee16c21efeb7
se-flow provisional/statistics-repair 1ec529480838548d237b2a8c62259ab74b753871
se-flow provisional/steady-tests 97eb526d9a9df2260e2989e6c8fb2f37051c4278
se-flow provisional/store-and-tests ffd2e6a4e2ff936f6bd2fe698b64f897064940da
se-flow provisional/store-repair 2ef4f296e2a013a228738f46088f43b96178048a
se-flow provisional/stories a449f97876b1aebec531d18b706e837b22696e41
se-flow provisional/tunnel 2f41a3895d533e8f11c76b9370a9149ce86f7716
se-flow provisional/tunnel-plan 0b1057ee9f6eafb06d9e8ca64a432e0ca70ad1ad
obs ccr-0d2f4014-6z34lf 72255c6182df1f41a78ac87fa85801b0ef7db724
obs ccr-e7eee5d4-g9qhd8 47074d607b9c43b6523b30aee886be62ca8235c0
obs provisional/904 215f60a0e56b0d7db624f3485eadbfdf8ec59104
obs provisional/907 3f48a6b73177e0cc149290e540113b521c60dafd
obs provisional/941 79606f24a1595f46b2f400cb3d8d76453db8c96d
obs provisional/950 bcd0ff513923c6ff72d604c40e0edaec0e8350b6
obs provisional/951 933369e58e898a5c83efdf5c93ef6ebb0067259c
obs provisional/952 83cdbe0677a417d767fc700474b3e0f374fe03ff
obs provisional/flow-config 65ee89354ca413d4c22e94be57965e52b32bfa61
obs-html provisional/115 c12b72635ab140c51c47f9d31723bcb23f92a6b9
obs-html provisional/119 b8f92ea6b7f6b79a1b60c86456f5cdc2ec4a62de
obs-html provisional/121 72b99a10aedb7a9c9048b5818831688393602d34
obs-html provisional/98 bdbee1c61dbcf24753ff41675c97d2aa84181163
obs-html provisional/faster-suite 398dd1831ae46fd24f1f55d4fbf43c9a1be0f9be
obs-html provisional/flow c773967b6dba4d2acd69943e7deca151c028ab05
obs-html provisional/flow-config 873c2fde6297f857ffcb072353d8d981bda43fb6
obs-html provisional/small-recordings 26fbf16e3501cd019651b9db3ec35cdb5606d8bf
kern land/ccr-e7eee5d4-g9qhd8 f36357eabee54b21169c2c58ddfdd6be5f67d731
'@

# git needs a repository to push from: an empty one in the temp folder does.
$work = Join-Path ([IO.Path]::GetTempPath()) ('old-branches-' + [guid]::NewGuid().ToString('N'))
git init -q --bare $work
if ($LASTEXITCODE -ne 0) { throw 'git does not run. Install git, then start this script again.' }

try {
    if ($LN24) {
        $url = "$owner/SE"
        $old = '26df4c48fe63a4c178cc6d7018f01d049c5006ac'
        $new = '62cfd5fcc01f40fdfd7bdcab60ae6830a3543e4d'
        $kept = (git ls-remote $url refs/heads/backup/LN2.4-with-TPL1) -split '\s+' | Select-Object -First 1
        if ($kept -ne $old) { throw 'The copy of the old build is not on backup/LN2.4-with-TPL1. Nothing was changed.' }
        git -C $work fetch -q $url refs/heads/work/LN2.4-rebuilt
        if ($LASTEXITCODE -ne 0) { throw 'The clean build could not be read. Nothing was changed.' }
        git -C $work push "--force-with-lease=refs/heads/work/LN2.4:$old" $url "${new}:refs/heads/work/LN2.4"
        if ($LASTEXITCODE -ne 0) { throw 'GitHub refused it, or work/LN2.4 moved. Nothing was changed.' }
        Write-Host 'Done: work/LN2.4 holds the clean build.'
        return
    }

    $gone = 0; $moved = 0; $failed = 0; $already = 0
    $rows = $list -split '\r?\n' | Where-Object { $_.Trim() } | ForEach-Object {
        $p = $_.Trim() -split ' '
        [pscustomobject]@{ Repo = $p[0]; Branch = $p[1]; Commit = $p[2] }
    }
    foreach ($group in ($rows | Group-Object Repo)) {
        $url = "$owner/$($group.Name)"
        $now = @{}
        $heads = git ls-remote --heads $url
        if ($LASTEXITCODE -ne 0) { Write-Warning "$($group.Name): could not be read, left alone."; $failed += $group.Count; continue }
        foreach ($h in $heads) { $c, $r = $h -split '\s+', 2; $now[$r -replace '^refs/heads/', ''] = $c }
        $specs = @()
        foreach ($row in $group.Group) {
            if (-not $now.ContainsKey($row.Branch)) { $already++; continue }
            if ($now[$row.Branch] -ne $row.Commit) { Write-Host "$($row.Repo) $($row.Branch): moved, stays"; $moved++; continue }
            $specs += $row
        }
        Write-Host "$($group.Name): $($specs.Count) of $($now.Count) branches"
        foreach ($row in $specs) {
            if (-not $Delete) { Write-Host "  would go: $($row.Branch)"; continue }
            $ref = "refs/heads/$($row.Branch)"
            git -C $work push -q "--force-with-lease=${ref}:$($row.Commit)" $url ":$ref"
            if ($LASTEXITCODE -eq 0) { $gone++; Write-Host "  deleted: $($row.Branch)" } else { $failed++; Write-Warning "  not deleted: $($row.Branch)" }
        }
    }
    if ($Delete) { Write-Host "Deleted $gone. Moved and kept $moved. Already gone $already. Failed $failed." }
    else { Write-Host 'Nothing was changed. Start it with -Delete to delete them.' }
}
finally { Remove-Item -Recurse -Force $work }
