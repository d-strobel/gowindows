@echo off
rem Executed by dockur/windows during the final step of the unattended installation.
rem setup.ps1 and authorized_keys are mounted from ../oem (see compose.yml).
powershell.exe -NoProfile -ExecutionPolicy Bypass -File C:\OEM\setup.ps1
powershell.exe -NoProfile -ExecutionPolicy Bypass -File C:\OEM\ad.ps1
