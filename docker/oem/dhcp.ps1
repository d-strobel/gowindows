# Installs the DHCP role and configures the private network between both test machines
# (see compose.yml), for the acceptance tests of windows/dhcp. win2022sc stays in its workgroup.
# Can be run again.
$ErrorActionPreference = 'Stop'
Start-Transcript -Path 'C:\OEM\setup.log' -Append | Out-Null

$isAd = $env:COMPUTERNAME -eq 'WIN2022AD'
if ($isAd) {
    $ip = '192.168.99.2'
    $peer = '192.168.99.1 win2022sc'
} else {
    $ip = '192.168.99.1'
    $peer = '192.168.99.2 win2022ad.vagrant.local win2022ad'
}

# The failover NIC is identified by its MAC address from compose.yml.
$nic = Get-NetAdapter | Where-Object { $_.MacAddress -like '52-54-00-99-00-*' }
if (-not (Get-NetIPAddress -InterfaceIndex $nic.ifIndex -IPAddress $ip -ErrorAction SilentlyContinue)) {
    New-NetIPAddress -InterfaceIndex $nic.ifIndex -IPAddress $ip -PrefixLength 24 | Out-Null
}
# Keep the private address out of the domain DNS.
Set-DnsClient -InterfaceIndex $nic.ifIndex -RegisterThisConnectionsAddress $false

$hosts = "$env:SystemRoot\System32\drivers\etc\hosts"
if (-not (Select-String -Path $hosts -SimpleMatch -Pattern $peer -Quiet)) {
    Add-Content -Path $hosts -Value "`r`n$peer"
}

# Failover needs TCP 647 and RPC with dynamic ports.
if (-not (Get-NetFirewallRule -Name 'gowindows-failover' -ErrorAction SilentlyContinue)) {
    New-NetFirewallRule -Name 'gowindows-failover' -DisplayName 'gowindows DHCP failover' `
        -Direction Inbound -RemoteAddress 192.168.99.0/24 -Action Allow | Out-Null
}

Install-WindowsFeature -Name DHCP -IncludeManagementTools | Out-Null

# ad.ps1 sets up the clock of the domain controller.
if ($isAd) { return }

# Failover partners may differ by one minute at most. Same clock fix as in ad.ps1, afterwards
# the domain controller is the time source.
if ((Get-TimeZone).Id -ne 'UTC') {
    $utc = Get-Date
    Set-TimeZone -Id 'UTC'
    Set-Date -Date $utc | Out-Null
}
Set-Service -Name w32time -StartupType Automatic
Start-Service -Name w32time
w32tm.exe /config /manualpeerlist:"192.168.99.2,0x8" /syncfromflags:manual /update | Out-Null

Add-DhcpServerSecurityGroup
Restart-Service -Name DHCPServer
