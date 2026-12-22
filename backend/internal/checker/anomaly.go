package checker

import (
	"context"
	"strconv"
	"strings"
	"time"

	"lumipluse-backend/internal/model"
	"lumipluse-backend/internal/pkg/utils"
)

// 抖动 / 不稳定异常检测相关设置项（系统设置中可调，读取走内存缓存）。
const (
	settingAnomalyEnabled        = "anomaly_detection_enabled"
	settingAnomalyWindowMinutes  = "anomaly_window_minutes"
	settingAnomalyMinSamples     = "anomaly_min_samples"
	settingAnomalyMinFailures    = "anomaly_min_failures"
	settingAnomalyFailurePercent = "anomaly_failure_threshold_percent"
	settingAnomalyRecoveryMin    = "anomaly_recovery_minutes"
)

// 默认值与产品方案保持一致：10 分钟窗口、至少 5 个样本、
// 失败次数 >= 3 且失败率 >= 30% 触发，最近 10 分钟无失败才判定稳定恢复。
const (
	defaultAnomalyWindowMinutes  = 10
	defaultAnomalyMinSamples     = 5
	defaultAnomalyMinFailures    = 3
	defaultAnomalyFailurePercent = 30
	defaultAnomalyRecoveryMin    = 10
	maxAnomalyWindowMinutes      = 24 * 60
)

// anomalyConfig 滑动窗口异常检测配置。
type anomalyConfig struct {
	Enabled        bool
	Window         time.Duration
	MinSamples     int
	MinFailures    int
	FailurePercent float64
	RecoveryWindow time.Duration
}

// probeOutcome 单次探测结果（只用于滑动窗口，不持久化）。
type probeOutcome struct {
	at time.Time
	up bool
}

// incidentReason 自动事件触发原因：连续失败快速通道，或短时间失败率过高。
type incidentReason int

const (
	incidentReasonConsecutive incidentReason = iota
	incidentReasonUnstable
)

