package sqlite

import (
	"context"
	"lumipluse-backend/internal/model"
)

// CreateEmailLog 写入一条邮件发送记录。
// created_at 由调用方按 UTC RFC3339 生成，保证与清理窗口的字符串比较口径一致。
func (r *repo) CreateEmailLog(ctx context.Context, e *model.EmailLog) error {
	query := `INSERT INTO EmailLog
		(category, recipient, subject, status, error_message, body, service_id, service_name, incident_id, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	res, err := r.db.ExecContext(ctx, query,
		e.Category, e.Recipient, e.Subject, e.Status, e.ErrorMessage, e.Body,
		e.ServiceID, e.ServiceName, e.IncidentID, e.CreatedAt)
	if err != nil {
		return err
	}
	e.ID, _ = res.LastInsertId()
	return nil
}

// ListEmailLogs 分页查询邮件记录。列表不查询正文，避免一页几十封
// 4000 字正文把响应体撑大；查看正文走 GetEmailLog。
func (r *repo) ListEmailLogs(ctx context.Context, category string, page, limit int) ([]*model.EmailLog, int64, error) {
	where := ""
	args := []any{}
	if category != "" && category != "all" {
		where = " WHERE category = ?"
		args = append(args, category)
	}

	var total int64
	if err := r.db.GetContext(ctx, &total, "SELECT COUNT(*) FROM EmailLog"+where, args...); err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	if offset < 0 {
		offset = 0
	}
	// 先复制一份参数再追加分页，避免 append 复用底层数组把 args 改脏
	listArgs := append(append([]any{}, args...), limit, offset)

	var logs []*model.EmailLog
	query := `SELECT id, category, recipient, subject, status, error_message,
		service_id, service_name, incident_id, created_at
		FROM EmailLog` + where + ` ORDER BY id DESC LIMIT ? OFFSET ?`
	if err := r.db.SelectContext(ctx, &logs, query, listArgs...); err != nil {
		return nil, 0, err
	}
	return logs, total, nil
}

// GetEmailLog 取单封邮件的完整记录（含正文）。
func (r *repo) GetEmailLog(ctx context.Context, id int64) (*model.EmailLog, error) {
	var e model.EmailLog
	if err := r.db.GetContext(ctx, &e, "SELECT * FROM EmailLog WHERE id = ?", id); err != nil {
		return nil, err
	}
	return &e, nil
}

// DeleteOldEmailLogs 清理过期记录。before 为 UTC RFC3339 时间字符串，
// 与 created_at 的存储格式一致，可以直接按字符串比较。
func (r *repo) DeleteOldEmailLogs(ctx context.Context, before string) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM EmailLog WHERE created_at < ?", before)
	return err
}
