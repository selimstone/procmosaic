# ProcMosaic

**Sürüm:** `0.3.0-dev`

ProcMosaic, Windows ve Linux için salt-okunur bir süreç ve ağ inceleme aracıdır. Çalışan süreçleri, süreç ağaçlarını ve TCP/UDP bağlantılarını toplar; ayrıca dosya özeti ve sistem anlık görüntüsü özellikleri sunar.

## Collector

CLI normal kullanıcı olarak çalışır ve sistem genelindeki verileri ayrı bir Collector servisinden alır. Servisin kurulumu için bir kez yönetici/root yetkisi gerekir; CLI komutları çalışırken yükseltilmiş yetki istemez.

| Platform | Servis ve yerel iletişim | Toplama |
| --- | --- | --- |
| Windows | Windows Service ve ACL korumalı yerel named pipe | PID bilgili süreç ve TCP/UDP verileri |
| Linux | systemd system service ve izin korumalı Unix socket | `/proc` süreçleri, mümkün olduğunda `NETLINK_SOCK_DIAG` ile TCP/UDP ve süreç/socket eşleştirmesi |

Collector yalnızca yerel iletişim kullanır. Süreçleri değiştirmez, askıya almaz veya sonlandırmaz.

## Architecture and data flow

```mermaid
flowchart LR
    User[User] --> CLI[ProcMosaic CLI<br/>normal user privileges]
    CLI -->|Local IPC request| IPC{Platform-protected IPC}
    IPC -->|Windows: ACL-protected named pipe| Collector[Collector service]
    IPC -->|Linux: permission-protected Unix socket| Collector
    Collector -->|Read-only process and TCP/UDP collection| OS[Operating system APIs]
    OS --> Collector
    Collector -->|Structured local response| CLI
    CLI -->|Display, filter, inspect| User
    CLI -->|Optional| Hash[SHA-256 file hashing]
    CLI -->|Optional| Snapshot[Create or diff local snapshots]
```

The CLI runs without elevation and requests system-wide process and network data from the separately installed local Collector. The Collector uses platform-specific read-only interfaces and returns results over a locally protected IPC channel. Hashing and snapshot operations are initiated by the CLI; no remote service is involved.

## Gereksinimler

- Kaynaktan derlemek için Go 1.26 veya üzeri
- Windows'ta PowerShell
- Linux'ta systemd ve Bash

## Kurulum

Depoyu klonla:

```shell
git clone https://github.com/selimstone/procmosaic.git
cd procmosaic
```

### Windows

PowerShell'de çalıştır. CLI kullanıcı profiline kurulur; sistem Collector servisini kurup başlatmak için UAC onayı bir kez istenir.

```powershell
.\scripts\install.ps1
procmosaic --help
```

### Linux

Bash'te çalıştır. Betiğin mevcut kabuğun `PATH` ayarını güncelleyebilmesi için `source` kullan. Kurulum, systemd servisini kurup başlatmak için `sudo` kullanır ve hesabını `procmosaic` grubuna ekler. Socket erişimi için oturumu bir kez kapatıp yeniden aç.

```bash
source ./scripts/install.sh
procmosaic --help
```

## Kaldırma

```powershell
.\scripts\uninstall.ps1
```

```bash
bash ./scripts/uninstall.sh
```

## Komutlar

| Komut | Açıklama |
| --- | --- |
| `processes` | Çalışan süreçleri listeler. |
| `tree` | Süreçlerin ebeveyn/çocuk ilişkilerini gösterir. |
| `inspect --pid PID` | Bir süreci ve ilişkilerini inceler. |
| `connections` | TCP/UDP bağlantılarını listeler; `--pid PID` ile filtreleyebilir. |
| `hash --file PATH` | Dosyanın SHA-256 özetini hesaplar. |
| `snapshot create` | Süreç ve bağlantı verilerini anlık görüntüye kaydeder. |
| `snapshot diff ÖNCE SONRA` | İki anlık görüntüyü karşılaştırır. |
| `version` | CLI sürümünü gösterir. |

