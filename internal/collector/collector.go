package collector

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/disk"
	"github.com/shirou/gopsutil/v3/mem"
	"golang.org/x/sync/errgroup"
)

type Metric struct {
	Timestamp time.Time `json:"timestamp"`
	Host      string    `json:"host"`
	CPU       float64   `json:"cpu"`
	RAMUsed   uint64    `json:"ram_used"`
	RAMTotal  uint64    `json:"ram_total"`
	DiskUsed  uint64    `json:"disk_used"`
	DiskTotal uint64    `json:"disk_total"`
}

type stats struct {
	used  uint64
	total uint64
}

func collectCPU(ctx context.Context) (float64, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}

	percents, err := cpu.Percent(time.Second, false)
	if err != nil {
		return 0, fmt.Errorf("collect cpu: %w", err)
	}

	if len(percents) == 0 {
		return 0, errors.New("collect cpu: empty result")
	}

	return percents[0], nil
}

func collectRAM(ctx context.Context) (stats, error) {
	if err := ctx.Err(); err != nil {
		return stats{}, err
	}

	vmStat, err := mem.VirtualMemory()
	if err != nil {
		return stats{}, fmt.Errorf("collect ram: %w", err)
	}

	return stats{
		used:  vmStat.Used,
		total: vmStat.Total,
	}, nil
}

func collectDisk(ctx context.Context) (stats, error) {
	if err := ctx.Err(); err != nil {
		return stats{}, err
	}

	diskStat, err := disk.Usage("/")
	if err != nil {
		return stats{}, fmt.Errorf("collect disk: %w", err)
	}

	return stats{
		used:  diskStat.Used,
		total: diskStat.Total,
	}, nil
}

func Collect(ctx context.Context, host string) (Metric, error) {
	var cpuValue float64
	var ramValue stats
	var diskValue stats

	g, gCtx := errgroup.WithContext(ctx)

	g.Go(func() error {
		value, err := collectCPU(gCtx)
		if err != nil {
			return err
		}

		cpuValue = value
		return nil
	})

	g.Go(func() error {
		value, err := collectRAM(gCtx)
		if err != nil {
			return err
		}

		ramValue = value
		return nil
	})

	g.Go(func() error {
		value, err := collectDisk(gCtx)
		if err != nil {
			return err
		}

		diskValue = value
		return nil
	})

	if err := g.Wait(); err != nil {
		return Metric{}, err
	}

	return Metric{
		Timestamp: time.Now(),
		Host:      host,
		CPU:       cpuValue,
		RAMUsed:   ramValue.used,
		RAMTotal:  ramValue.total,
		DiskUsed:  diskValue.used,
		DiskTotal: diskValue.total,
	}, nil
}