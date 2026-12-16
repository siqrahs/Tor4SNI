# Changelog

## v1.1 (2025-12-16)
### Fixed
- **Critical**: Port mismatch bug in Tor watchdog (127.0.0.3:13337 → 127.0.0.1:13337)
- **Critical**: Port mismatch bug in make-unkillable.sh (same issue)
- Module path inconsistency (Tor4SNI vs tor4sni)

### Added
- Bridge configuration support via `config/bridges.txt`
- SNI proxy enable/disable toggle via `config/sni-enabled.txt`
- Comprehensive logging for all watchdog scripts
- Security hardening in torrc.txt (Tor 0.4.8+ best practices)

### Improved
- Watchdog scripts: better PID detection, process verification, race condition handling
- Service management: robust start/stop/restart with logging
- Configuration: auto-create default configs on install/update
- torrc.txt: circuit isolation, connection padding, v3 onion services only, geoip optimization

### Security
- Updated torrc.txt with modern Tor hardening options
- Disabled deprecated features (HS v2, unsafe logging)
- Enforced circuit isolation and connection padding
- Strict exit node policy (NL, PL, FI only)

## v1.0 (2025-07-26)
- Initial release
- Tor 0.4.8.17 + sniproxy + lyrebird pluggable transports
- Basic Magisk module with service toggle
