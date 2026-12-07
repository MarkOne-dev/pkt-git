# pkt-git 0.3.0 — Extended Packet Tracer Device Coverage (Hosts, Services, Wireless, Hardware & IoT/OT)

`0.3.0` expands `pkt-git`'s semantic parsing, snapshot extraction, diffing, and editing beyond Cisco IOS CLI devices to cover end hosts, server services, wireless infrastructure, physical hardware modules, and IoT/OT devices.

## What's New

### 1. PC, Laptop & Server Services Extraction
- **Host Networking (`hosts/<Device>.json`)**: Extracts IPv4/IPv6 settings, subnet masks, default gateways, DNS servers, DHCP state, and MAC addresses from `PC-PT`, `Laptop-PT`, and `Server-PT` modules.
- **Server Services (`services/<Server>.json`)**: Extracts **HTTP/HTTPS**, **DNS** resource records, **DHCP** pools and port bindings, **FTP** accounts (without plaintext passwords), **Email** (SMTP/POP3 domain and users), **NTP**, **Syslog**, and **ACS/RADIUS** state.

### 2. Wireless & WLC Support (`wireless/<Device>.json`)
- Extracts AP, WLC, Wireless Router, and wireless client profiles (`SSID`, authentication/encryption types, radio band, 2.4GHz/5GHz channels, coverage range, and VLANs) while redacting wireless keys and passwords.

### 3. Physical Hardware Modules (`<MODULE>` / `<SLOT>`)
- Parses installed chassis modules and interface cards (such as `HWIC-2T` and `PT-HOST-NM-1CFE`) with slot paths and port counts, surfacing hardware additions, removals, and swaps in `pkt diff`.

### 4. IoT / OT Devices & Embedded Scripts (`iot/<Device>.json` & `scripts/*`)
- Classifies `MCU`, `SBC`, `PLC`, and industrial OT devices (`ISA-3000`, `Historian`, `HMI`), extracts IoT registration server metadata, and exports embedded Python and JavaScript source files to `scripts/` for line-by-line Git diffs.

### 5. Byte-Offset Host Editing (`pkt edit sethostip` / `sethostdhcp`)
- Added `pkt edit sethostip <xml> <DEVICE> <ip> <mask> [gateway] [dns]` and `pkt edit sethostdhcp <xml> <DEVICE>` to update host IPv4 settings directly in the snapshot XML with full XML validation, atomic writes, and automatic `hosts/*.json` refresh.

### 6. Internationalization (i18n) Verification
- Verified full key parity (61/61 keys) across English (`en.json`) and Spanish (`es.json`) catalogs and confirmed all CLI and i18n test suites pass.
