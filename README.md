![LDAPWordlistHarvester, part of The Manticore Project](./.github/banner.png)

<p align="center">
      A tool to build client-specific wordlists from Active Directory object names, descriptions, sites, and service principal names over LDAP.
      <br>
      <a href="https://github.com/TheManticoreProject/ldapwordlistharvester/actions/workflows/release.yaml" title="Build"><img alt="Build and Release" src="https://github.com/TheManticoreProject/ldapwordlistharvester/actions/workflows/release.yaml/badge.svg"></a>
      <img alt="GitHub release (latest by date)" src="https://img.shields.io/github/v/release/TheManticoreProject/ldapwordlistharvester">
      <img alt="Go Report Card" src="https://goreportcard.com/badge/github.com/TheManticoreProject/ldapwordlistharvester">
      <a href="https://twitter.com/intent/follow?screen_name=podalirius_" title="Follow"><img src="https://img.shields.io/twitter/follow/podalirius_?label=Podalirius&style=social"></a>
      <a href="https://www.youtube.com/c/Podalirius_?sub_confirmation=1" title="Subscribe"><img alt="YouTube Channel Subscribers" src="https://img.shields.io/youtube/channel/subscribers/UCF_x5O7CSfr82AfNVTKOv_A?style=social"></a>
      <br>
</p>

## Features

- Extract words from Active Directory object names, descriptions, site records, and service principal names.
- Deduplicate words case-insensitively and write them to a file selected with `--output`.
- Connect over LDAP or certificate-verified LDAPS. Password authentication over plain LDAP uses NTLM sealing. Kerberos authentication is available with `--use-kerberos`.

## Installation

Download a binary for your OS and architecture from [GitHub Releases](https://github.com/TheManticoreProject/ldapwordlistharvester/releases), or build from the repository root with Go 1.25 or newer.

```bash
go build -o manticore-ldapwordlistharvester .
```

## Usage

```text
$ ./manticore-ldapwordlistharvester --help
manticore-ldapwordlistharvester - by Remi GASCOU (Podalirius) @ TheManticoreProject - v1.0.0

Usage: manticore-ldapwordlistharvester --domain <string> --username <string> [--password <string>] [--hashes <string>] [--debug] [--output <string>] --dc-ip <string> [--ldap-port <tcp port>] [--use-ldaps] [--use-kerberos]


  Authentication:
    -d, --domain <string>   Active Directory domain to authenticate to.
    -u, --username <string> User to authenticate as.
    -p, --password <string> Password to authenticate with. (default: "")
    -H, --hashes <string>   NT/LM hashes, format is LMhash:NThash. (default: "")

  Configuration:
    --debug               Debug mode. (default: false)
    -o, --output <string> Output file. (default: "wordlist.txt")

  LDAP Connection Settings:
    -dc, --dc-ip <string>       Hostname or IP address of the domain controller.
    -lp, --ldap-port <tcp port> LDAP server port. Specify 636 for standard LDAPS. (default: 389)
    -L, --use-ldaps             Use certificate-verified LDAPS. (default: false)
    -k, --use-kerberos          Use Kerberos authentication. (default: false)
```

For standard LDAPS, pass `--use-ldaps --ldap-port 636` and use the domain controller name on its certificate.

## Demonstration

This run used a synthetic LDAP directory on loopback. The last two log lines and the generated file are shown below.

```text
$ ./manticore-ldapwordlistharvester --domain example.test --username fixture --dc-ip 127.0.0.1 --ldap-port 33519 --output fixture-wordlist.txt
[2026-12-29 14h58m31s.410031] INFO: Wordlist written to: fixture-wordlist.txt (6 words)
[2026-12-29 14h58m31s.410036] Done
$ cat fixture-wordlist.txt
North
Build
Server
Docs
HTTP
docs.example.test
```

## Contributing

Pull requests are welcome. Feel free to open an issue if you want to add other features.

## Credits

- [Remi GASCOU (Podalirius)](https://github.com/p0dalirius) for creating the original [pyLDAPWordlistHarvester](https://github.com/p0dalirius/pyLDAPWordlistHarvester) and porting it to Go in TheManticoreProject.