Örnekler:

```shell
procmosaic processes
procmosaic tree
procmosaic inspect --pid 1234
procmosaic connections
procmosaic connections --pid 1234
procmosaic hash --file ./README.md
procmosaic snapshot create --output before.json
procmosaic snapshot diff before.json after.json
procmosaic version
```

Komut seçenekleri ve çıktı biçimleri için `procmosaic <komut> --help` kullan.

## Geliştirme

```shell
go test ./...
go vet ./...
```

---

## English

**Version:** `0.3.0-dev`

ProcMosaic is a read-only process and network inspection tool for Windows and Linux. It collects running process details, process trees, and TCP/UDP connections, and also supports file hashing and system snapshots.

### Collector

The CLI runs as a normal user and reads system-wide data from a separate Collector service. Administrator/root permission is needed only to install the service; CLI commands do not prompt for elevation.

| Platform | Service and local IPC | Collection |
| --- | --- | --- |
| Windows | Windows Service and ACL-protected local named pipe | Process and TCP/UDP data with process IDs |
| Linux | systemd system service and permission-protected Unix socket | `/proc` processes, TCP/UDP via `NETLINK_SOCK_DIAG` when available, and process/socket association |

Collector communication is local-only. It does not modify, suspend, or terminate processes.

### Architecture and data flow

```mermaid
flowchart LR
    User[User] --> CLI[ProcMosaic CLI<br/>normal user privileges]
    CLI -->|Local IPC request| IPC{Platform-protected IPC}
    IPC -->|Windows: ACL-protected named pipe| Collector[Collector service]
    IPC -->|Linux: permission-protected Unix socket| Collector
    Collector -->|Read-only process and TCP/UDP collection| OS[Operating system APIs]
    OS --> Collector
    Collector -->|Structured local response| CLI
    CLI -->|Display, filter, inspect| User
    CLI -->|Optional| Hash[SHA-256 file hashing]
    CLI -->|Optional| Snapshot[Create or diff local snapshots]
```

The CLI runs without elevation and requests system-wide process and network data from the separately installed local Collector. The Collector uses platform-specific read-only interfaces and returns results over a locally protected IPC channel. Hashing and snapshot operations are initiated by the CLI; no remote service is involved.

### Requirements

- Go 1.26 or later to build from source
- Windows PowerShell on Windows
- systemd and Bash on Linux

### Install

Clone the repository:

```shell
git clone https://github.com/selimstone/procmosaic.git
cd procmosaic
```

#### Windows

Run in PowerShell. The installer places the CLI in your user profile and requests UAC approval once to install and start the system Collector service.

```powershell
.\scripts\install.ps1
procmosaic --help
```

#### Linux

Run from Bash. Source the script so it can update the current shell's `PATH`. The installer uses `sudo` to install and start the system service and adds the current account to the `procmosaic` group. Log out and back in once to activate socket access.

```bash
source ./scripts/install.sh
procmosaic --help
```

### Uninstall

```powershell
.\scripts\uninstall.ps1
```

```bash
bash ./scripts/uninstall.sh
```

### Commands

| Command | Description |
| --- | --- |
| `processes` | List running processes. |
| `tree` | Show process parent/child relationships. |
| `inspect --pid PID` | Inspect one process and its relationships. |
| `connections` | List TCP/UDP connections; optionally filter with `--pid PID`. |
| `hash --file PATH` | Calculate a file's SHA-256 hash. |
| `snapshot create` | Save process and connection data to a snapshot. |
| `snapshot diff BEFORE AFTER` | Compare two snapshots. |
| `version` | Display the CLI version. |

Examples:

```shell
procmosaic processes
procmosaic tree
procmosaic inspect --pid 1234
procmosaic connections
procmosaic connections --pid 1234
procmosaic hash --file ./README.md
procmosaic snapshot create --output before.json
procmosaic snapshot diff before.json after.json
procmosaic version
```

Use `procmosaic <command> --help` for command options and output formats.

### Development

```shell
go test ./...
go vet ./...
```
