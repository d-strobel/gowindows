# Authentication

## SSH with Kerberos

Set `Kerberos` to authenticate with gssapi-with-mic. The server needs
`GSSAPIAuthentication yes` in `sshd_config` (Windows Server 2022 or later).

```go
sshConfig := &ssh.Config{
	Host:     "winsrv.example.com", // FQDN, or set Kerberos.SPN
	Username: "admin@example.com",  // login name of the server
	Password: "secret",             // only sent to the KDC
	Kerberos: &kerberos.Config{
		KDCs:     []string{"dc01.example.com"},
		Realm:    "EXAMPLE.COM",
		Username: "admin", // principal without realm
	},
}
```

Instead of the password a keytab (`Keytab`, `KeytabPath`) or a credential cache
of `kinit` (`CCachePath`, FILE caches only) can be used, instead of `KDCs` a
krb5.conf (`Krb5Conf`, `Krb5ConfPath`). See the documentation of `kerberos.Config`.

## WinRM

### Kerberos

Set `Kerberos` to authenticate with Kerberos. Over HTTP (the default, port 5985)
the messages are encrypted with Kerberos, so `AllowUnencrypted` can stay disabled
on the server. This needs AES encryption types, RC4 is not supported.

Over HTTPS the server setting `CbtHardeningLevel` must not be `Strict`, channel
binding is not supported.

```go
winrmConfig := &winrm.Config{
	Host:     "winsrv.example.com", // FQDN, or set Kerberos.SPN
	Username: "admin",              // principal without realm
	Password: "secret",             // only sent to the KDC
	Kerberos: &kerberos.Config{
		KDCs:  []string{"dc01.example.com"},
		Realm: "EXAMPLE.COM",
	},
}
```

The keytab, credential cache and krb5.conf options are the same as for SSH.

### Other methods

NTLM (`UseNTLM`) and client certificates (`ClientCert`, `ClientKey`) are also
supported, see the documentation of `winrm.Config`.

> **Warning:** Basic (the default) and NTLM over HTTP are rejected unless
> `AllowUnencrypted` is set, because the commands and their output are not
> encrypted and Basic sends the credentials in clear text. Set `UseTLS` or
> `Kerberos` in production.
