// Package plan holds helpers for pricing tier limits and the factory
// defaults of the three tiers. The real values live in the cloud database and
// are edited by the super admin; Defaults only seeds a fresh install and the
// local development store.
package plan

import (
	"fmt"
	"sort"

	"volley/backend/models"
)

// Unlimited marks a limit that is switched off.
const Unlimited = -1

// Under reports whether used is still below max. Unlimited always passes and
// zero means the feature is not part of the plan.
func Under(used int64, max int) bool {
	if max == Unlimited {
		return true
	}
	return used < int64(max)
}

// Enabled reports whether a numeric allowance is available at all.
func Enabled(max int) bool { return max == Unlimited || max > 0 }

// MB converts a megabyte limit to bytes. Unlimited stays Unlimited (-1).
func MB(mb int) int64 {
	if mb == Unlimited {
		return Unlimited
	}
	return int64(mb) << 20
}

// RegionAllowed reports whether the plan includes a region slug.
func RegionAllowed(l models.PlanLimits, slug string) bool {
	for _, r := range l.Regions {
		if r == "*" || r == slug {
			return true
		}
	}
	return false
}

// Validate checks values an admin typed in. Every number must be -1
// (unlimited) or zero and above.
func Validate(l models.PlanLimits) error {
	nums := map[string]int{
		"max_tunnels": l.MaxTunnels, "max_reserved_names": l.MaxReservedNames,
		"requests_per_minute": l.RequestsPerMinute, "requests_per_day": l.RequestsPerDay,
		"bandwidth_mb_per_day": l.BandwidthMBPerDay, "max_body_mb": l.MaxBodyMB,
		"max_timeout_sec": l.MaxTimeoutSec, "idle_timeout_min": l.IdleTimeoutMin,
		"max_session_hours": l.MaxSessionHours, "worker_runs_per_day": l.WorkerRunsPerDay,
		"worker_max_requests": l.WorkerMaxRequests, "worker_concurrency": l.WorkerConcurrency,
		"data_retention_days": l.DataRetentionDays, "sync_storage_mb": l.SyncStorageMB,
	}
	keys := make([]string, 0, len(nums))
	for k := range nums {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		if nums[k] < Unlimited {
			return fmt.Errorf("%s must be -1 (unlimited) or at least 0", k)
		}
	}
	return nil
}

// Defaults returns the factory limits of the three tiers by slug.
func Defaults() map[string]models.PlanLimits {
	return map[string]models.PlanLimits{
		"free": {
			MaxTunnels: 1, MaxReservedNames: 0, CustomSubdomain: false,
			RequestsPerMinute: 30, RequestsPerDay: 1000, BandwidthMBPerDay: 100,
			MaxBodyMB: 5, MaxTimeoutSec: 30, IdleTimeoutMin: 30, MaxSessionHours: 2,
			AccessRules: false, Regions: []string{"fra"},
			WorkerRunsPerDay: 5, WorkerMaxRequests: 3, WorkerConcurrency: 1,
			DataRetentionDays: 1, CloudSync: true, SyncStorageMB: 25,
		},
		"pro": {
			MaxTunnels: 3, MaxReservedNames: 2, CustomSubdomain: true,
			RequestsPerMinute: 120, RequestsPerDay: 20000, BandwidthMBPerDay: 2048,
			MaxBodyMB: 25, MaxTimeoutSec: 120, IdleTimeoutMin: 240, MaxSessionHours: 24,
			AccessRules: true, Regions: []string{"fra", "iad", "sin"},
			WorkerRunsPerDay: 200, WorkerMaxRequests: 20, WorkerConcurrency: 4,
			DataRetentionDays: 14, CloudSync: true, SyncStorageMB: 500,
		},
		"scale": {
			MaxTunnels: 10, MaxReservedNames: 10, CustomSubdomain: true,
			RequestsPerMinute: 600, RequestsPerDay: 200000, BandwidthMBPerDay: 20480,
			MaxBodyMB: 100, MaxTimeoutSec: 300, IdleTimeoutMin: Unlimited, MaxSessionHours: Unlimited,
			AccessRules: true, Regions: []string{"*"},
			WorkerRunsPerDay: 2000, WorkerMaxRequests: 100, WorkerConcurrency: 16,
			DataRetentionDays: 90, CloudSync: true, SyncStorageMB: 5120,
		},
	}
}
