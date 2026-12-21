@echo off
rem Baut bin\GenshinPlaner.exe ohne VS Code. Braucht Go (https://go.dev/dl/).
cd /d "%~dp0"
set "PATH=%PATH%;C:\Program Files\Go\bin;%USERPROFILE%\go\bin"
set GOOS=windows
set GOARCH=amd64
set CGO_ENABLED=0
go build -buildvcs=false -trimpath -ldflags="-s -w -H windowsgui" -o bin\GenshinPlaner.exe . || (echo Bauen fehlgeschlagen. & pause & exit /b 1)
echo Fertig: bin\GenshinPlaner.exe
pause
