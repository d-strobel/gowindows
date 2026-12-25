# Promotes the machine to the domain controller of a new forest.
# The local test user (USERNAME in compose.yml) becomes a domain user with the same password,
# so it can log in as "VAGRANT\vagrant" afterwards. The machine reboots automatically.
$ErrorActionPreference = 'Stop'

Install-WindowsFeature -Name AD-Domain-Services -IncludeManagementTools | Out-Null
# The DHCP role is only needed for the dhcp acceptance tests.
Install-WindowsFeature -Name DHCP -IncludeManagementTools | Out-Null

# Kerberos allows 5 minutes of clock skew. The virtual hardware clock runs in UTC, but Windows
# reads it as Pacific time, so the current local time is the correct UTC time.
$utc = Get-Date
Set-TimeZone -Id 'UTC'
Set-Date -Date $utc | Out-Null

# Kerberos over SSH (gssapi-with-mic). Takes effect with the reboot below.
$sshdConfig = 'C:\ProgramData\ssh\sshd_config'
(Get-Content $sshdConfig) -replace '^#GSSAPIAuthentication no', 'GSSAPIAuthentication yes' |
    Set-Content -Encoding ascii $sshdConfig

# Refuse unencrypted WinRM messages like a default Windows installation. setup.ps1 allows them,
# the standalone machine keeps that for the tests of basic auth and NTLM over HTTP.
Set-Item -Path WSMan:\localhost\Service\AllowUnencrypted -Value $false

# Only used for the Directory Services Restore Mode, must meet the complexity requirements.
$dsrmPassword = ConvertTo-SecureString -String 'Dsrm-Passw0rd!' -AsPlainText -Force

Install-ADDSForest `
    -DomainName 'vagrant.local' `
    -DomainNetbiosName 'VAGRANT' `
    -SafeModeAdministratorPassword $dsrmPassword `
    -InstallDns `
    -Force
