Set-Location $PSScriptRoot
$env:PATH += ";C:\Program Files\Go\bin;$env:USERPROFILE\go\bin"
$env:GOOS = 'windows'; $env:GOARCH = 'amd64'; $env:CGO_ENABLED = '0'

Write-Host "Starte Build ..."
Write-Host "Hinweis: Go liest alle Dateien aus app\ ein. Auf langsamen Laufwerken dauert das."

$sw = [Diagnostics.Stopwatch]::StartNew()
$goArgs = @('build', '-v', '-buildvcs=false', '-trimpath',
            '-ldflags="-s -w -H windowsgui"', '-o', 'bin\GenshinPlaner.exe', '.')
$p = Start-Process go -ArgumentList $goArgs -NoNewWindow -PassThru
$null = $p.Handle   # damit ExitCode zuverlaessig gelesen werden kann

while (-not $p.HasExited) {
    Start-Sleep -Seconds 5
    Write-Host ("  ... laeuft seit {0:N0} s" -f $sw.Elapsed.TotalSeconds)
}

if ($p.ExitCode -ne 0) { exit 1 }
Write-Host ("Fertig nach {0:N1} s: bin\GenshinPlaner.exe" -f $sw.Elapsed.TotalSeconds)