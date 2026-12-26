#Requires -RunAsAdministrator
Set-Location $PSScriptRoot
if (!(Test-Path .env)) { "GUAIVA_TOKEN=$([guid]::NewGuid().ToString('N'))" | Set-Content -Encoding ascii .env }
Stop-ScheduledTask -TaskName guaiva-agent -ErrorAction SilentlyContinue
Get-Process guaiva -ErrorAction SilentlyContinue | Stop-Process -Force
docker compose up -d --build
if ($LASTEXITCODE) { exit 1 }
Start-Sleep 3
$action = New-ScheduledTaskAction -Execute "$PSScriptRoot\bin\guaiva.exe" -Argument agent
$trigger = New-ScheduledTaskTrigger -AtLogOn -User "$env:USERDOMAIN\$env:USERNAME"
$principal = New-ScheduledTaskPrincipal -UserId "$env:USERDOMAIN\$env:USERNAME" -RunLevel Highest -LogonType Interactive
$settings = New-ScheduledTaskSettingsSet -ExecutionTimeLimit 0 -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries
Register-ScheduledTask -TaskName guaiva-agent -Action $action -Trigger $trigger -Principal $principal -Settings $settings -Force | Out-Null
Start-ScheduledTask -TaskName guaiva-agent
Start-Process http://localhost:8088
