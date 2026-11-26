package agy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/SuperYang006/agyuse/internal/i18n"
)

// Bucket is one quota window, such as the Gemini 5-hour limit.
type Bucket struct {
	ID                string    `json:"id"`
	RemainingFraction float64   `json:"remaining_fraction"`
	ResetTime         time.Time `json:"reset_time"`
}

// QueryUsage runs agy's /usage command, which reports the logged-in account's quota
// without spending any, and returns the buckets by ID.
func QueryUsage() (map[string]Bucket, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "agy", "--print", "/usage", "--output-format", "json")
	cmd.Dir = os.TempDir()
	out, runErr := cmd.Output()
	var resp struct {
		Status  string `json:"status"`
		Command struct {
			Data struct {
				Groups []struct {
					Buckets []Bucket `json:"buckets"`
				} `json:"groups"`
			} `json:"data"`
		} `json:"command"`
	}
	if err := json.Unmarshal(out, &resp); err != nil || len(resp.Command.Data.Groups) == 0 {
		if runErr != nil {
			return nil, fmt.Errorf("%s: %w", i18n.T("agy /usage failed", "agy /usage 执行失败"), runErr)
		}
		return nil, errors.New(i18n.T("agy /usage returned no quota (status %q)", "agy /usage 没有返回额度（状态 %q）", resp.Status))
	}
	buckets := map[string]Bucket{}
	for _, g := range resp.Command.Data.Groups {
		for _, b := range g.Buckets {
			buckets[b.ID] = b
		}
	}
	return buckets, nil
}
