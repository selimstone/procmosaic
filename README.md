# ProcMosaic

**Windows ve Linux için süreç ve ağ bağlantısı inceleme aracı.**

ProcMosaic; çalışan süreçleri, süreç ağaçlarını ve yerel TCP/UDP bağlantılarını inceleyen, dosyalar için SHA-256 hesaplayan ve yerel sistem anlık görüntülerini karşılaştıran açık kaynaklı bir CLI güvenlik aracıdır.

**Durum:** Erken MVP. Geliştirme devam ediyor.

### Özellikler

- Süreç keşfi, inceleme ve süreç ağacı
- Süreçlerle ilişkilendirilebilen yerel ağ bağlantıları
- Dosya SHA-256 ve temel metadata incelemesi
- Yerel JSON snapshot oluşturma ve karşılaştırma
- Metin ve JSON çıktısı

### Kurulum

Go 1.26 veya üzeri gerekir. Depoyu klonladıktan sonra işletim sistemine uygun kurulum betiğini çalıştır.

**Windows PowerShell:**

```powershell
git clone https://github.com/selimstone/procmosaic.git
cd procmosaic
.\scripts\install.ps1
```

**Linux:**

```bash
git clone https://github.com/selimstone/procmosaic.git
cd procmosaic
./scripts/install.sh
```

Kurulumdan sonra yeni bir terminal açıp doğrudan kullan:

```text
procmosaic
procmosaic --help
procmosaic processes
procmosaic inspect --pid 1234
```

Kurulum betikleri uygulamayı kullanıcı dizinine yükler ve PATH'e ekler. Ana yardım ekranında ASCII logo görünür; normal komutlar, sürüm ve JSON çıktıları logosuz kalır.

Elle derlemek için:

```bash
go build -o procmosaic ./cmd/procmosaic
./procmosaic --help
```

Windows'ta çıktı adı `procmosaic.exe` olmalıdır.

Ağ bağlantılarının süreç sahipliği işletim sistemi izinlerine bağlıdır; bazı bilgiler kullanılamayabilir. ProcMosaic normal kullanımda salt okunurdur ve verileri yerel olarak işler.

---

## English

**A process and network connection inspection tool for Windows and Linux.**

ProcMosaic is an open-source CLI security tool for inspecting running processes, process trees, and local TCP/UDP connections, calculating file SHA-256 hashes, and comparing local system snapshots.

**Status:** Early MVP. Development is ongoing.

### Features

- Process discovery, inspection, and process trees
- Local network connections with best-effort process correlation
- File SHA-256 and basic metadata inspection
- Local JSON snapshots and snapshot comparison
- Text and JSON output

### Installation

Go 1.26 or later is required. Clone the repository and run the installer for your operating system.

**Windows PowerShell:**

```powershell
git clone https://github.com/selimstone/procmosaic.git
cd procmosaic
.\scripts\install.ps1
```

**Linux:**

```bash
git clone https://github.com/selimstone/procmosaic.git
cd procmosaic
./scripts/install.sh
```

Open a new terminal and run `procmosaic` directly. The installers place the binary in a per-user directory and add it to PATH. The ASCII logo appears only on the top-level help screen; normal commands, version, and JSON output remain banner-free.

For a manual build:

```bash
go build -o procmosaic ./cmd/procmosaic
./procmosaic --help
```

On Windows, use `procmosaic.exe` as the output filename.

Process ownership for network connections depends on operating-system permissions; some details may be unavailable. ProcMosaic is read-only during normal use and processes data locally.

---

**Roadmap:** The initial MVP targets Windows and Linux. Further feature development will focus on Linux.
