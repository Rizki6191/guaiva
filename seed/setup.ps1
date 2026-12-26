param([string]$Distro, [int]$WindowsPort = 8080)
. "$PSScriptRoot\common.ps1"

if (Test-Path $StateFile) { throw 'Contoh sudah terpasang. Jalankan cleanup.ps1 dulu.' }

$all = Api 'distros'
if (!$Distro) { $Distro = ($all | Sort-Object default -Descending | Select-Object -First 1).name }
if (!$Distro) { throw 'Tidak ada distro WSL.' }

wsl.exe -d $Distro -- sh -c "command -v python3 >/dev/null"
if ($LASTEXITCODE) { throw "python3 belum ada di $Distro. Jalankan di distro: sudo apt install python3" }

$ports = Api 'ports'
if ($ports | Where-Object { $_.port -eq 3000 }) { throw 'Port 3000 sedang dipakai.' }

@{ distro = $Distro; port = $WindowsPort } | ConvertTo-Json | Set-Content -Encoding ascii $StateFile

Start-Process wsl.exe -WindowStyle Hidden -ArgumentList "-d $Distro --cd `"$PSScriptRoot\web`" -- python3 -m http.server 3000 --bind 0.0.0.0"
Start-Sleep 3

Api 'forwards' 'Post' @{ distro = $Distro; listen = $WindowsPort; target = 3000; startup = $false } | Out-Null

$items = @(
    @{ name = $Tasks[0]; cron = '*/5 * * * *'; distro = $Distro; command = 'date >> /tmp/guaiva-contoh.log'; admin = $false }
    @{ name = $Tasks[1]; cron = '0 8 * * 1-5'; distro = $Distro; command = 'echo selamat pagi >> /tmp/guaiva-contoh.log'; admin = $false }
    @{ name = $Tasks[2]; cron = '30 12 * * *'; distro = ''; command = 'echo guaiva >> %TEMP%\guaiva-contoh.log'; admin = $false }
)
foreach ($item in $items) { Api 'tasks' 'Post' $item | Out-Null }
Api 'tasks/action' 'Post' @{ name = $Tasks[2]; action = 'disable' } | Out-Null
Api 'tasks/action' 'Post' @{ name = $Tasks[0]; action = 'run' } | Out-Null

Write-Host "Selesai. Web contoh: http://localhost:3000 dan http://localhost:$WindowsPort"
