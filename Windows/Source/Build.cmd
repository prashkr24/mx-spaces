@echo off
setlocal
cd /d "%~dp0"
where go >nul 2>nul || (echo Requires Go 1.23 or newer on the build computer. & pause & exit /b 1)
set CGO_ENABLED=0
set GOPROXY=off
set GOTOOLCHAIN=local
set GOOS=windows
go test . || (pause & exit /b 1)
for %%A in (amd64 arm64) do (
 set GOARCH=%%A
 go build -trimpath -buildvcs=false -ldflags="-H windowsgui" -o "..\MX Spaces-%%A.exe" . || (pause & exit /b 1)
)
echo Finished building x64 and ARM64.
pause
