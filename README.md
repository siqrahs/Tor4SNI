> [!CAUTION]
> This notice is governed by the applicable law in the user's jurisdiction. The author does not accept any responsibility for legal consequences arising from the use of this software in violation of local laws. See the [DISCLAMER](https://github.com/sevcator/Tor4SNI/blob/main/DISCLAMER) for details.

<p align="center">
  <img src="https://github.com/sevcator/Tor4SNI/blob/main/icon.png?raw=true" 
       alt="Tor" 
       width="128" 
       height="128">
</p>

<h1 align="center">Tor4SNI</h1>

<div align="center">
  <a href="https://t.me/sevcator/921">📢 Telegram Channel</a> | 
  <a href="https://t.me/sevcator/909">💸 Donate</a>
</div>

## Overview

Tor4SNI is a Magisk module that runs **Tor** + **SNI Proxy** on Android. It provides:

- **Tor SOCKS5 proxy** on `127.0.0.1:13337` (configurable)
- **SNI Proxy** on `127.0.0.3:53/80/443` for DNS/HTTP/TLS traffic routing
- **Pluggable transports** (obfs4, snowflake, meek_lite) via lyrebird
- **Bridge support** for censored networks

## Integration with DNSCrypt + Rethink DNS

This module is designed to work alongside:
1. **DNSCrypt Module** - Encrypts DNS queries
2. **Rethink DNS** - Routes app traffic through Tor (configure SOCKS5 proxy in Rethink)
3. **Tor4SNI** - Provides the Tor + SNI proxy backend

### Setup with Rethink DNS:
1. Install Tor4SNI module via Magisk
2. Install DNSCrypt module (optional, for encrypted DNS)
3. In Rethink DNS settings → **Proxy** → Add SOCKS5 proxy: `127.0.0.1:13337`
4. Enable "Route all traffic through proxy" in Rethink
5. Reboot device

## Configuration

Config files in `/data/adb/modules/Tor4SNI/config/`:

| File | Purpose |
|------|---------|
| `proxy-port.txt` | Tor SOCKS port (default: 13337) |
| `dns-server.txt` | DNS server for SNI proxy (default: 45.90.28.0 / NextDNS) |
| `sni-enabled.txt` | Enable SNI proxy (1=on, 0=off) |
| `bridges.txt` | Bridge lines (obfs4, snowflake, meek_lite) |
| `torrc.txt` | Main Tor configuration |

### Adding Bridges
Edit `config/bridges.txt` and add bridges from [bridges.torproject.org](https://bridges.torproject.org/bridges):
```
Bridge obfs4 192.0.2.1:1234 ABCDEF... cert=XXXX iat-mode=0
Bridge snowflake 192.0.2.2:443 ABCDEF... url=https://snowflake-broker.torproject.net/ ...
```

If Tor works without bridges in your country, comment out `UseBridges 1` in `torrc.txt`.

## CLI Usage

After installation, use `tor4sni` command in terminal:
```sh
tor4sni start      # Start service
tor4sni stop       # Stop service
tor4sni restart    # Restart service
tor4sni toggle     # Toggle service
tor4sni setup      # Interactive configuration
tor4sni help       # Show help
```

## Logs

Watchdog logs in `/data/adb/modules/Tor4SNI/work/`:
- `tor-watchdog.log` - Tor process monitoring
- `sni-watchdog.log` - SNI proxy monitoring
- `unkillable.log` - Priority/OOM adjustments
- `service.log` - Service start/stop
- `action.log` - Toggle actions

## Security Features

- Tor 0.4.8.17 with modern hardening
- Circuit isolation (dest addr, port, SOCKS auth, client addr, protocol)
- Connection padding for traffic analysis resistance
- v3 onion services only (v2 disabled)
- Strict exit nodes: Netherlands, Poland, Finland only
- OOM score adjustment (-1000) and high priority (nice -20)

## Requirements

- Magisk 25+ / KernelSU / APatch
- Android 8.0+ (API 26+)
- Root access
- aarch64/arm64, arm, x86_64, or x86 architecture

## License

See [LICENSE](LICENSE) file for details.

## Credits

- [Tor Project](https://torproject.org/) - Tor daemon
- [sniproxy](https://github.com/dlundquist/sniproxy) - SNI proxy
- [lyrebird](https://github.com/OperatorFoundation/lyrebird) - Pluggable transports
- [ameshkov](https://github.com/ameshkov) - DNSCrypt inspiration

---

**Maintainer**: [sevcator](https://github.com/sevcator/)
