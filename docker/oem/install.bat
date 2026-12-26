@echo off
rem Executed by dockur/windows during the final step of the unattended installation.
rem Both machines run the same scripts, the domain controller is promoted last (reboots).
powershell.exe -NoProfile -ExecutionPolicy Bypass -File C:\OEM\setup.ps1
powershell.exe -NoProfile -ExecutionPolicy Bypass -File C:\OEM\dhcp.ps1
if /i "%COMPUTERNAME%"=="WIN2022AD" powershell.exe -NoProfile -ExecutionPolicy Bypass -File C:\OEM\ad.ps1
