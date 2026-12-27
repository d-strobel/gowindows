# Testing

## Unit tests

Run unit tests:

```bash
make test
```

## Acceptance test

The test machines run with [dockur/windows](https://github.com/dockur/windows),
see [`docker/compose.yml`](../docker/compose.yml):

- `win2022sc`: Windows Server 2022 Core
- `win2022ad`: Windows Server 2022 Core as domain controller of `vagrant.local`

`win2022sc` accepts unencrypted WinRM messages (`AllowUnencrypted=true`), `win2022ad` keeps the
Windows default `false`. Over HTTP, `win2022ad` therefore only works with Kerberos.
If your `win2022ad` machine was installed before, run this once on it or recreate it:

```powershell
Set-Item -Path WSMan:\localhost\Service\AllowUnencrypted -Value $false
```

A second network card connects both machines (`192.168.99.0/24`), it is used by the DHCP failover
test. [`docker/oem/dhcp.ps1`](../docker/oem/dhcp.ps1) configures it during the
installation and installs the DHCP role on `win2022sc`, which stays in its workgroup.
If your machines were installed before, recreate them with `make docker-up` and run the script
once on both, or remove them with `make docker-down` first.

Prerequisites:

- Docker or Podman on a Linux host with KVM (`/dev/kvm`)

Start the machines. The first start downloads and installs Windows, follow the
progress at http://127.0.0.1:8006 and http://127.0.0.1:8007:

```bash
make docker-up                          # Docker
make docker-up COMPOSE="podman compose" # Podman
```

The keys and certificates in `connection/*/fixtures` are throwaway test
credentials for these machines. Never use them anywhere else.

Wait until both containers are `healthy` (`podman ps` or `docker ps`) before running the tests.
If one stays `starting` or `unhealthy` after the installation has finished, the failed check is shown by
`podman inspect --format '{{json .State.Health}}' gowindows-win2022sc`, and the output of the
setup scripts is in `C:\OEM\setup.log` on the machine.

Run acceptance tests (connection settings are read from `docker/test.env`):

```bash
make testacc
```

When running inside a dev container, the machines are not reachable on
`127.0.0.1`. Create a `.env` file, which is used instead of `docker/test.env`:

```bash
sed 's/=127.0.0.1/=host.containers.internal/' docker/test.env > .env
```

Remove the machines including their disks:

```bash
make docker-down
```
