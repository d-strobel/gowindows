@echo off
rem Executed by dockur/windows during the final step of the unattended installation.
powershell.exe -NoProfile -ExecutionPolicy Bypass -File C:\OEM\setup.ps1
