package http

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"lumipluse-backend/internal/model"
	"lumipluse-backend/internal/repository/sqlite"

	"github.com/jmoiron/sqlx"
)

func timelineTestRepo(t *testing.T) (*Handler, *sqlx.DB) {
	t.Helper()
	dsn := "file:" + filepath.Join(t.TempDir(), "test.db") + "?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(1)"
	db, err := sqlx.Connect("sqlite", dsn)
	if err != nil {
		t.Fatalf("connect test db: %v", err)
	}
	t.Cleanup(func() { db.Close() })
	if err := sqlite.InitSchema(db); err != nil {
		t.Fatalf("init schema: %v", err)
	}
	repo := sqlite.NewRepository(db)
	return &Handler{Repo: repo}, db
}

func timelineTestService(t *testing.T, h *Handler, name string) *model.Service {
	t.Helper()
	svc := &model.Service{Name: name, URL: "http://" + name, Type: "http", Interval: 60, IsActive: true}
	if err := h.Repo.CreateService(context.Background(), svc); err != nil {
		t.Fatalf("create service: %v", err)
	}
	return svc
}

func TestBuildServiceTimelinesMergesIntervalsAndMaintenance(t *testing.T) {
	h, db := timelineTestRepo(t)
	svc1 := timelineTestService(t, h, "svc-1")
	svc2 := timelineTestService(t, h, "svc-2")

	start := time.Date(2026, 12, 18, 14, 0, 0, 0, time.UTC)
	at := func(m int) time.Time { return start.Add(time.Duration(m) * time.Minute) }
	insertIncident := func(svcID int64, title, impact, status string, created time.Time, resolved *time.Time, parentID *int64) int64 {
		affected := ""
		resolvedVal := interface{}(nil)
		if resolved != nil {
			resolvedVal = resolved.UTC().Format(time.RFC3339)
		}
		parentVal := interface{}(nil)
		if parentID != nil {
			parentVal = *parentID
		}
		result, err := db.Exec(`INSERT INTO Incident (public_hash, service_id, title, impact, status, affected_services, parent_id, resolved_at, created_at, updated_at)
			VALUES (lower(hex(randomblob(16))), ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			svcID, title, impact, status, affected, parentVal, resolvedVal, created.UTC().Format(time.RFC3339), created.UTC().Format(time.RFC3339))
		if err != nil {
			t.Fatalf("insert incident: %v", err)
		}
		id, _ := result.LastInsertId()
		return id
	}

	rootEnd := at(10)
	rootID := insertIncident(svc1.ID, "root", "major", "resolved", at(0), &rootEnd, nil)
	// 主事件 affected_services 取并集
	if _, err := db.Exec(`UPDATE Incident SET affected_services = ? WHERE id = ?`, "1,2", rootID); err != nil {
		t.Fatalf("update affected: %v", err)
	}
	child1End := at(5)
	insertIncident(svc2.ID, "child-1", "critical", "resolved", at(2), &child1End, &rootID)
	child2End := at(8)
	insertIncident(svc2.ID, "child-2", "minor", "resolved", at(4), &child2End, &rootID)

	// 维护窗口 14:03~14:06 覆盖 svc2，应优先显示为 maintenance。
	if _, err := db.Exec(`INSERT INTO Maintenance (title, description, scheduled_start, scheduled_end, status, affected_services, created_at)
		VALUES ('maint', '', ?, ?, 'completed', '2', datetime('now'))`,
		at(3).UTC().Format(time.RFC3339), at(6).UTC().Format(time.RFC3339)); err != nil {
		t.Fatalf("insert maintenance: %v", err)
	}

	root, err := h.Repo.GetIncident(context.Background(), rootID)
	if err != nil {
		t.Fatalf("load root: %v", err)
	}
	timelines := h.buildServiceTimelines(context.Background(), root)
	if len(timelines) != 2 {
		t.Fatalf("expected 2 service timelines, got %d", len(timelines))
	}

	svc2Timeline := findTimeline(timelines, svc2.ID)
	if svc2Timeline == nil {
		t.Fatalf("missing svc2 timeline")
	}
	wantStatuses := []string{"operational", "outage", "maintenance", "degraded", "operational"}
	if len(svc2Timeline.Segments) != len(wantStatuses) {
		t.Fatalf("svc2 segment count = %d, want %d: %+v", len(svc2Timeline.Segments), len(wantStatuses), svc2Timeline.Segments)
	}
	for i, want := range wantStatuses {
		if svc2Timeline.Segments[i].Status != want {
			t.Fatalf("svc2 segment %d status = %s, want %s", i, svc2Timeline.Segments[i].Status, want)
		}
	}
	// 同一服务的两个子事件区间合并后不应产生重叠段，总时长覆盖整个主事件范围。
	if svc2Timeline.Start != at(0).UTC().Format(time.RFC3339) || svc2Timeline.End != at(10).UTC().Format(time.RFC3339) {
		t.Fatalf("svc2 timeline range mismatch: %s ~ %s", svc2Timeline.Start, svc2Timeline.End)
	}

	svc1Timeline := findTimeline(timelines, svc1.ID)
	if svc1Timeline == nil || len(svc1Timeline.Segments) != 1 || svc1Timeline.Segments[0].Status != "degraded" {
		t.Fatalf("svc1 timeline should be degraded for whole incident: %+v", svc1Timeline)
	}
}

func findTimeline(list []*model.ServiceTimeline, serviceID int64) *model.ServiceTimeline {
	for _, tl := range list {
		if tl != nil && tl.ServiceID == serviceID {
			return tl
		}
	}
	return nil
}
