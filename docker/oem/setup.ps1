# Configures the test machine for the gowindows acceptance tests:
# OpenSSH server with key auth, and WinRM over HTTP and HTTPS with basic auth.
$ErrorActionPreference = 'Stop'

# Allow remote admin access for local accounts other than the built-in Administrator (UAC token filtering).
New-ItemProperty -Force -Path 'HKLM:\SOFTWARE\Microsoft\Windows\CurrentVersion\Policies\System' `
    -Name LocalAccountTokenFilterPolicy -PropertyType DWord -Value 1 | Out-Null

# --- OpenSSH ---
Add-WindowsCapability -Online -Name OpenSSH.Server~~~~0.0.1.0 | Out-Null
Set-Service -Name sshd -StartupType Automatic
Start-Service sshd

$keys = 'C:\ProgramData\ssh\administrators_authorized_keys'
Copy-Item -Force -Path 'C:\OEM\authorized_keys' -Destination $keys
icacls.exe $keys /inheritance:r /grant Administrators:F /grant SYSTEM:F | Out-Null

if (-not (Get-NetFirewallRule -Name 'OpenSSH-Server-In-TCP' -ErrorAction SilentlyContinue)) {
    New-NetFirewallRule -Name 'OpenSSH-Server-In-TCP' -DisplayName 'OpenSSH Server (sshd)' `
        -Direction Inbound -Protocol TCP -LocalPort 22 -Action Allow | Out-Null
}

# --- WinRM ---
Set-NetConnectionProfile -NetworkCategory Private
Enable-PSRemoting -Force -SkipNetworkProfileCheck
Set-Item -Path WSMan:\localhost\Service\Auth\Basic -Value $true
Set-Item -Path WSMan:\localhost\Service\AllowUnencrypted -Value $true

$cert = New-SelfSignedCertificate -DnsName $env:COMPUTERNAME -CertStoreLocation Cert:\LocalMachine\My
New-Item -Path WSMan:\localhost\Listener -Transport HTTPS -Address * -CertificateThumbPrint $cert.Thumbprint -Force | Out-Null

New-NetFirewallRule -Name 'WinRM-HTTP-In-TCP-Any' -DisplayName 'WinRM HTTP' `
    -Direction Inbound -Protocol TCP -LocalPort 5985 -Action Allow | Out-Null
New-NetFirewallRule -Name 'WinRM-HTTPS-In-TCP-Any' -DisplayName 'WinRM HTTPS' `
    -Direction Inbound -Protocol TCP -LocalPort 5986 -Action Allow | Out-Null

Restart-Service WinRM
