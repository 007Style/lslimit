package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

const version = "1.0.0"

var toolName = "lslimit"

// ═══ MODEL ═══

type proc struct {
	PID   int
	Name  string
	Used  int64 // open file descriptors / handles
	Limit int64 // soft limit; 0 = unknown
	Hard  int64
}

var (
	topN    = flag.Int("n", 15, "show the top `N` processes")
	pct     = flag.Float64("t", 0, "only processes using at least `PCT` percent of their limit")
	nameF   = flag.String("c", "", "only processes whose name contains `TEXT`")
	pidF    = flag.Int("p", 0, "only this `PID`")
	showAll = flag.Bool("a", false, "show every process (ignore -n)")
)

const help = `USAGE
    lslimit [-n N] [-t PCT] [-c NAME] [-p PID] [-a]

Shows how close each process is to its open-file (descriptor) limit —
the usual cause of "Too many open files".

OPTIONS
    -n N      Show the top N processes (default 15)
    -t PCT    Only processes at or above PCT percent of their limit
    -c TEXT   Only processes whose name contains TEXT
    -p PID    Only this process
    -a        Show all processes
    -V / -h   Version / help

PLATFORMS
    Linux    exact soft/hard limit per process (/proc/PID/limits) and usage
    macOS    exact usage (lsof) against the system-wide per-process cap.
             this tool does not read other processes' soft limits on macOS, so
             the 'limit' column is the system-wide cap. Rank by OPEN instead;
             launchd's default soft limit is shown by: launchctl limit maxfiles
    Windows  handle counts per process (no fixed per-process limit)

EXAMPLES
    lslimit
    lslimit -t 50          # processes past half of their limit
    lslimit -c node -a`

// ═══ LINUX ═══

// parseProcLimits extracts the "Max open files" soft/hard values.
func parseProcLimits(s string) (soft, hard int64, ok bool) {
	for _, ln := range strings.Split(s, "\n") {
		if !strings.HasPrefix(ln, "Max open files") {
			continue
		}
		f := strings.Fields(strings.TrimPrefix(ln, "Max open files"))
		if len(f) < 2 {
			return 0, 0, false
		}
		conv := func(v string) int64 {
			if v == "unlimited" {
				return 1 << 40
			}
			n, _ := strconv.ParseInt(v, 10, 64)
			return n
		}
		return conv(f[0]), conv(f[1]), true
	}
	return 0, 0, false
}

func collectLinux() []proc {
	dirs, _ := filepath.Glob("/proc/[0-9]*")
	var res []proc
	for _, d := range dirs {
		pid, _ := strconv.Atoi(filepath.Base(d))
		lim, err := os.ReadFile(filepath.Join(d, "limits"))
		if err != nil {
			continue
		}
		soft, hard, ok := parseProcLimits(string(lim))
		if !ok {
			continue
		}
		fds, err := os.ReadDir(filepath.Join(d, "fd"))
		if err != nil {
			continue
		}
		name := ""
		if c, err := os.ReadFile(filepath.Join(d, "comm")); err == nil {
			name = strings.TrimSpace(string(c))
		}
		res = append(res, proc{PID: pid, Name: name, Used: int64(len(fds)), Limit: soft, Hard: hard})
	}
	return res
}

// ═══ MACOS ═══

// parseLsofCounts counts numeric descriptors per pid from `lsof -F pcf` output.
func parseLsofCounts(out string) []proc {
	var res []proc
	var cur *proc
	for _, ln := range strings.Split(out, "\n") {
		if len(ln) < 2 {
			continue
		}
		switch ln[0] {
		case 'p':
			pid, _ := strconv.Atoi(ln[1:])
			res = append(res, proc{PID: pid})
			cur = &res[len(res)-1]
		case 'c':
			if cur != nil {
				cur.Name = ln[1:]
			}
		case 'f':
			if cur != nil {
				if _, err := strconv.Atoi(ln[1:]); err == nil {
					cur.Used++
				}
			}
		}
	}
	return res
}

func sysctlInt(key string) int64 {
	out, err := run(5*time.Second, "sysctl", "-n", key)
	if err != nil {
		return 0
	}
	n, _ := strconv.ParseInt(strings.TrimSpace(out), 10, 64)
	return n
}

