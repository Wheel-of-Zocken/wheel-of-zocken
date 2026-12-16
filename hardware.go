package main

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

type GPU struct {
	Name    string
	VRAMMiB int64
}
type Hardware struct {
	VulkanGPU, VulkanVersion string
	CPU, Arch                string
	MHz, RAMMiB              int64
	RAMLowerBound            bool
	GPUs                     []GPU
}

func probeCommand(command string, args ...string) string {
	timeout := 8 * time.Second
	// Cold-starting CIM on Windows can take longer than the Unix probes.
	if runtime.GOOS == "windows" {
		timeout = 25 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, command, args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	b, _ := cmd.Output()
	return strings.TrimSpace(string(b))
}
func num(s string) int64       { v, _ := strconv.ParseInt(strings.TrimSpace(s), 10, 64); return v }
func fileText(p string) string { b, _ := os.ReadFile(p); return strings.TrimSpace(string(b)) }
func detectHardware() Hardware {
	h := Hardware{Arch: runtime.GOARCH}
	switch runtime.GOOS {
	case "linux":
		linuxHardware(&h)
		h.VulkanGPU, h.VulkanVersion = probeVulkan()
	case "darwin":
		h.CPU = probeCommand("sysctl", "-n", "machdep.cpu.brand_string")
		h.RAMMiB = num(probeCommand("sysctl", "-n", "hw.memsize")) >> 20
		h.MHz = num(probeCommand("sysctl", "-n", "hw.cpufrequency_max")) / 1000000
		var displays struct {
			Items []struct {
				Name   string `json:"sppci_model"`
				Memory string `json:"spdisplays_vram"`
			} `json:"SPDisplaysDataType"`
		}
		_ = json.Unmarshal([]byte(probeCommand("system_profiler", "-json", "SPDisplaysDataType")), &displays)
		for _, d := range displays.Items {
			if d.Name != "" {
				var mem int64
				f := strings.Fields(d.Memory)
				if len(f) == 2 {
					switch f[1] {
					case "MB":
						mem = num(f[0])
					case "GB":
						mem = num(f[0]) * 1024
					}
				}
				h.GPUs = append(h.GPUs, GPU{d.Name, mem})
			}
		}
	case "windows":
		// AdapterRAM in Win32_VideoController is only 32 bits. Read the driver's 64-bit dedicated-memory value when available.
		const script = `[Console]::OutputEncoding=[Text.UTF8Encoding]::new($false)
 $cpu=Get-CimInstance Win32_Processor | Select-Object -First 1
 $ram=(Get-CimInstance Win32_PhysicalMemory | Measure-Object Capacity -Sum).Sum
 $lower=$false
 if(!$ram){$ram=(Get-CimInstance Win32_ComputerSystem).TotalPhysicalMemory;$lower=$true}
 $gpu=@(Get-CimInstance Win32_VideoController | ForEach-Object {
 $key=(Get-ItemProperty -LiteralPath ("HKLM:\SYSTEM\CurrentControlSet\Enum\"+$_.PNPDeviceID) -ErrorAction SilentlyContinue).Driver
 $bytes=0
 if($key){$bytes=(Get-ItemProperty -LiteralPath ("HKLM:\SYSTEM\CurrentControlSet\Control\Class\"+$key) -ErrorAction SilentlyContinue).'HardwareInformation.qwMemorySize'}
 @{Name=$_.Name;VRAMMiB=[long]($bytes/1MB)}
 })
 @{CPU=$cpu.Name;MHz=$cpu.MaxClockSpeed;RAMMiB=[long]($ram/1MB);RAMLowerBound=$lower;GPUs=$gpu}|ConvertTo-Json -Compress -Depth 3`
		_ = json.Unmarshal([]byte(probeCommand("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)), &h)
	}
	return h
}

func linuxHardware(h *Hardware) {
	for _, line := range strings.Split(fileText("/proc/cpuinfo"), "\n") {
		k, v, ok := strings.Cut(line, ":")
		if ok && strings.TrimSpace(k) == "model name" {
			h.CPU = strings.TrimSpace(v)
			break
		}
	}
	for _, p := range []string{"base_frequency", "cpuinfo_max_freq"} {
		h.MHz = num(fileText("/sys/devices/system/cpu/cpu0/cpufreq/"+p)) / 1000
		if h.MHz > 0 {
			break
		}
	}
	dimm := regexp.MustCompile("(?m)^E:MEMORY_DEVICE_[0-9]+_SIZE=([0-9]+)$")
	for _, m := range dimm.FindAllStringSubmatch(fileText("/run/udev/data/+dmi:id"), -1) {
		h.RAMMiB += num(m[1]) >> 20
	}
	if h.RAMMiB == 0 {
		for _, line := range strings.Split(fileText("/proc/meminfo"), "\n") {
			f := strings.Fields(line)
			if len(f) == 3 && f[0] == "MemTotal:" {
				h.RAMMiB = num(f[1]) / 1024
				h.RAMLowerBound = true
				break
			}
		}
	}
	adapters := map[string]GPU{}
	re := regexp.MustCompile(`^(\S+) "(?:VGA compatible controller|3D controller|Display controller)" "[^"]*" "([^"]+)"`)
	for _, line := range strings.Split(probeCommand("lspci", "-Dmm"), "\n") {
		m := re.FindStringSubmatch(line)
		if len(m) == 0 {
			continue
		}
		name := m[2]
		if i := strings.Index(name, "["); i >= 0 && strings.HasSuffix(name, "]") {
			name = name[i+1 : len(name)-1]
		}
		adapters[m[1]] = GPU{name, num(fileText("/sys/bus/pci/devices/"+m[1]+"/mem_info_vram_total")) >> 20}
	}
	rows, _ := csv.NewReader(strings.NewReader(probeCommand("nvidia-smi", "--query-gpu=pci.bus_id,name,memory.total", "--format=csv,noheader,nounits"))).ReadAll()
	for _, r := range rows {
		if len(r) != 3 {
			continue
		}
		id := strings.ToLower(strings.TrimSpace(r[0]))
		if strings.HasPrefix(id, "00000000:") {
			id = id[4:]
		}
		adapters[id] = GPU{strings.TrimSpace(r[1]), num(r[2])}
	}
	// DRM supplies dedicated VRAM even on systems without pciutils.
	paths, _ := filepath.Glob("/sys/class/drm/card*/device")
	for _, p := range paths {
		if strings.Contains(filepath.Base(filepath.Dir(p)), "-") {
			continue
		} // display connector, not another GPU
		target, e := filepath.EvalSymlinks(p)
		if e != nil {
			continue
		}
		id := filepath.Base(target)
		if _, ok := adapters[id]; !ok {
			adapters[id] = GPU{"PCI " + id, num(fileText(filepath.Join(target, "mem_info_vram_total"))) >> 20}
		}
	}
	for _, g := range adapters {
		h.GPUs = append(h.GPUs, g)
	}
	sort.Slice(h.GPUs, func(i, j int) bool { return h.GPUs[i].Name < h.GPUs[j].Name })
}
