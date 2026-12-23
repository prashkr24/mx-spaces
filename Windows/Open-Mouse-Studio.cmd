@echo off
setlocal
for %%B in ("%ProgramFiles%\Google\Chrome\Application\chrome.exe" "%ProgramFiles(x86)%\Google\Chrome\Application\chrome.exe" "%LOCALAPPDATA%\Google\Chrome\Application\chrome.exe" "%ProgramFiles(x86)%\Microsoft\Edge\Application\msedge.exe" "%ProgramFiles%\Microsoft\Edge\Application\msedge.exe") do (
 if exist "%%~B" (
  start "" "%%~B" "%~dp0MX.html"
  exit /b 0
 )
)
echo Open MX.html with desktop Chrome or Edge.
pause
