$ErrorActionPreference = 'Stop'
$Base = 'http://localhost:8088/api'
$StateFile = Join-Path $PSScriptRoot 'state.json'
$Tasks = 'contoh-catat', 'contoh-kerja', 'contoh-windows'

function Api($Path, $Method = 'Get', $Body) {
    $p = @{ Uri = "$Base/$Path"; Method = $Method; Headers = @{ 'X-Guaiva' = '1' } }
    if ($Body) { $p.Body = $Body | ConvertTo-Json; $p.ContentType = 'application/json' }
    try { Invoke-RestMethod @p }
    catch {
        $msg = if ($_.ErrorDetails.Message) { $_.ErrorDetails.Message } else { $_.Exception.Message }
        throw "guaiva ($Path): $msg"
    }
}
