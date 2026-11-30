# Build on Windows (PowerShell). Needs Go 1.22+.
param([string]$Version = "1.0.0")
New-Item -ItemType Directory -Force dist | Out-Null
$env:GOOS = "windows"; $env:GOARCH = "amd64"
go build -trimpath -ldflags "-s -w -H=windowsgui -X main.version=$Version" -o dist/lumio-tapcat.exe .
Copy-Item LICENSE, README.md dist/
Compress-Archive -Force -Path dist/lumio-tapcat.exe, dist/LICENSE, dist/README.md -DestinationPath "dist/LumioTapCat-$Version-windows-x64.zip"
Write-Host "built dist/LumioTapCat-$Version-windows-x64.zip"
