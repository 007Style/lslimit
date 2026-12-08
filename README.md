<div align="center">

# 📏 lslimit

### *How close is each process to its open-file limit?*

![Version](https://img.shields.io/badge/version-1.0.0-blue)
![Platform](https://img.shields.io/badge/platform-macOS%20%7C%20Linux%20%7C%20Windows-lightgrey)
![License](https://img.shields.io/badge/license-MIT-green)
![Go](https://img.shields.io/badge/built%20with-Go-00ADD8)
[![Download](https://img.shields.io/badge/%E2%AC%87%EF%B8%8F%20Download-latest%20release-brightgreen)](https://github.com/007Style/lslimit/releases/latest)

**"Too many open files" is never a fun way to start the morning. Catch it early. 📂**

</div>

---

## ✨ What is lslimit?

`lslimit` ranks processes by how many file descriptors (or handles) they hold open versus their limit — the number behind the dreaded **"Too many open files"** error. It pairs naturally with [`lsfd`](https://github.com/007Style/lsfd): `lslimit` tells you *who* is near the edge, `lsfd` tells you *what* they have open.

- Ranked table with a usage bar and percentage, highlighted at 50% and 80%
- `-t PCT` shows only processes past a threshold — easy to wire into monitoring
- Exact per-process soft and hard limits on Linux
- Descriptor counts on macOS and handle counts on Windows
- Single static binary — no runtime

---

## 🖥️ Platform support

| Platform | Support | Notes |
|---|---|---|
| macOS | 🟡 Partial | Exact open-file counts per process; the LIMIT column is the system-wide cap — per-process soft limits are not read |
| Linux | ✅ Full | Exact soft/hard limit and usage per process from /proc (you only see processes you may inspect) |
| Windows | 🟡 Partial | Handle counts per process via PowerShell; Windows has no fixed per-process limit to compare against |

> Honest status: each build is cross-compiled for all six targets (macOS / Linux / Windows × amd64 / arm64), but it is **only run live on the platform marked as tested** in the release notes. Platforms marked Partial/n/a say so at runtime instead of failing mysteriously.

## 🎭 When you would reach for it

| Situation | What happens |
|---|---|
| 🔥 The dev server dies with EMFILE at 3am. | `lslimit` shows which process was hoarding descriptors, ranked, with a bar. |
| 🕳️ You suspect a descriptor leak. | Run `lslimit -n 5` twice, ten minutes apart. The one that grew is your leak. |
| 🤝 You found the hog. | Hand off to [`lsfd`](https://github.com/007Style/lsfd) to see exactly *what* it has open. |

---

## ⚡ Install

**Download** a prebuilt binary from the [latest release](https://github.com/007Style/lslimit/releases/latest) — no runtime required:

| Platform | File |
|---|---|
| macOS (Apple Silicon) | `lslimit-1.0.0-darwin-arm64.tar.gz` |
| macOS (Intel) | `lslimit-1.0.0-darwin-amd64.tar.gz` |
| Linux (x86-64) | `lslimit-1.0.0-linux-amd64.tar.gz` |
| Linux (ARM64) | `lslimit-1.0.0-linux-arm64.tar.gz` |
| Windows (x86-64) | `lslimit-1.0.0-windows-amd64.zip` |
| Windows (ARM64) | `lslimit-1.0.0-windows-arm64.zip` |

```sh
# macOS / Linux example
tar -xzf lslimit-1.0.0-darwin-arm64.tar.gz
sudo mv lslimit-1.0.0-darwin-arm64/lslimit /usr/local/bin/
```

**Or build from source** (Go 1.21+):

```sh
git clone https://github.com/007Style/lslimit.git
cd lslimit && go build -o lslimit .
```

Verify downloads against `SHA256SUMS.txt` in the release.

---

## 🛠️ Usage

```
lslimit [-n N] [-t PCT] [-c NAME] [-p PID] [-a]
```

| Flag | Description |
|---|---|
| `-n N` | Show the top N processes (default 15) |
| `-t PCT` | Only processes at or above PCT percent of their limit |
| `-c TEXT` | Only processes whose name contains TEXT |
| `-p PID` | Only this process |
| `-a` | Show every process |
| `-V / -h` | Version / help |

---

## 📋 Examples

**Who holds the most descriptors?**

```sh
lslimit -n 5
```
```
  PID  PROCESS                  OPEN  LIMIT  USED
 8248  IBM Bob Helper (Plugin)   439  92160    0%  █░░░░░░░░░
 1346  corespotlightd            291  92160    0%  █░░░░░░░░░
```

**Find processes about to hit their limit (Linux)**

```sh
lslimit -t 80
```

**Check one service**

```sh
lslimit -c nginx -a
```

**Then see what a process has open**

```sh
lsfd -p 8248
```

---

## 🔍 How it works

```
lslimit
  │
  ├─ Linux    /proc/PID/limits  ('Max open files')  +  count of /proc/PID/fd
  ├─ macOS    lsof -F pcf  (descriptor count per pid)  +  sysctl kern.maxfilesperproc
  └─ Windows  Get-Process | Handles
        │
        ▼
  percent = open / limit  →  sort descending  →  table with bar
```

---

## ⚠️ Limits (read these)

- **macOS percentages are against the system-wide cap**, so they stay near 0%. Use the OPEN column to rank; launchd's default soft limit is shown by `launchctl limit maxfiles`.
- Without root you only see processes you are allowed to inspect.
- Windows reports handles (files, registry keys, events…), which is a broader count than file descriptors.
- **Live-tested on macOS only.** Linux (`/proc`) and Windows parsers are fixture-tested; the `/proc` reader is straightforward but has not been run on a real Linux host.

---

## 🧪 Testing

```sh
go vet ./...
go test ./...      # parser tests run on fixtures — no special OS needed
go build -o lslimit .
./lslimit -h
```

---

## 📁 Project structure

```
lslimit/
├── main.go          ← the tool
├── common.go        ← shared helpers (tables, colour, exec)
├── main_test.go     ← parser tests
├── build.sh         ← cross-compile + package for 6 targets
├── LICENSE          ← MIT
└── README.md        ← you are here
```

---

## 🎉 Fun fact

"Too many open files" is error number **24** (`EMFILE`) on both macOS and Linux. Every open file, socket and pipe uses up one numbered descriptor, and each process only gets so many. Even your shell is holding a few right now — on the machine this tool was built on, a plain `zsh` held exactly 4.

---

## 🔗 See also

| Tool | What it does |
|---|---|
| [`lsfd`](https://github.com/007Style/lsfd) | List open files and file descriptors per process |
| [`lsawake`](https://github.com/007Style/lsawake) | What is stopping your computer from sleeping? |
| [`lsenv`](https://github.com/007Style/lsenv) | Inspect and diff process environments |
| [`lsports`](https://github.com/007Style/lsports) | List all open TCP and UDP ports with owning process |

---

## 📄 License

MIT © 2026 Daneyand. See [LICENSE](LICENSE).

---

<div align="center">

> *From the minds of IBM Bob & Daneyand*

</div>
