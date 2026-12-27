# Changelog

## [2.0.0](https://github.com/d-strobel/gowindows/compare/v1.4.0...v2.0.0) (2026-12-27)


### ⚠ BREAKING CHANGES

* **winrm:** winrm.NewConnection returns an error for Basic and NTLM over HTTP. Set UseTLS or Kerberos, or opt in with AllowUnencrypted.
* accounts, dns and dhcp no longer export NewClientWithParser, use NewClient.
* **accounts:** accounts.UserUpdate returns (User, error) and accounts.GroupUpdate returns (Group, error).
* Client.Dns and Client.Dhcp are renamed to Client.DNS and Client.DHCP, dns.RecordCName* to dns.RecordCNAME* and its CName field to CNAME.
* **dns:** an unset TimeToLive no longer resets the TTL to 24h.
* **dhcp:** optional ScopeV4UpdateParams fields are pointers, unset fields are left unchanged.
* **accounts:** Description is a pointer, an unset value no longer clears it.
* **accounts:** it no longer creates a user that never expires.
* **accounts:** optional UserUpdateParams fields are pointers, unset fields are left unchanged. Use AccountNeverExpires to remove the expiration date. A past AccountExpires is rejected.
* import paths need the /v2 suffix.
* the parsing package is no longer importable.
* dhcp results use netip.Addr, []netip.Addr and time.Duration. accounts.User uses time.Time. The SID fields are strings and the accounts.SID type is removed.
* **dns:** Zone.NotifyServers, Zone.SecondaryServers and Zone.AllowedDcForNsRecordsAutoCreation are []netip.Addr instead of string.

### Features

