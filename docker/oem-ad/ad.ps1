# Promotes the machine to the domain controller of a new forest.
# The local test user (USERNAME in compose.yml) becomes a domain user with the same password,
# so it can log in as "VAGRANT\vagrant" afterwards. The machine reboots automatically.
$ErrorActionPreference = 'Stop'

Install-WindowsFeature -Name AD-Domain-Services -IncludeManagementTools | Out-Null
# The DHCP role is only needed for the dhcp acceptance tests.
Install-WindowsFeature -Name DHCP -IncludeManagementTools | Out-Null

# Only used for the Directory Services Restore Mode, must meet the complexity requirements.
$dsrmPassword = ConvertTo-SecureString -String 'Dsrm-Passw0rd!' -AsPlainText -Force

Install-ADDSForest `
    -DomainName 'vagrant.local' `
    -DomainNetbiosName 'VAGRANT' `
    -SafeModeAdministratorPassword $dsrmPassword `
    -InstallDns `
    -Force