func collectMac() []proc {
	out, err := run(60*time.Second, "lsof", "+c", "0", "-n", "-P", "-F", "pcf")
	if err != nil {
		die("%v", err)
	}
	ps := parseLsofCounts(out)
	cap := sysctlInt("kern.maxfilesperproc")
	for i := range ps {
		ps[i].Limit, ps[i].Hard = cap, cap
	}
	return ps
}

// ═══ WINDOWS ═══

func parseHandles(out string) []proc {
	var res []proc
	for i, ln := range strings.Split(strings.ReplaceAll(out, "\r", ""), "\n") {
		ln = strings.TrimSpace(ln)
		if i == 0 || ln == "" {
			continue
		}
		f := strings.Split(strings.Trim(ln, `"`), `","`)
		if len(f) < 3 {
			continue
		}
		pid, _ := strconv.Atoi(f[0])
		h, _ := strconv.ParseInt(f[2], 10, 64)
		res = append(res, proc{PID: pid, Name: f[1], Used: h})
	}
	return res
}

func collectWindows() []proc {
	out, err := run(30*time.Second, "powershell", "-NoProfile", "-Command",
		"Get-Process | Select-Object Id,ProcessName,Handles | ConvertTo-Csv -NoTypeInformation")
	if err != nil {
		die("%v", err)
	}
	return parseHandles(out)
}

// ═══ OUTPUT ═══

func main() {
	parse(help)
	var ps []proc
	switch runtime.GOOS {
	case "linux":
		ps = collectLinux()
	case "darwin":
		ps = collectMac()
	case "windows":
		ps = collectWindows()
	default:
		unsupported("this platform")
	}
	var sel []proc
	for _, p := range ps {
		if *pidF != 0 && p.PID != *pidF {
			continue
		}
		if *nameF != "" && !strings.Contains(strings.ToLower(p.Name), strings.ToLower(*nameF)) {
			continue
		}
		if *pct > 0 && (p.Limit == 0 || percent(p) < *pct) {
			continue
		}
		sel = append(sel, p)
	}
	sort.SliceStable(sel, func(i, j int) bool {
		if percent(sel[i]) != percent(sel[j]) {
			return percent(sel[i]) > percent(sel[j])
		}
		return sel[i].Used > sel[j].Used
	})
	if !*showAll && *pidF == 0 && len(sel) > *topN {
		sel = sel[:*topN]
	}
	if len(sel) == 0 {
		fmt.Fprintln(os.Stderr, toolName+": nothing matches")
		return
	}
	hasLimit := runtime.GOOS != "windows"
	rows := make([][]string, 0, len(sel))
	for _, p := range sel {
		used := strconv.FormatInt(p.Used, 10)
		if !hasLimit {
			rows = append(rows, []string{strconv.Itoa(p.PID), trunc(p.Name, 30), used})
			continue
		}
		lim := limitStr(p.Limit)
		pc := percent(p)
		bar := meter(pc)
		pcs := fmt.Sprintf("%.0f%%", pc)
		switch {
		case pc >= 80:
			bar, pcs = red(bar), red(pcs)
		case pc >= 50:
			bar, pcs = yellow(bar), yellow(pcs)
		}
		rows = append(rows, []string{strconv.Itoa(p.PID), trunc(p.Name, 30), used, lim, pcs, bar})
	}
	if hasLimit {
		table([]string{"PID", "PROCESS", "OPEN", "LIMIT", "USED", ""}, rows, map[int]bool{0: true, 2: true, 3: true, 4: true})
	} else {
		table([]string{"PID", "PROCESS", "HANDLES"}, rows, map[int]bool{0: true, 2: true})
	}
	if runtime.GOOS == "darwin" {
		fmt.Fprintf(os.Stderr, "\n%s LIMIT is the system-wide cap (kern.maxfilesperproc); per-process soft limits are not read on macOS.\n  Rank by OPEN. launchd's default soft limit: launchctl limit maxfiles\n", dim("note:"))
	}
}

func percent(p proc) float64 {
	if p.Limit <= 0 {
		return 0
	}
	return float64(p.Used) * 100 / float64(p.Limit)
}

func limitStr(n int64) string {
	if n >= 1<<40 {
		return "unlimited"
	}
	if n == 0 {
		return "?"
	}
	return strconv.FormatInt(n, 10)
}

func meter(pc float64) string {
	const w = 10
	n := int(pc/100*w + 0.5)
	if pc > 0 && n == 0 {
		n = 1
	}
	if n > w {
		n = w
	}
	return strings.Repeat("█", n) + strings.Repeat("░", w-n)
}