* **accounts:** only update the set fields in UserUpdate ([d303669](https://github.com/d-strobel/gowindows/commit/d3036694a974796280fa1fa1d73ed8a9648ff2a4))
* **accounts:** require an explicit Description in GroupUpdate ([68b470c](https://github.com/d-strobel/gowindows/commit/68b470c6fd47761f12fa31aadd3b3da660d4ce49))
* **accounts:** return the updated object from UserUpdate and GroupUpdate ([0e1aaa1](https://github.com/d-strobel/gowindows/commit/0e1aaa1369471a6534c856fc69fdfcab315d4f35))
* add dhcp exclusion range ipv4 functions ([2ec5ff1](https://github.com/d-strobel/gowindows/commit/2ec5ff115ab750d2f3642b97b696c9cfd9cfee2d))
* add dhcp failover ipv4 read function ([e7979c5](https://github.com/d-strobel/gowindows/commit/e7979c5e19060e624841044d6ab8a2ea5d5442ac))
* add dhcp ipv4 failover create function ([ecff802](https://github.com/d-strobel/gowindows/commit/ecff8020cc91134c965e6ee2cdcc104a35bb1392))
* add helper function to handle cim IP Addresses ([54da90d](https://github.com/d-strobel/gowindows/commit/54da90d024cbd47aa6d2bb1b7565c39987fa987c))
* change CimIpAddress type ([067f004](https://github.com/d-strobel/gowindows/commit/067f004b1de87f08f5d215d0f1a775160476397e))
* **connection:** add MaxConcurrentCommands limit to SSH and WinRM ([07ce33e](https://github.com/d-strobel/gowindows/commit/07ce33e0805bd321c6054e72770feded684652db))
* **connection:** add OnCommand hook to SSH and WinRM ([5619bd9](https://github.com/d-strobel/gowindows/commit/5619bd94a8be9562fb850d3a4fc6563a166abed0))
* **dhcp:** add FailoverV4Update and FailoverV4Delete ([fa910b2](https://github.com/d-strobel/gowindows/commit/fa910b2c88d50484389ca0dbb2e1985bf0ea85fb))
* **dhcp:** only update the set fields in ScopeV4Update ([aa8338e](https://github.com/d-strobel/gowindows/commit/aa8338e094f3a84eeab2a5b7b3289bac007637ac))
* limit concurrent commands to 10 by default ([8d24285](https://github.com/d-strobel/gowindows/commit/8d24285136bd7acb93c573c12d6e6f706d6256df))
* **ssh:** add HostKey/HostKeyFingerprint pinning and KeepAliveInterval, document no reconnect ([8670416](https://github.com/d-strobel/gowindows/commit/8670416f699ea916b6c9c8f077bb6a7f39ce5a16))
* **ssh:** support Kerberos authentication ([5cdb460](https://github.com/d-strobel/gowindows/commit/5cdb460123de43591db59c204723697e95d9e52b))
* **ssh:** support passphrase protected private keys ([259ec36](https://github.com/d-strobel/gowindows/commit/259ec36ac3d516108ab4aa2d5ca0ec4f5f39c564))
* **winerror:** add IsTransient to classify retryable connection and WinRM errors ([92da263](https://github.com/d-strobel/gowindows/commit/92da26378525eedaddbe261f858d9c5dcbbee6e4))
* **winerror:** classify PowerShell errors, add ErrNotFound and ErrAlreadyExists ([15b8f16](https://github.com/d-strobel/gowindows/commit/15b8f16df33f2d8341254ebf6e51eb3ceef5059b))
* **winrm:** add CACert, client certificate and NTLM authentication, document Config ([0986997](https://github.com/d-strobel/gowindows/commit/09869972744c333fc556358eccfbc07d3b620200))
* **winrm:** reject Basic and NTLM over HTTP without AllowUnencrypted ([e91211b](https://github.com/d-strobel/gowindows/commit/e91211bf37de6ad5f4c55363dba63c17e718c479))
* **winrm:** support Kerberos authentication over HTTPS ([b926a28](https://github.com/d-strobel/gowindows/commit/b926a285a52c130b2dcf24a1c530026e670817df))
* **winrm:** support Kerberos message encryption over HTTP ([93c205d](https://github.com/d-strobel/gowindows/commit/93c205d2ca2c88ebc470c7261c185a6cc34f52de))


### Bug Fixes

* **accounts:** pass AccountExpires as UTC to avoid a timezone shift ([69a3dfc](https://github.com/d-strobel/gowindows/commit/69a3dfc7ae260e339188590ef7511c5bd31572c6))
* **accounts:** read a cleared group description as empty ([ea3d75b](https://github.com/d-strobel/gowindows/commit/ea3d75bbea34998127d76337fd72dbf6398340cc))
* **accounts:** reject a past AccountExpires in UserCreate ([6238b02](https://github.com/d-strobel/gowindows/commit/6238b02ced79919006dd1be703aef7516cdc6d2f))
* **accounts:** reject wildcards in user, group and member reads ([2604eb2](https://github.com/d-strobel/gowindows/commit/2604eb2b5b1523f5ec672d482b458d4d1bbf5da2))
* always serialize list results as JSON arrays ([b9c51ef](https://github.com/d-strobel/gowindows/commit/b9c51ef76afdb0d38cda9d6a76f322973f52c5b1))
* **connection:** copy Config in NewConnection instead of mutating the caller's, reject nil ([cb5ba09](https://github.com/d-strobel/gowindows/commit/cb5ba09bb5e9cbc13d5a8232fe6bb8531623956b))
* dhcp ipv4 failover create parameter assertion ([d6ca30b](https://github.com/d-strobel/gowindows/commit/d6ca30b3d431435a665d8b6e2c8a311406a3d217))
* **dhcp:** return an error if ScopeV4Update has nothing to update ([0447ae7](https://github.com/d-strobel/gowindows/commit/0447ae7c4db6da9da2e07b3043b79371e2736b2c))
* **dhcp:** return the created failover and redact the shared secret ([c83f6b9](https://github.com/d-strobel/gowindows/commit/c83f6b9589cc3f1f7f002c923e99f70998d943a7))
* **dns:** keep the TTL if it is not set in CNAME and PTR updates ([f214371](https://github.com/d-strobel/gowindows/commit/f21437184e35436d332f768ef77130a0a79a38e9))
* **dns:** match ErrAlreadyExists when creating an existing record ([5005235](https://github.com/d-strobel/gowindows/commit/50052351baf35e65c2f4cd95f5de450c0ba18143))
* **dns:** return an error instead of panicking on empty A/AAAA record output ([c4f8279](https://github.com/d-strobel/gowindows/commit/c4f82791f7ac3c3646d99dcf6d72020720698aad))
* **dns:** return clear errors for multiple PTR records and refuse to create them ([0de9022](https://github.com/d-strobel/gowindows/commit/0de90228cae41864242010531ee805eef7a209fb))
* **dns:** return zone server lists as []netip.Addr ([86360da](https://github.com/d-strobel/gowindows/commit/86360da64a91086b0b418f3c84774f5328318109))
* **dns:** use winerror.Errorf instead of fmt.Errorf with command as format ([5c42776](https://github.com/d-strobel/gowindows/commit/5c42776967f3bd4727f67914993c23ed92bf8feb))
* escape user input in PowerShell commands to prevent injection ([5620c72](https://github.com/d-strobel/gowindows/commit/5620c729fcdab19689da5117b3662061b084d460))
* **krb5:** do not panic on a short AP-REP cipher text ([7c7e613](https://github.com/d-strobel/gowindows/commit/7c7e613e72db5d8d45c66ecd738a47f4c2fd86ec))
* **parsing:** parse dates on 32-bit platforms ([0a66523](https://github.com/d-strobel/gowindows/commit/0a665232bebc86a274c29f8b24f18d8f3d62efb9))
* **pwsh:** return plain stderr as the error text ([63433c0](https://github.com/d-strobel/gowindows/commit/63433c0fe68ff1bfc075403d5e2cc1960766a973))
* redact passwords from WinError command and message ([3848551](https://github.com/d-strobel/gowindows/commit/3848551e699a0112171728cc6aa14ddba95cb9c0))
* saturate long durations and reject invalid scope ranges, timeouts and ports ([4d08ff2](https://github.com/d-strobel/gowindows/commit/4d08ff2f89f6e8f5dad40469519a1c85a579443b))
* **ssh:** handle IPv6 hosts, handshake timeout and unanswered keepalives ([d51bf51](https://github.com/d-strobel/gowindows/commit/d51bf51c3448636e85ec3598cd5e8a36995c7799))
* **ssh:** resolve known_hosts lazily via os.UserHomeDir, add dial timeout ([331130f](https://github.com/d-strobel/gowindows/commit/331130f13c44a903a9f99f314bc8e148103276d6))
* **ssh:** retry sessions rejected by the server ([1688a1b](https://github.com/d-strobel/gowindows/commit/1688a1b4d86ad44abe0ada960f605fb1169df6b6))
* **ssh:** rewrite Run to avoid races and goroutine leaks, expose exit code ([bea4a39](https://github.com/d-strobel/gowindows/commit/bea4a39f88947e9cda4eb1a51a081d4b4ded96e0))
* stop on first PowerShell error, fail on non-zero exit code, ignore non-error CLIXML records ([651efd8](https://github.com/d-strobel/gowindows/commit/651efd82d05f611608ec9009de0d73e47504cbb5))
* **winrm:** handle IPv6 hosts and close idle connections ([98e29a8](https://github.com/d-strobel/gowindows/commit/98e29a8553af6767f4cf3f7f4c079108bbd44092))
* **winrm:** limit the response size of the own transports ([cb00c52](https://github.com/d-strobel/gowindows/commit/cb00c52950229d15f4fa3fefb5aed2caffa6376a))
* **winrm:** report oversized responses despite read errors ([f3c3fca](https://github.com/d-strobel/gowindows/commit/f3c3fcab80861a64770c0471c90c1c916630af1c))
* **winrm:** use one NTLM transport per concurrent request ([ccc53e4](https://github.com/d-strobel/gowindows/commit/ccc53e4bc0794f272f0415ec0a64a0ec77f2611e))
* wrap errors with %w so errors.Is/As work through the chain ([431e1d4](https://github.com/d-strobel/gowindows/commit/431e1d4c8ae85927659d0160026b85d180a4667f))


### Code Refactoring

* move parsing to internal/parsing ([f22863f](https://github.com/d-strobel/gowindows/commit/f22863f92f2bf2f7e8dd5a51300ea505768199b2))
* remove NewClientWithParser ([05a6f0b](https://github.com/d-strobel/gowindows/commit/05a6f0b9f287f576f85cd983c5967286a4fea4f9))
* use Go initialisms for DNS, DHCP, CNAME and CLIXML ([d92b9e3](https://github.com/d-strobel/gowindows/commit/d92b9e3b780e2454861cf58a93defee30fb70391))
* use only standard types in dhcp and accounts results ([513a8b3](https://github.com/d-strobel/gowindows/commit/513a8b380cb97ed36b99f5d149607f22feba7345))


### Build System

* change module path to github.com/d-strobel/gowindows/v2 ([4e01ea7](https://github.com/d-strobel/gowindows/commit/4e01ea746d87d2ece1344bf885b75fb8a9adfefc))

## [1.4.0](https://github.com/d-strobel/gowindows/compare/v1.3.0...v1.4.0) (2024-12-17)


### Features

* add dhcp client to gowindows client ([524fc19](https://github.com/d-strobel/gowindows/commit/524fc1950ff661b6b7868a59366cadb2b7ebb744))
* add dhcp package for windows dhcp server functions ([b8f1969](https://github.com/d-strobel/gowindows/commit/b8f196901ee3f9b8e2f48c860ca28b44f1610736))
* add dhcp scope read function ([444f7a7](https://github.com/d-strobel/gowindows/commit/444f7a757d181eb75415835363cf0287312fb26a))
* add dhcp ScopeV4Create function ([6df96ca](https://github.com/d-strobel/gowindows/commit/6df96ca444e4f7d8d1c35b552e117c3f9c1896c9))
* add dhcp ScopeV4Delete function ([79c5416](https://github.com/d-strobel/gowindows/commit/79c5416cf8773beb9a56fb72d054095b0234c10e))
* add dhcp ScopeV4Update function ([af522ae](https://github.com/d-strobel/gowindows/commit/af522ae0a74f4c5a9702f774466dd8ccf9ecaa60))
* add helper function for powershell timespans ([db2170e](https://github.com/d-strobel/gowindows/commit/db2170e5f63cd6457cdadb92f070ddd74ff30fa2))
* add ScopeId field to ScopeV4 object ([64ae60e](https://github.com/d-strobel/gowindows/commit/64ae60e922e5d514ed9b3718a842a86d1de92082))
* implement netip package for typed ip address handling ([ce9a05c](https://github.com/d-strobel/gowindows/commit/ce9a05cc5b85eed874ad4774772f8953acda1785))

## [1.3.0](https://github.com/d-strobel/gowindows/compare/v1.2.0...v1.3.0) (2024-12-12)


### Features

* implement UnmarshalJSON for CimTimeDuration ([8df10d5](https://github.com/d-strobel/gowindows/commit/8df10d5659264908b3d94e278f63cb0af0b398bd))

## [1.2.0](https://github.com/d-strobel/gowindows/compare/v1.1.0...v1.2.0) (2024-12-08)


### Features

* add dns server AAAA-Record functions ([584fa32](https://github.com/d-strobel/gowindows/commit/584fa323066786b3109708ea15bde2a30286d53f))
* add dns server functions for read and list dns zones ([f757fc9](https://github.com/d-strobel/gowindows/commit/f757fc9cb700bd2e7959394517d546090caf2c3b))
* add dnsserver A-Record functions ([c154dea](https://github.com/d-strobel/gowindows/commit/c154dea8f8b3704adb627ac1242bbfcc152541dc))
* add dnsserver CName-Record functions ([ffb7267](https://github.com/d-strobel/gowindows/commit/ffb72671af5d6e654e86bc0b7b59f9deaca57b39))
* add dnsserver PTR-Record functions ([8f55816](https://github.com/d-strobel/gowindows/commit/8f558162aabc52e7e230f627716d30a0b2993c61))
* add error handling to parsing json key-value strings ([a4059a7](https://github.com/d-strobel/gowindows/commit/a4059a7ad8ca681286a782e81ec01c7d2179153f))
* implement parsing helper function for json key-value strings ([93da78d](https://github.com/d-strobel/gowindows/commit/93da78dae2104859171546940be7a1e99fca7686))


### Bug Fixes

* cimclass unmarshaljson does not handle array ([6962ec6](https://github.com/d-strobel/gowindows/commit/6962ec6d7d13463083098036893727417d072df4))

## [1.1.0](https://github.com/d-strobel/gowindows/compare/v1.0.1...v1.1.0) (2024-05-11)


### Features

* add winerror package to handle custom errors ([8cb6171](https://github.com/d-strobel/gowindows/commit/8cb617194d0c50f2d89107d97daf475f7e0834a9))
* integrated custom winerror into local accounts package ([849f4c2](https://github.com/d-strobel/gowindows/commit/849f4c27a05b3c4a411afabe243c9ba43a3fee8f))

## [1.0.1](https://github.com/d-strobel/gowindows/compare/v1.0.0...v1.0.1) (2024-05-06)


### Bug Fixes

* dotnettime does not embed the time.Time methods ([32bcba0](https://github.com/d-strobel/gowindows/commit/32bcba09903d79c722d269a9566513525b66449a))

## 1.0.0 (2024-05-06)


### Features

* Add Close function on top client level ([f319b46](https://github.com/d-strobel/gowindows/commit/f319b4605eaa936922761e036fc6062408fbf7cc))
* add context to ssh execution ([645caab](https://github.com/d-strobel/gowindows/commit/645caabc4fc728ebfede9df16e7ed6739d63a9b0))
* add custom error type for parser ([4798e03](https://github.com/d-strobel/gowindows/commit/4798e034be709c90f562e64c93b971ab13a6ce24))
* add custom errors to windows functions ([5620368](https://github.com/d-strobel/gowindows/commit/56203686d9b6b8035ed002d55c3b675db9e6c3ab))
* add errorhandling to run function ([f7f443e](https://github.com/d-strobel/gowindows/commit/f7f443eda46fef926cc40d49f1c696e80779ef04))
* add function to encode powershell commands into powershell.exe commands ([d89a644](https://github.com/d-strobel/gowindows/commit/d89a644c9c07f49cc6cd61df5696ce23a489737f))
* add interface for connection configuration ([8d969a2](https://github.com/d-strobel/gowindows/commit/8d969a2b172cbdb4deffaa518cd998bcea2500b0))
* add json unmarshal for WinTime ([15e5fad](https://github.com/d-strobel/gowindows/commit/15e5fade06a3a37088c6885d9f1b0a31261025ff))
* add kerberos auth to winrm ([e4fde80](https://github.com/d-strobel/gowindows/commit/e4fde80dda2defa52fac5cfd0af8950e252d21d9))
* add local group member functions ([5d352cc](https://github.com/d-strobel/gowindows/commit/5d352cca7acba2b178f5e33bf69e67abe8794f3a))
* add local user create ([e7f2ef0](https://github.com/d-strobel/gowindows/commit/e7f2ef0979b4694b8935359ac0c89781cdfe3f16))
* add local user delete ([a955dc5](https://github.com/d-strobel/gowindows/commit/a955dc50cae49c433130cf2ee3e30b627b7e6bd1))
* add local user list function ([93f3ec0](https://github.com/d-strobel/gowindows/commit/93f3ec0ca18d6d93f4bb468aefd688e07810cc0d))
* add local user read ([a46c12a](https://github.com/d-strobel/gowindows/commit/a46c12abbe0b6c6524ae9f3f1d100abd7f8e89e2))
* add local user update function ([28524f6](https://github.com/d-strobel/gowindows/commit/28524f6ac83f70d0318fb1b3b2e8c8b24e785913))
* add local-GroupCreate function ([99ff835](https://github.com/d-strobel/gowindows/commit/99ff835af117d54bbc48b404c5cfd3cdacd951e2))
* add local-GroupDelete function ([7689f2f](https://github.com/d-strobel/gowindows/commit/7689f2facf4e51f282bf0ca54ca558fb31e6a929))
* add local-GroupList function ([8ae09ff](https://github.com/d-strobel/gowindows/commit/8ae09ff60b2df523d6dc2c218919d4e3b6146fb6))
* add local-GroupUpdate function ([864a46b](https://github.com/d-strobel/gowindows/commit/864a46b9029c663b11221275480ec72beabdd8c5))
* add parser package for inputs and outputs ([526bf85](https://github.com/d-strobel/gowindows/commit/526bf85eb763ab3531db59f36e90c06c4ec9eee4))
* add private key authentication method ([145586c](https://github.com/d-strobel/gowindows/commit/145586c7457615345e6267f0235f9b56c1cc21f0))
* add ssh host key callback check ([f085555](https://github.com/d-strobel/gowindows/commit/f0855553a155e5e0ee5ca0f9789147b3d39aa03e))
* Add winrm client ([445321a](https://github.com/d-strobel/gowindows/commit/445321ab4f6ff2126ebeaee81dd52b90dd989b31))
* better error message for ssh authentication ([86ba0f5](https://github.com/d-strobel/gowindows/commit/86ba0f5ce7527ad1cb180a277fee465395109fa1))
* change config and connection behaviour ([3443178](https://github.com/d-strobel/gowindows/commit/344317818d49a6a215923ac6fd3d0bb9b70d815f))
* change config methods to private ([8dbd7c1](https://github.com/d-strobel/gowindows/commit/8dbd7c129b2123cc6b51f8c7a1c1793aad159481))
* change defaults method signature ([300626f](https://github.com/d-strobel/gowindows/commit/300626fedc837eee56ae423dcc0893a839e6bc69))
* change function return values ([8f2b39f](https://github.com/d-strobel/gowindows/commit/8f2b39f68d92c60ee7e9cc666825c8f8cda27959))
* Change package name and refactor ([04a6f86](https://github.com/d-strobel/gowindows/commit/04a6f86462ce350fd5ed66d15294f3995504fa70))
* change the config and connection interface ([0e0c17b](https://github.com/d-strobel/gowindows/commit/0e0c17b4c75b8a3b77bea6bf7082297e20f5ab66))
* change WinRMInsecure default value ([5815b4d](https://github.com/d-strobel/gowindows/commit/5815b4d54a6b0e20217553cf41aa782d00f48aba))
* compress json output ([4261f6b](https://github.com/d-strobel/gowindows/commit/4261f6bd6ab2cc8d128e648bd369810205407ed6))
* compress json output ([8515df8](https://github.com/d-strobel/gowindows/commit/8515df8cc34b8d5747eff82602d84997a72f755c))
* delete image ([7863b19](https://github.com/d-strobel/gowindows/commit/7863b190c93834b4733ef69e2fd42e3a441e4723))
* enhanced output for powershell errors ([396c8c5](https://github.com/d-strobel/gowindows/commit/396c8c596ec2609f840fd3324bf9d1ce485a4790))
* implement custom errors ([ac1ccf1](https://github.com/d-strobel/gowindows/commit/ac1ccf1d870826e3078e5fb0e2cd21e6fd46d6aa))
* remove kerberos for now ([e07ed7f](https://github.com/d-strobel/gowindows/commit/e07ed7fd5494ae73b736c8e1678b096eb711bf88))
* remove unneccessary error return ([3ac18f8](https://github.com/d-strobel/gowindows/commit/3ac18f87521f99549acfb3269b79f2dde6edf4aa))
* replace error with custom error ([a26778e](https://github.com/d-strobel/gowindows/commit/a26778eddd3091972aee39656ba36e6c9774635f))
* replace errors with custom errors ([ecd0494](https://github.com/d-strobel/gowindows/commit/ecd049429c326e90eee80efdf389906e6001cb6c))
* replace errors with custom errors ([3466dac](https://github.com/d-strobel/gowindows/commit/3466dac0158e5057ab27bbdf5cf295864d0a4a2f))
* replace errors with custom errors ([c59fa92](https://github.com/d-strobel/gowindows/commit/c59fa92148cf0716f3967e9cb3f49628c9c71bf3))
* switch clients to new connection interface ([ee5e1de](https://github.com/d-strobel/gowindows/commit/ee5e1de233871c02b4dcc9a6cefa7631de0c8da9))
* switch to new powershell encoding function ([73a0dab](https://github.com/d-strobel/gowindows/commit/73a0dab3b2f55ee4ef85d2da57f8a588637f5a70))
* update mocks to new interfaces ([ec1d7a3](https://github.com/d-strobel/gowindows/commit/ec1d7a3571cb08c40a292310dddbedf2b7cfecd9))
* winrm default variables depends on tls ([d54347c](https://github.com/d-strobel/gowindows/commit/d54347c812bdc8ea7e7e13b14af76668d4e073a8))


### Bug Fixes

* cant read group when name has spaces ([d7be6bc](https://github.com/d-strobel/gowindows/commit/d7be6bc2ba9d13c63de054172d843765f90a8318))
* clixml normalizing ([97a01c0](https://github.com/d-strobel/gowindows/commit/97a01c06eceedbfe7fe45342f2337b26265e40d0))
* default ssh known host path ([1dc9c69](https://github.com/d-strobel/gowindows/commit/1dc9c69339a9a8ebacc9150372999fa2b551ff38))
* description param cant be removed with update ([4ae5be7](https://github.com/d-strobel/gowindows/commit/4ae5be70166bcb01990e8f29bfbc6035d616d480))
* gowindows client ([f284073](https://github.com/d-strobel/gowindows/commit/f28407355c042a2d80b0f41217ed05d65fa06e17))
* group name to wildcard leads to error ([9656e61](https://github.com/d-strobel/gowindows/commit/9656e6102a48658da6b3f2798e916c95b7bb868d))
* kerberos config manipulates global winrm TransportDecorator ([e21be43](https://github.com/d-strobel/gowindows/commit/e21be43ec91751e35fcc25f703a1a2275b7e6042))
* local.GroupUpdate cannot update empty description ([23604de](https://github.com/d-strobel/gowindows/commit/23604de252b90524e8086a02588f98a4be673509))
* local.UserCreate: new user without password failes ([f88e252](https://github.com/d-strobel/gowindows/commit/f88e2525282cc25b322fd1e6c00f04a1c02da10d))
* local.UserUpdate function ([38d7580](https://github.com/d-strobel/gowindows/commit/38d7580d57de48d5844e82e3e1dfb5151a7b817c))
* ssh error handling ([c40c785](https://github.com/d-strobel/gowindows/commit/c40c785e2ff42dda7be84d195aab3d729968ffc2))
* ssh returns error if stdout and stderr are empty ([5785490](https://github.com/d-strobel/gowindows/commit/57854903dd6b93c11e2dade6908fe428f0b070a4))
* ssh stdout and stderr are empty ([c5452c0](https://github.com/d-strobel/gowindows/commit/c5452c08b9fc1bf2e5ad8b38f52f38779f8ed8f8))
* stderr handling ([6a4aafb](https://github.com/d-strobel/gowindows/commit/6a4aafb772e4ffcf751f271d6681928ae5b973b2))


### Reverts

* go build version 1.19 and 1.20 ([e5b9187](https://github.com/d-strobel/gowindows/commit/e5b9187508244cf5299cf1e4647cc9cb97d4ccb3))
* move commitlint into build action ([917557e](https://github.com/d-strobel/gowindows/commit/917557e8d7595ca192c6e33ae3b1d44bffd37f3d))
