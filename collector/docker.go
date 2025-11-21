package collector

import (
	"context"
	"encoding/json"
	"io"
	"strings"

	"github.com/Talonmortem/monitoring-go-agent/models"
	containerpkg "github.com/moby/moby/api/types/container"
	moby "github.com/moby/moby/client"
)

// calculateCPUPercent follows same logic as moby stats helpers
func calculateCPUPercent(pre containerpkg.CPUStats, cur containerpkg.CPUStats) float64 {
	prevTotal := float64(pre.CPUUsage.TotalUsage)
	prevSystem := float64(pre.SystemUsage)
	curTotal := float64(cur.CPUUsage.TotalUsage)
	curSystem := float64(cur.SystemUsage)

	cpuDelta := curTotal - prevTotal
	systemDelta := curSystem - prevSystem

	if systemDelta > 0 && cpuDelta > 0 {
		cores := float64(len(cur.CPUUsage.PercpuUsage))
		return (cpuDelta / systemDelta) * cores * 100.0
	}
	return 0.0
}

func getDockerStats() ([]models.DockerContainerStats, error) {
	ctx := context.Background()
	cli, err := moby.New(moby.FromEnv, moby.WithAPIVersionNegotiation())
	if err != nil {
		return nil, err
	}
	defer cli.Close()

	containers, err := cli.ContainerList(ctx, moby.ContainerListOptions{All: true})
	if err != nil {
		return nil, err
	}

	var result []models.DockerContainerStats

	for _, c := range containers.Items {
		statsResp, err := cli.ContainerStats(ctx, c.ID, moby.ContainerStatsOptions{})
		if err != nil {
			continue
		}

		func() {
			defer statsResp.Body.Close()

			var v containerpkg.StatsResponse

			dec := json.NewDecoder(statsResp.Body)
			if err := dec.Decode(&v); err != nil {
				_, _ = io.Copy(io.Discard, statsResp.Body)
				return
			}

			cpuPct := calculateCPUPercent(v.PreCPUStats, v.CPUStats)

			mem := v.MemoryStats.Usage

			name := ""
			if len(c.Names) > 0 {
				name = strings.TrimPrefix(c.Names[0], "/")
			} else if len(c.Names) == 0 {
				// fallback: используем ID-short
				if len(c.ID) >= 12 {
					name = c.ID[:12]
				} else {
					name = c.ID
				}
			}

			result = append(result, models.DockerContainerStats{
				Name:   name,
				ID:     c.ID,
				Status: string(c.State),
				CPU:    cpuPct,
				Memory: mem,
			})
		}()

	}

	return result, nil

}
