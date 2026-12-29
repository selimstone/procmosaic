# ProcMosaic

**Windows ve Linux için süreç ve ağ bağlantısı inceleme aracı.**

ProcMosaic; çalışan süreçleri, süreç ağaçlarını ve yerel TCP/UDP bağlantılarını inceleyen, dosyalar için SHA-256 hesaplayan ve sistem anlık görüntülerini karşılaştıran açık kaynaklı bir komut satırı güvenlik aracıdır.

**Durum:** Erken MVP. Geliştirme devam ediyor.

### Özellikler

- Süreçleri listeleme ve ayrıntılı inceleme
- Süreçler arasındaki ilişkileri ağaç görünümünde gösterme
- Yerel ağ bağlantılarını inceleme
- Dosyalar için SHA-256 hesaplama
- Sistem anlık görüntüsü oluşturma ve karşılaştırma

### Kurulum

Go 1.26 veya üzeri gerekir. Depoyu klonladıktan sonra işletim sistemine uygun kurulum betiğini çalıştır.

**Windows PowerShell:**

```powershell
git clone https://github.com/selimstone/procmosaic.git
cd procmosaic
.\scripts\install.ps1
procmosaic --help
```

**Linux (Bash):**

```bash
git clone https://github.com/selimstone/procmosaic.git
cd procmosaic
source ./scripts/install.sh
procmosaic --help
```

Kurulum betikleri PATH ayarını mevcut terminal oturumunda günceller ve sonraki oturumlar için kaydeder. Linux'ta kurulum betiği, aynı terminalde PATH'i güncelleyebilmek için `source` ile çalıştırılmalıdır. Kurulumdan sonra yeni terminal açman gerekmez.

### Komutlar

Tüm komutları ve kısa açıklamalarını görmek için:

```bash
procmosaic --help
```

Belirli bir komutun kullanımını ve seçeneklerini görmek için:

```bash
procmosaic <command> --help
```

Örneğin: `procmosaic inspect --help`

| Komut | Açıklama |
| --- | --- |
| `processes` | Çalışan işlemleri listeler. |
| `tree` | İşlemler arasındaki ebeveyn-çocuk ilişkilerini süreç ağacı olarak gösterir. |
| `inspect` | Belirtilen işlemi ayrıntılı olarak inceler. |
| `connections` | Bilgisayardaki yerel TCP ve UDP ağ bağlantılarını listeler. |
| `hash` | Belirtilen dosyanın SHA-256 özetini hesaplar. |
| `snapshot create` | O an görülebilen süreçleri ve ağ bağlantılarını bir dosyaya kaydeder. |
| `snapshot diff` | İki anlık görüntüyü karşılaştırır ve aralarındaki değişiklikleri gösterir. |
| `version` | ProcMosaic sürümünü gösterir. |

### Örnekler

```bash
procmosaic processes
procmosaic tree
procmosaic inspect --pid 1234
procmosaic connections
procmosaic hash --file ./README.md
procmosaic snapshot create --output before.json
procmosaic snapshot diff before.json after.json
procmosaic version
```

Örneklerdeki `1234` değerini incelemek istediğin işlemin gerçek PID değeriyle değiştir.

Ağ bağlantılarının hangi sürece ait olduğunun belirlenmesi işletim sistemi izinlerine bağlıdır; bazı bilgiler kullanılamayabilir. ProcMosaic normal kullanımda salt okunurdur ve verileri yerel olarak işler.

---

## English

**A process and network connection inspection tool for Windows and Linux.**

ProcMosaic is an open-source command-line security tool for inspecting running processes, process trees, and local TCP/UDP connections, calculating SHA-256 file hashes, and comparing system snapshots.

**Status:** Early MVP. Development is ongoing.

### Features

- List and inspect running processes
- Display relationships between processes as a tree
- Inspect local network connections
- Calculate SHA-256 file hashes
- Create and compare system snapshots

### Installation

Go 1.26 or later is required. Clone the repository and run the installer for your operating system.

**Windows PowerShell:**

```powershell
git clone https://github.com/selimstone/procmosaic.git
cd procmosaic
.\scripts\install.ps1
procmosaic --help
```

**Linux (Bash):**

```bash
git clone https://github.com/selimstone/procmosaic.git
cd procmosaic
source ./scripts/install.sh
procmosaic --help
```

The installers update PATH for the current terminal session and save the change for future sessions. On Linux, the installer must be sourced so it can update the current Bash session. No new terminal is required.

### Commands

To see all available commands and brief descriptions:

```bash
procmosaic --help
```

To view usage information and options for a specific command:

```bash
procmosaic <command> --help
```

For example: `procmosaic inspect --help`

| Command | Description |
| --- | --- |
| `processes` | Lists running processes. |
| `tree` | Displays parent-child relationships between processes as a process tree. |
| `inspect` | Inspects the specified process in detail. |
| `connections` | Lists local TCP and UDP network connections. |
| `hash` | Calculates the SHA-256 hash of the specified file. |
| `snapshot create` | Saves the currently visible processes and network connections to a file. |
| `snapshot diff` | Compares two snapshots and shows the changes between them. |
| `version` | Displays the ProcMosaic version. |

### Examples

```bash
procmosaic processes
procmosaic tree
procmosaic inspect --pid 1234
procmosaic connections
procmosaic hash --file ./README.md
procmosaic snapshot create --output before.json
procmosaic snapshot diff before.json after.json
procmosaic version
```

Replace `1234` in the examples with the actual PID of the process you want to inspect.

Identifying which process owns a network connection depends on operating-system permissions; some details may be unavailable. ProcMosaic is read-only during normal use and processes data locally.

---

**Roadmap:** The initial MVP targets Windows and Linux. Further feature development will focus on Linux.
