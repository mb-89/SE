# The launcher of SE's MCP door (`se mcp`, docs/start.md "The MCP door"), the PowerShell twin of se_mcp.sh,
# which owns what it does; the two answer alike.
#
#   powershell -NoProfile -ExecutionPolicy Bypass -File se_mcp.ps1 --root <project>
#
# It finds the binary as se_mcp.sh does and runs it as `se mcp-launch --launcher ps1` on this
# process's standard input and output; where no binary is in place at all, it answers as a door
# of one tool, logging in <root>\.se\.runtime.
$ErrorActionPreference = 'Stop'
$seRoot = Split-Path -Parent $PSScriptRoot
$version = ''
$pin = Join-Path (Join-Path $seRoot 'components') 'release.toml'
if (Test-Path -LiteralPath $pin) {
    foreach ($line in [IO.File]::ReadAllLines($pin)) {
        if ($line -match '^version\s*=\s*"([^"]*)"') { $version = $Matches[1]; break }
    }
}
$suffix = if ([IO.Path]::DirectorySeparatorChar -eq '\') { '.exe' } else { '' }
$binDir = Join-Path (Join-Path $HOME '.se') 'bin'
$wanted = if ($env:SE_MCP_BIN) { $env:SE_MCP_BIN } else { Join-Path $binDir "se-$version$suffix" }
# The version in place serves only where it has the verb: one from before it would refuse it.
foreach ($bin in @($wanted, (Join-Path $binDir "se$suffix"))) {
    if (Test-Path -LiteralPath $bin -PathType Leaf) {
        if ($bin -ne $wanted) {
            & $bin help mcp-launch *> $null
            if ($LASTEXITCODE -ne 0) { continue }
        }
        $shell = (Get-Process -Id $PID).Path
        $quoted = @('mcp-launch', '--se', "`"$seRoot`"", '--launcher', 'ps1', '--shell', "`"$shell`"") +
            @($args | ForEach-Object { "`"$_`"" })
        # -NoNewWindow: the binary inherits this process's standard input and output, which carry MCP.
        $door = Start-Process -FilePath $bin -ArgumentList $quoted -NoNewWindow -Wait -PassThru
        exit $door.ExitCode
    }
}

# No binary at all: answer as a door of one tool.
$root = (Get-Location).Path
for ($i = 0; $i -lt $args.Count; $i++) {
    if ($args[$i] -eq '--root' -and $i + 1 -lt $args.Count) { $root = [string]$args[$i + 1]; $i++ }
    elseif ([string]$args[$i] -like '--root=*') { $root = ([string]$args[$i]).Substring(7) }
}
$why = "se $version is not in place at $wanted"
try {
    $runtime = Join-Path (Join-Path $root '.se') '.runtime'
    New-Item -ItemType Directory -Force -Path $runtime | Out-Null
    [IO.File]::AppendAllText((Join-Path $runtime 'mcp.log'), "$([DateTime]::UtcNow.ToString('yyyy-MM-ddTHH:mm:ssZ')) se_mcp.ps1: not installed: $why`n")
} catch {}
function Json([string]$text) { return $text.Replace('\', '\\').Replace('"', '\"').Replace("`t", ' ') }
$message = Json $why
$remedy = Json "run setup in the project: cd '$root'; bash '$seRoot/scripts/bootstrap.sh' --hook, then restart the se MCP server"
$said = "not-installed: $message. Remedy: $remedy."
$out = New-Object IO.StreamWriter([Console]::OpenStandardOutput(), (New-Object Text.UTF8Encoding($false)))
$out.NewLine = "`n"
$out.AutoFlush = $true
$in = New-Object IO.StreamReader([Console]::OpenStandardInput(), (New-Object Text.UTF8Encoding($false)))
function Answer([string]$id, [string]$body) { $out.WriteLine('{"jsonrpc":"2.0","id":' + $id + ',' + $body + '}') }
while ($null -ne ($line = $in.ReadLine())) {
    if ($line -notmatch '"method"\s*:\s*"([^"]+)"') { continue }
    $method = $Matches[1]
    if ($line -notmatch '"id"\s*:\s*("[^"]*"|-?[0-9]+)') { continue }  # a notification
    $id = $Matches[1]
    switch ($method) {
        'initialize' {
            $protocol = '2025-06-18'
            if ($line -match '"protocolVersion"\s*:\s*"([^"]+)"') { $protocol = $Matches[1] }
            Answer $id ('"result":{"protocolVersion":"' + $protocol + '","capabilities":{"tools":{}},"serverInfo":{"name":"se","version":"' + (Json $version) + '"},"instructions":"' + $said + '"}')
        }
        'tools/list' {
            Answer $id '"result":{"tools":[{"name":"status","title":"status","description":"Whether SE''s core runs. SE''s binary is not installed here: every call says what to run.","inputSchema":{"type":"object","properties":{},"additionalProperties":false},"annotations":{"readOnlyHint":true}}]}'
        }
        'tools/call' {
            Answer $id ('"result":{"isError":true,"content":[{"type":"text","text":"' + $said + '"}],"structuredContent":{"error":"not-installed","message":"' + $message + '","remedy":"' + $remedy + '"}}')
        }
        'ping' { Answer $id '"result":{}' }
        default { Answer $id ('"error":{"code":-32601,"message":"se_mcp.ps1 offers no ' + (Json $method) + ' while SE''s binary is not installed"}') }
    }
}