func settingInt(key string, def, min, max int) int {
	raw := strings.TrimSpace(utils.GetSetting(key))
	if raw == "" {
		return def
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return def
	}
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

// loadAnomalyConfig 读取异常检测配置并做安全范围钳制，避免脏设置导致
// 窗口过大（每次探测查大量历史）或阈值不可能命中。
func loadAnomalyConfig() anomalyConfig {
	enabled := true
	switch strings.ToLower(strings.TrimSpace(utils.GetSetting(settingAnomalyEnabled))) {
	case "false", "0", "off", "no":
		enabled = false
	}

	windowMin := settingInt(settingAnomalyWindowMinutes, defaultAnomalyWindowMinutes, 1, maxAnomalyWindowMinutes)
	minSamples := settingInt(settingAnomalyMinSamples, defaultAnomalyMinSamples, 1, 1000)
	minFailures := settingInt(settingAnomalyMinFailures, defaultAnomalyMinFailures, 1, 10000)
	failPercent := settingInt(settingAnomalyFailurePercent, defaultAnomalyFailurePercent, 1, 100)
	recoveryMin := settingInt(settingAnomalyRecoveryMin, defaultAnomalyRecoveryMin, 1, maxAnomalyWindowMinutes)

	return anomalyConfig{
		Enabled:        enabled,
		Window:         time.Duration(windowMin) * time.Minute,
		MinSamples:     minSamples,
		MinFailures:    minFailures,
		FailurePercent: float64(failPercent),
		RecoveryWindow: time.Duration(recoveryMin) * time.Minute,
	}
}

// triggerWindow 返回服务实际使用的检测窗口：探测间隔较长时自动放宽到
// 至少能容纳 MinSamples 个样本，避免慢探测服务永远凑不够样本。
func (c anomalyConfig) triggerWindow(svc *model.Service) time.Duration {
	w := c.Window
	if need := time.Duration(c.MinSamples) * probeInterval(svc); w < need {
		w = need
	}
	if max := time.Duration(maxAnomalyWindowMinutes) * time.Minute; w > max {
		w = max
	}
	return w
}

// recoveryWindow 返回恢复稳定窗口：既满足配置的最短稳定时间，也至少覆盖
// resolveAfterSuccesses 个探测间隔（慢探测服务不能靠几次快速成功提前恢复）。
func (c anomalyConfig) recoveryWindow(svc *model.Service) time.Duration {
	w := c.RecoveryWindow
	if need := time.Duration(resolveAfterSuccesses) * probeInterval(svc); w < need {
		w = need
	}
	if max := time.Duration(maxAnomalyWindowMinutes) * time.Minute; w > max {
		w = max
	}
	return w
}

// appendProbeOutcome 把本次探测结果加入窗口并清理窗口外的旧样本。
// 失败时记录 lastFailureAt，供恢复滞回判断使用。
func appendProbeOutcome(st *probeTaskState, now time.Time, up bool, window time.Duration) {
	cutoff := now.Add(-window)
	if len(st.outcomes) > 0 {
		keep := st.outcomes[:0]
		for _, o := range st.outcomes {
			if !o.at.Before(cutoff) {
				keep = append(keep, o)
			}
		}
		st.outcomes = keep
	}
	st.outcomes = append(st.outcomes, probeOutcome{at: now, up: up})
	if len(st.outcomes) > 10000 {
		st.outcomes = append([]probeOutcome(nil), st.outcomes[len(st.outcomes)-10000:]...)
	}
	if !up {
		st.lastFailureAt = now
	}
}

// windowStats 返回窗口内样本数与失败数。
func windowStats(outcomes []probeOutcome, now time.Time, window time.Duration) (samples, failures int) {
	cutoff := now.Add(-window)
	for _, o := range outcomes {
		if o.at.Before(cutoff) || o.at.After(now) {
			continue
		}
		samples++
		if !o.up {
			failures++
		}
	}
	return samples, failures
}

// unstableTrigger 判断窗口内是否出现「短时间失败率过高」的不稳定特征。
func (c anomalyConfig) unstableTrigger(st *probeTaskState, svc *model.Service, now time.Time) bool {
	if !c.Enabled || st == nil {
		return false
	}
	samples, failures := windowStats(st.outcomes, now, c.triggerWindow(svc))
	if samples < c.MinSamples || failures < c.MinFailures {
		return false
	}
	return float64(failures)/float64(samples)*100 >= c.FailurePercent
}

// stableForRecovery 判断服务是否已经稳定足够久。
// 未开启异常检测时保持旧的「连续成功 N 次即恢复」行为。
func (c anomalyConfig) stableForRecovery(st *probeTaskState, svc *model.Service, now time.Time) bool {
	if !c.Enabled || st == nil || st.lastFailureAt.IsZero() {
		return true
	}
	return now.Sub(st.lastFailureAt) >= c.recoveryWindow(svc)
}

// loadProbeOutcomes 从最近心跳恢复滑动窗口（进程重启后内存状态丢失）。
// 只读取窗口内且严格早于当前探测时刻的心跳，避免把当前这次探测重复计入。
func (hc *HealthChecker) loadProbeOutcomes(ctx context.Context, svc *model.Service, now time.Time, window time.Duration) ([]probeOutcome, time.Time) {
	if hc.repo == nil || svc == nil {
		return nil, time.Time{}
	}
	from := now.Add(-window).UTC().Format("2006-01-02T15:04:05Z")
	to := now.UTC().Format("2006-01-02T15:04:05Z")
	heartbeats, err := hc.repo.GetServiceHeartbeatsBetween(ctx, svc.ID, from, to)
	if err != nil {
		return nil, time.Time{}
	}
	outcomes := make([]probeOutcome, 0, len(heartbeats))
	var lastFailure time.Time
	cutoff := now.Add(-window)
	for _, hb := range heartbeats {
		if hb == nil {
			continue
		}
		at, err := time.Parse(time.RFC3339, hb.CreatedAt)
		if err != nil {
			continue
		}
		if at.Before(cutoff) || !at.Before(now) {
			continue
		}
		up := svc.MatchesExpectStatus(hb.Status)
		outcomes = append(outcomes, probeOutcome{at: at, up: up})
		if !up && (lastFailure.IsZero() || at.After(lastFailure)) {
			lastFailure = at
		}
	}
	return outcomes, lastFailure
}
