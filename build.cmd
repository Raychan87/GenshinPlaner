@echo off
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0build.ps1"
if errorlevel 1 (echo Bauen fehlgeschlagen. & pause & exit /b 1)
pause