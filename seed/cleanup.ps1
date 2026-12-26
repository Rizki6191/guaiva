. "$PSScriptRoot\common.ps1"

if (!(Test-Path $StateFile)) { Write-Host 'Tidak ada contoh yang perlu dihapus.'; exit }
$state = Get-Content $StateFile -Raw | ConvertFrom-Json

$existing = Api 'tasks'
foreach ($task in $existing) {
    if ($Tasks -contains $task.name) { Api 'tasks/action' 'Post' @{ name = $task.name; action = 'delete' } | Out-Null }
}

$forwards = Api 'forwards'
foreach ($f in $forwards) {
    if ($f.listen -eq $state.port -and $f.distro -eq $state.distro -and $f.target -eq 3000) {
        Api 'forwards' 'Delete' @{ listen = $f.listen } | Out-Null
    }
}

wsl.exe -d $state.distro -u root -- pkill -f "[h]ttp.server 3000"
wsl.exe -d $state.distro -u root -- rm -f /tmp/guaiva-contoh.log
Remove-Item "$env:TEMP\guaiva-contoh.log" -ErrorAction SilentlyContinue
Remove-Item $StateFile

Write-Host 'Semua data contoh sudah dihapus.'
