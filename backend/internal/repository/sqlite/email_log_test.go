package sqlite

import (
	"context"
	"testing"

	"lumipluse-backend/internal/model"
)

// 邮件记录的仓储层测试：分页、分类筛选、列表不返回正文、过期清理。

func newTestEmailLog(t *testing.T, r *repo, category, recipient, subject, status, createdAt string) *model.EmailLog {
	t.Helper()

	e := &model.EmailLog{
		Category:     category,
		Recipient:    recipient,
		Subject:      subject,
		Status:       status,
		ErrorMessage: "",
		Body:         "正文-" + subject,
		ServiceID:    1,
		ServiceName:  "API",
		IncidentID:   2,
		CreatedAt:    createdAt,
	}
	if err := r.CreateEmailLog(context.Background(), e); err != nil {
		t.Fatalf("create email log: %v", err)
	}
	if e.ID == 0 {
		t.Fatalf("expected inserted id, got 0")
	}
	return e
}

func TestEmailLogListFilterAndPagination(t *testing.T) {
	r, _ := newTestRepo(t)
	ctx := context.Background()

	newTestEmailLog(t, r, model.EmailCategoryAlert, "a@example.com", "alert-1", model.EmailStatusSent, "2026-12-01T00:00:00Z")
	alertFailed := newTestEmailLog(t, r, model.EmailCategoryAlert, "b@example.com", "alert-2", model.EmailStatusFailed, "2026-12-02T00:00:00Z")
	newTestEmailLog(t, r, model.EmailCategoryTest, "c@example.com", "test-1", model.EmailStatusSent, "2026-12-03T00:00:00Z")

	// 全部：按 id 倒序，且列表不返回正文
	all, total, err := r.ListEmailLogs(ctx, "all", 1, 2)
	if err != nil {
		t.Fatalf("list all: %v", err)
	}
	if total != 3 {
		t.Fatalf("total = %d, want 3", total)
	}
	if len(all) != 2 {
		t.Fatalf("page size = %d, want 2", len(all))
	}
	if all[0].Subject != "test-1" || all[1].Subject != "alert-2" {
		t.Fatalf("unexpected order: %q, %q", all[0].Subject, all[1].Subject)
	}
	for _, e := range all {
		if e.Body != "" {
			t.Fatalf("list should not return body, got %q", e.Body)
		}
	}

	// 分类筛选
	alerts, alertTotal, err := r.ListEmailLogs(ctx, model.EmailCategoryAlert, 1, 10)
	if err != nil {
		t.Fatalf("list alert: %v", err)
	}
	if alertTotal != 2 || len(alerts) != 2 {
		t.Fatalf("alert logs = %d/%d, want 2/2", len(alerts), alertTotal)
	}
	for _, e := range alerts {
		if e.Category != model.EmailCategoryAlert {
			t.Fatalf("unexpected category %q", e.Category)
		}
	}

	none, noneTotal, err := r.ListEmailLogs(ctx, model.EmailCategoryMaintenance, 1, 10)
	if err != nil {
		t.Fatalf("list maintenance: %v", err)
	}
	if noneTotal != 0 || len(none) != 0 {
		t.Fatalf("maintenance logs = %d/%d, want 0/0", len(none), noneTotal)
	}

	// 详情带正文
	detail, err := r.GetEmailLog(ctx, alertFailed.ID)
	if err != nil {
		t.Fatalf("get email log: %v", err)
	}
	if detail.Subject != "alert-2" || detail.Body != "正文-alert-2" {
		t.Fatalf("unexpected detail: %+v", detail)
	}
	if detail.ErrorMessage != "" {
		t.Fatalf("unexpected error message: %q", detail.ErrorMessage)
	}
}

func TestDeleteOldEmailLogs(t *testing.T) {
	r, _ := newTestRepo(t)
	ctx := context.Background()

	old := newTestEmailLog(t, r, model.EmailCategoryTest, "old@example.com", "old", model.EmailStatusSent, "2020-01-01T00:00:00Z")
	recent := newTestEmailLog(t, r, model.EmailCategoryTest, "new@example.com", "new", model.EmailStatusSent, "2026-12-01T00:00:00Z")

	if err := r.DeleteOldEmailLogs(ctx, "2026-01-01T00:00:00Z"); err != nil {
		t.Fatalf("delete old email logs: %v", err)
	}

	if _, err := r.GetEmailLog(ctx, old.ID); err == nil {
		t.Fatalf("old email log should be deleted")
	}
	if _, err := r.GetEmailLog(ctx, recent.ID); err != nil {
		t.Fatalf("recent email log should remain: %v", err)
	}
}
