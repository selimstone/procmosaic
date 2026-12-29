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

Go 1.26 veya üzeri gerekir.

```bash
git clone https://github.com/selimstone/procmosaic.git
cd procmosaic
go build -o procmosaic ./cmd/procmosaic
./procmosaic --help
```

Windows PowerShell:

```powershell
go build -o procmosaic.exe ./cmd/procmosaic
.\procmosaic.exe --help
```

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

### Build from source

Go 1.26 or later is required.

```bash
git clone https://github.com/selimstone/procmosaic.git
cd procmosaic
go build -o procmosaic ./cmd/procmosaic
./procmosaic --help
```

Windows PowerShell:

```powershell
go build -o procmosaic.exe ./cmd/procmosaic
.\procmosaic.exe --help
```

Process ownership for network connections depends on operating-system permissions; some details may be unavailable. ProcMosaic is read-only during normal use and processes data locally.

---

**Roadmap:** The initial MVP targets Windows and Linux. Further feature development will focus on Linux.
