# Security

Please report suspected vulnerabilities privately through [GitHub's vulnerability reporting](https://github.com/fschrhunt/rmt/security/advisories/new). Do not include exploit details, credentials, or private device information in a public issue.

## Host listener and network exposure

By default the host service listens on `127.0.0.1:47473`, which only the host machine can reach. Set `listen` in `~/.rmt/settings.toml` to an address other devices can reach, such as a host name, a Tailscale or VPN address, or `0.0.0.0:47473` for every interface. Anything that address reaches can open a connection and attempt pairing. Pair only devices you control, and keep `~/.rmt` private.

The `/identity` and `/pair` endpoints are reachable without a device credential because pairing requires them; the rest require a paired device, on top of a pinned host certificate and TLS. Pairing uses a single-use code that expires, and rate-limits guesses from one network address. An already running host keeps listening where it started: restart the service after upgrading so an unset `listen` takes the loopback default, and change a `listen` left over in `~/.rmt/settings.toml` if you no longer want that exposure.

When making the repository public, enable private vulnerability reporting in the repository's security settings so this reporting channel is available.
