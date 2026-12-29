# ProcMosaic

**Windows ve Linux için süreç ve ağ bağlantısı inceleme aracı.**

ProcMosaic; çalışan süreçleri, süreç ağaçlarını ve yerel TCP/UDP bağlantılarını inceleyen, dosyalar için SHA-256 hesaplayan ve sistem anlık görüntülerini karşılaştıran açık kaynaklı bir komut satırı güvenlik aracıdır.

**Durum:** Erken MVP. Sistem genelinde görünürlük için Collector mimarisi geliştiriliyor.

### Özellikler

- Süreçleri listeleme ve ayrıntılı inceleme
- Süreçler arasındaki ilişkileri ağaç görünümünde gösterme
- Yerel ağ bağlantılarını inceleme
- Dosyalar için SHA-256 hesaplama
- Sistem anlık görüntüsü oluşturma ve karşılaştırma
- Sistem genelinde süreç ve bağlantı görünürlüğü sağlayacak ayrıcalıklı, salt-okunur Collector (geliştirme aşamasında)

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

### Sistem genelinde görünürlük

ProcMosaic'in temel hedefi, süreç ve ağ bağlantısı bilgisini yalnızca komutu çalıştıran kullanıcının erişebildiği alanla sınırlamamaktır. Bunun için kurulum sırasında açıkça yetkilendirilen, CLI'dan ayrı çalışan yerel bir Collector tasarlanıyor. Windows'ta Windows Service, Linux'ta systemd servisi olarak çalışacak Collector sistem genelindeki süreçleri ve TCP/UDP soketlerini mümkün olan en geniş desteklenen kapsamda toplayacak.

Eksik veya süreçle ilişkilendirilemeyen kayıtlar sessizce atılmayacak; veri kaynağı, erişim durumu ve kısıtlama nedeni raporlanacak. CLI normal kullanıcı oturumunda kalacak; ayrıcalıklı Collector yerel ve salt-okunur veri sağlayacak.

**Şeffaflık notu:** Collector henüz tamamlanmadı; mevcut MVP işletim sisteminin mevcut kullanıcıya sunduğu bilgilerle sınırlıdır. Korumalı süreçler, kernel nesneleri ve izole edilmiş namespace'ler gibi güvenlik sınırları aşılamaz; ProcMosaic bunları gizlemek yerine açıkça raporlayacaktır.

---

## English

**A process and network connection inspection tool for Windows and Linux.**

ProcMosaic is an open-source command-line security tool for inspecting running processes, process trees, and local TCP/UDP connections, calculating SHA-256 file hashes, and comparing system snapshots.

**Status:** Early MVP. The system-wide visibility Collector architecture is in development.

### Features

- List and inspect running processes
- Display relationships between processes as a tree
- Inspect local network connections
- Calculate SHA-256 file hashes
- Create and compare system snapshots
- Privileged, read-only Collector for system-wide process and connection visibility (in development)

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

### System-wide visibility

ProcMosaic's core goal is to go beyond the data visible to the user who launches the CLI. A separate local Collector, explicitly authorized during installation, is being designed for this purpose. It will run as a Windows Service or Linux systemd service and collect system-wide process and TCP/UDP socket information with the broadest supported visibility.

Records that are missing or cannot be correlated with a process will not be silently discarded; their source, access state, and restriction reason will be reported. The CLI remains usable from a regular user session while the privileged Collector provides local, read-only data.

**Transparency note:** The Collector is not implemented yet; the current MVP is limited to information exposed to the current user by the operating system. Protected processes, kernel objects, and isolated namespaces remain security boundaries; ProcMosaic will report these limits instead of hiding them or attempting to bypass them.

---

**Roadmap:** The initial MVP targets Windows and Linux. Further feature development will focus on Linux.
