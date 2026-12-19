package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/disk"
	"github.com/shirou/gopsutil/v4/mem"
)

type Config struct {
	APIEndpoint string
	APIToken    string
	NodeID      string
	MountPath   string
	Interval    time.Duration
	Timeout     time.Duration
}

type MetricPayload struct {
	NodeID      string    `json:"node_id"`
	CollectedAt time.Time `json:"collected_at"`
	CPUUsagePct float64   `json:"cpu_usage_pct"`
	RAMTotal    uint64    `json:"ram_total_bytes"`
	RAMUsed     uint64    `json:"ram_used_bytes"`
	RAMUsedPct  float64   `json:"ram_used_pct"`
	DiskPath    string    `json:"disk_path"`
	DiskTotal   uint64    `json:"disk_total_bytes"`
	DiskUsed    uint64    `json:"disk_used_bytes"`
	DiskUsedPct float64   `json:"disk_used_pct"`
}

func loadConfig() (Config, error) {
	cfg := Config{
		APIEndpoint: os.Getenv("API_ENDPOINT"),
		APIToken:    os.Getenv("API_TOKEN"),
		NodeID:      os.Getenv("NODE_ID"),
		MountPath:   envOrDefault("DISK_MOUNT_PATH", "/"),
		Interval:    time.Minute,
		Timeout:     15 * time.Second,
	}
	if cfg.NodeID == "" {
		h, err := os.Hostname()
		if err != nil {
			return cfg, fmt.Errorf("resolve hostname: %w", err)
		}
		cfg.NodeID = h
	}
	if cfg.APIEndpoint == "" {
		return cfg, errors.New("API_ENDPOINT is required")
	}
	return cfg, nil
}

func envOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func collectMetrics(ctx context.Context, mountPath, nodeID string) (MetricPayload, error) {
	// Interval 1 detik agar CPU percentage terukur, bukan snapshot kosong
	cpuPct, err := cpu.PercentWithContext(ctx, time.Second, false)
	if err != nil {
		return MetricPayload{}, fmt.Errorf("cpu: %w", err)
	}
	vm, err := mem.VirtualMemoryWithContext(ctx)
	if err != nil {
		return MetricPayload{}, fmt.Errorf("mem: %w", err)
	}
	du, err := disk.UsageWithContext(ctx, mountPath)
	if err != nil {
		return MetricPayload{}, fmt.Errorf("disk: %w", err)
	}

	var cpuVal float64
	if len(cpuPct) > 0 {
		cpuVal = cpuPct[0]
	}

	return MetricPayload{
		NodeID:      nodeID,
		CollectedAt: time.Now().UTC(),
		CPUUsagePct: cpuVal,
		RAMTotal:    vm.Total,
		RAMUsed:     vm.Used,
		RAMUsedPct:  vm.UsedPercent,
		DiskPath:    mountPath,
		DiskTotal:   du.Total,
		DiskUsed:    du.Used,
		DiskUsedPct: du.UsedPercent,
	}, nil
}

func sendMetric(ctx context.Context, client *http.Client, cfg Config, payload MetricPayload) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal: %w", err)
	}

	var lastErr error
	for attempt := 1; attempt <= 3; attempt++ {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.APIEndpoint, bytes.NewReader(body))
		if err != nil {
			return fmt.Errorf("request: %w", err)
		}
		req.Header.Set("Content-Type", "application/json")
		if cfg.APIToken != "" {
			req.Header.Set("Authorization", "Bearer "+cfg.APIToken)
		}

		resp, err := client.Do(req)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode >= 200 && resp.StatusCode < 300 {
				return nil
			}
			lastErr = fmt.Errorf("unexpected status: %d", resp.StatusCode)
		} else {
			lastErr = err
		}

		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(attempt) * 2 * time.Second):
		}
	}
	return lastErr
}

func main() {
	mode := flag.String("mode", "run", "execution mode: run | once")
	flag.Parse()

	cfg, err := loadConfig()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	client := &http.Client{Timeout: cfg.Timeout}

	runCycle := func() {
		cycleCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
		defer cancel()

		payload, err := collectMetrics(cycleCtx, cfg.MountPath, cfg.NodeID)
		if err != nil {
			log.Printf("collect error: %v", err)
			return
		}
		if err := sendMetric(cycleCtx, client, cfg, payload); err != nil {
			log.Printf("send error: %v", err)
			return
		}
		log.Printf("sent metrics node=%s cpu=%.1f%% ram=%.1f%% disk=%.1f%%",
			payload.NodeID, payload.CPUUsagePct, payload.RAMUsedPct, payload.DiskUsedPct)
	}

	if *mode == "once" {
		runCycle()
		return
	}

	// Kirim sekali saat start, lalu lanjut tiap 1 menit
	runCycle()
	ticker := time.NewTicker(cfg.Interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			runCycle()
		case <-ctx.Done():
			log.Println("shutting down sysmon-agent")
			return
		}
	}
}