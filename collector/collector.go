package collector

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/Talonmortem/monitoring-go-agent/config"
	"github.com/Talonmortem/monitoring-go-agent/models"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/host"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/process"
)

func CollectStats(cfg *config.Config) (*models.Stats, error) {

	cpuPercents, err := cpu.Percent(0, false)
	if err != nil {
		return nil, fmt.Errorf("failed to get CPU usage: %w", err)
	}
	ramStat, err := mem.VirtualMemory()
	if err != nil {
		return nil, fmt.Errorf("failed to get RAM usage: %w", err)
	}
	diskStat, err := disk.Usage("/")
	if err != nil {
		return nil, fmt.Errorf("failed to get disk usage: %w", err)
	}
	uptime, err := host.Uptime()
	if err != nil {
		return nil, fmt.Errorf("failed to get uptime: %w", err)
	}

	// collect service stats
	var services []models.ServiceStats
	var dockerStats []models.DockerContainerStats

	for _, s := range cfg.Services {
		services = append(services, checkService(s))
		//collect docker stats if enabled
		var dockerEnabled bool
		if s == "docker" {
			dockerEnabled = true
		}

		if dockerEnabled {
			dockerStats, err = getDockerStats()
			if err != nil {
				log.Printf("Error geting docker stats, %v", err)
			}
		}
	}

	var errstr string
	if err != nil {
		errstr = err.Error()
	}

	stats := &models.Stats{
		CPU:      cpuPercents[0],
		RAM:      ramStat.UsedPercent,
		Disk:     diskStat.UsedPercent,
		Uptime:   uptime,
		Services: services,
		Docker:   dockerStats,
		Error:    errstr,
	}
	return stats, err
}

func checkService(name string) models.ServiceStats {
	cmd := exec.Command("systemctl", "is-active", name)
	output, _ := cmd.Output()
	status := string(output)

	cmd = exec.Command("systemctl", "show", name, "-p", "MainPID")
	output, err := cmd.Output()
	pidStr := string(output)
	pid := 0
	if err == nil {
		parts := strings.Split(strings.TrimSpace(string(pidStr)), "=")
		if len(parts) == 2 {
			pid, _ = strconv.Atoi(parts[1])
		}
	}

	// Default CPU / Mem
	cpuPercent := 0.0
	memBytes := uint64(0)

	// If PID > 0 — collect CPU/MEM
	if pid > 0 {
		p, err := process.NewProcess(int32(pid))
		if err == nil {
			// CPU
			cpuPercent, _ = p.CPUPercent()

			// Memory in bytes
			memInfo, _ := p.MemoryInfo()
			if memInfo != nil {
				memBytes = memInfo.RSS
			}
		}
	}

	return models.ServiceStats{
		Name:   name,
		Status: status,
		Pid:    pid,
		CPU:    cpuPercent,
		Memory: memBytes,
	}
}

func SendStats(cfg *config.Config, stats *models.Stats) error {
	hostData := models.Host{
		Hostname: cfg.Hostname,
		Stats:    *stats,
	}
	jsonData, err := json.Marshal(hostData)
	if err != nil {
		return fmt.Errorf("failed to marshal stats to JSON: %w", err)
	}
	backendURL := fmt.Sprintf("%s:%v/metrics", cfg.Host, cfg.Port)
	req, err := http.NewRequest("POST", backendURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("failed to create request: %e", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", cfg.SecretKey))
	req.Header.Set("X-Agent-Secret", cfg.SecretKey)
	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("backend returned status code %d", resp.StatusCode)
	}
	return nil
}
