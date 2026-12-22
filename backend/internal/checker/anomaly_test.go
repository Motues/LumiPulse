package checker

import (
	"context"
	"testing"
	"time"

	"lumipluse-backend/internal/model"
	"lumipluse-backend/internal/pkg/i18n"
)

// 间歇性故障（在线/离线交替）永远达不到连续失败阈值，也必须被识别为不稳定事件，
// 并且抖动期间不能反复创建/解决事件。
func TestUnstableFlappingCreatesSingleIncidentAndRecoversOnlyWhenStable(t *testing.T) {
	repo, db := testRepo(t)
	srv := testServer(t, repo, 1)
	svc := testService(t, repo, "flap.example")
	task := testProbeTask(t, repo, svc.ID, srv.ID, 5)

	hc := newTestChecker(repo, false, 4)

	// 交替 5 次探测：3 次失败 / 2 次成功，连续失败始终只有 1 次。
	for i := 0; i < 5; i++ {
		feedEvery(t, hc, svc, task, i%2 == 1, 1, time.Minute)
	}

	incidents := allIncidents(t, repo)
	if len(incidents) != 1 {
		t.Fatalf("expected 1 unstable incident, got %d", len(incidents))
	}
	inc := incidents[0]
	if inc.Title != i18n.Current().IncidentUnstableTitle(svc.Name) {
		t.Fatalf("unexpected unstable title: %q", inc.Title)
	}
	if inc.Status == "resolved" {
		t.Fatalf("incident should still be active while flapping")
	}

	// 继续抖动：失败与成功交替，不应产生新事件，也不能提前恢复。
	for i := 0; i < 6; i++ {
		feedEvery(t, hc, svc, task, i%2 == 0, 1, time.Minute)
	}
	if got := len(allIncidents(t, repo)); got != 1 {
		t.Fatalf("flapping reopened incidents: got %d incidents", got)
	}
	reloaded, err := repo.GetIncident(context.Background(), inc.ID)
	if err != nil {
		t.Fatalf("reload incident: %v", err)
	}
	if reloaded.Status == "resolved" {
		t.Fatalf("flapping should not resolve the incident")
	}

	// 连续稳定 9 分钟（9 次成功）：仍不足默认 10 分钟恢复窗口。
	feedEvery(t, hc, svc, task, true, 9, time.Minute)
	reloaded, _ = repo.GetIncident(context.Background(), inc.ID)
	if reloaded.Status == "resolved" {
		t.Fatalf("incident resolved before recovery stability window elapsed")
	}

	// 第 10 分钟满足恢复窗口，事件解决且只产生一次恢复记录。
	feedEvery(t, hc, svc, task, true, 1, time.Minute)
	reloaded, _ = repo.GetIncident(context.Background(), inc.ID)
	if reloaded.Status != "resolved" {
		t.Fatalf("incident should resolve after stable window, status=%s", reloaded.Status)
	}
	if n := countUpdates(t, db, "resolved"); n != 1 {
		t.Fatalf("expected exactly 1 resolved update, got %d", n)
	}

	// 继续健康探测不重复发恢复。
	feedEvery(t, hc, svc, task, true, 10, time.Minute)
	if n := countUpdates(t, db, "resolved"); n != 1 {
		t.Fatalf("recovery notification repeated: %d", n)
	}
}

// 连续失败快速通道仍保持「服务异常」语义；只有短时间失败率高才标记为不稳定。
func TestConsecutiveFailuresKeepNormalIncidentTitle(t *testing.T) {
	repo, _ := testRepo(t)
	srv := testServer(t, repo, 1)
	svc := testService(t, repo, "down.example")
	task := testProbeTask(t, repo, svc.ID, srv.ID, 5)

	hc := newTestChecker(repo, false, 4)
	feedEvery(t, hc, svc, task, false, 5, time.Minute)

	incidents := allIncidents(t, repo)
	if len(incidents) != 1 {
		t.Fatalf("expected 1 incident, got %d", len(incidents))
	}
	if incidents[0].Title != i18n.Current().IncidentTitle(svc.Name) {
		t.Fatalf("consecutive outage should keep normal title, got %q", incidents[0].Title)
	}
	if incidents[0].Impact != "major" {
		t.Fatalf("default impact should be major when settings DB is absent, got %s", incidents[0].Impact)
	}
}

// 窗口内失败次数/失败率不达标时不得仅凭少量样本误报。
func TestUnstableWindowRequiresEnoughFailures(t *testing.T) {
	cfg := anomalyConfig{Enabled: true, Window: 10 * time.Minute, MinSamples: 5, MinFailures: 3, FailurePercent: 30, RecoveryWindow: 10 * time.Minute}
	svc := &model.Service{Interval: 60}
	st := &probeTaskState{}
	now := time.Now()
	appendProbeOutcome(st, now.Add(-4*time.Minute), false, cfg.Window)
	appendProbeOutcome(st, now.Add(-3*time.Minute), true, cfg.Window)
	appendProbeOutcome(st, now.Add(-2*time.Minute), false, cfg.Window)
	appendProbeOutcome(st, now.Add(-1*time.Minute), true, cfg.Window)
	appendProbeOutcome(st, now, true, cfg.Window)
	if cfg.unstableTrigger(st, svc, now) {
		t.Fatalf("2 failures out of 5 samples should not trigger unstable detection")
	}
}
