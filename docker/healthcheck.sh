#!/usr/bin/env bash
# Healthcheck for the dockur/windows test machines, runs inside the container.
#
# Checks on protocol level, not only for open ports: the container accepts connections on the
# forwarded ports even while Windows is still installing or a service is down.
#
# Usage: healthcheck.sh [ad]
#   default: SSH, WinRM HTTP and WinRM HTTPS
#   ad:      additionally LDAP, which answers only after the promotion to a domain controller
set -uo pipefail

# dockur forwards the guest ports on the container's own address (NAT and user-mode networking).
ip=$(ip -4 -o addr show scope global | awk '{ split($4, a, "/"); print a[1]; exit }')

fail() {
  echo "unhealthy: $*"
  exit 1
}

# SSH: the server must send its banner.
banner=$(timeout 5 bash -c "exec 3<>/dev/tcp/$ip/22 && head -c 4 <&3" 2>/dev/null)
[[ "$banner" == "SSH-" ]] || fail "ssh"

# WinRM: any HTTP response (usually 401 without credentials), "000" means no response.
code=$(curl -s -o /dev/null -m 5 -w '%{http_code}' -X POST "http://$ip:5985/wsman")
[[ "$code" != "000" ]] || fail "winrm http"

code=$(curl -sk -o /dev/null -m 5 -w '%{http_code}' -X POST "https://$ip:5986/wsman")
[[ "$code" != "000" ]] || fail "winrm https"

if [[ "${1:-}" == "ad" ]]; then
  # Anonymous rootDSE query, works without credentials.
  curl -s -m 5 "ldap://$ip:389/?defaultNamingContext?base" | grep -qi "DC=vagrant,DC=local" || fail "ldap"
fi

echo "healthy"
