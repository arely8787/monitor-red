# Registra los dominios de monitor-red en este equipo Windows (archivo hosts).
# Requiere PowerShell como administrador. Uso:
#   Start-Process powershell -Verb RunAs -ArgumentList '-NoProfile -ExecutionPolicy Bypass -File "<ruta>\registrar-dominios.ps1"'
param([string]$Ip = '192.168.126.50')

$ErrorActionPreference = 'Stop'
$nombres = 'monitor.red.ar.com', 'monitor.areyrom.com'
$hosts = Join-Path $env:windir 'System32\drivers\etc\hosts'

# Quita entradas anteriores de estos nombres y agrega las nuevas.
$lineas = @(Get-Content -Path $hosts | Where-Object {
    $campos = ($_ -replace '#.*$', '').Trim() -split '\s+'
    -not ($campos.Count -ge 2 -and ($campos[1..($campos.Count - 1)] | Where-Object { $nombres -contains $_ }))
})
$lineas += $nombres | ForEach-Object { "$Ip`t$_`t# monitor-red" }
Set-Content -Path $hosts -Value $lineas -Encoding ascii

ipconfig /flushdns | Out-Null
foreach ($n in $nombres) {
    $r = Resolve-DnsName -Name $n -Type A -ErrorAction SilentlyContinue | Select-Object -First 1
    Write-Host ("{0} -> {1}" -f $n, $r.IPAddress)
}
Write-Host 'Listo. Esta ventana se cierra en 5 segundos.'
Start-Sleep -Seconds 5
