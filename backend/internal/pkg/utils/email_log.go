package utils

import (
	"html"
	"regexp"
	"strings"
	"time"

	"lumipluse-backend/internal/model"
)

// MailMeta 描述一封邮件的来源信息，供邮件记录（管理端「邮件管理」页）使用。
// 零值表示未分类：投递后仍会落库，分类记为 model.EmailCategoryOther。
type MailMeta struct {
	Category    string
	ServiceID   int64
	ServiceName string
	IncidentID  int64
	// PlainBody 纯文本正文。HTML 邮件的正文在入库前会被转换成纯文本；
	// 调用方如果本来就有纯文本版本（如告警模板），直接传入可以保留原始排版。
	PlainBody string
}

// emailBodyMaxRunes 入库正文的最大字符数。正文只用于后台查看，
// 截断可以避免长报告把数据库和列表响应撑大。
const emailBodyMaxRunes = 4000

// EmailLogSink 由 main 注入，把一次投递结果落库。
// utils 不直接依赖仓储层，避免 pkg 层反向依赖；为 nil 时（单元测试等）静默跳过。
var EmailLogSink func(*model.EmailLog) error

// SetEmailLogSink 注册邮件记录写入函数。必须在检查器与 HTTP 服务启动前调用。
func SetEmailLogSink(fn func(*model.EmailLog) error) {
	EmailLogSink = fn
}

// recordEmail 把一次投递结果写入邮件记录。
// 记录失败只写日志，绝不影响发信本身（邮件已经发出去了）。
func recordEmail(meta MailMeta, to, subject, body string, isHTML bool, sendErr error) {
	if EmailLogSink == nil {
		return
	}

	category := strings.TrimSpace(meta.Category)
	if category == "" {
		category = model.EmailCategoryOther
	}

	text := meta.PlainBody
	if text == "" {
		if isHTML {
			text = htmlToText(body)
		} else {
			text = body
		}
	}

	rec := &model.EmailLog{
		Category:    category,
		Recipient:   strings.TrimSpace(to),
		Subject:     subject,
		Status:      model.EmailStatusSent,
		Body:        truncateRunes(text, emailBodyMaxRunes),
		ServiceID:   meta.ServiceID,
		ServiceName: meta.ServiceName,
		IncidentID:  meta.IncidentID,
		CreatedAt:   time.Now().UTC().Format("2006-01-02T15:04:05Z"),
	}
	if sendErr != nil {
		rec.Status = model.EmailStatusFailed
		rec.ErrorMessage = sendErr.Error()
	}

	if err := EmailLogSink(rec); err != nil {
		Info("failed to record email log for %s: %v", rec.Recipient, err)
	}
}

// htmlBlockBreakPattern 把常见的块级标签换成换行，避免转纯文本后正文连成一行。
var htmlBlockBreakPattern = regexp.MustCompile(`(?i)<br\s*/?>|</(?:p|div|tr|td|th|li|h[1-6]|table)>`)

// htmlTagPattern 匹配剩余的 HTML 标签。本项目自产的邮件模板不含带 ">" 的属性值，
// 因此这里不需要完整的 HTML 解析器。
var htmlTagPattern = regexp.MustCompile(`(?s)<[^>]*>`)

// htmlToText 把邮件 HTML 转成便于阅读的纯文本：
// 块级标签变换行、去掉标签、还原实体，再压缩连续空行。
func htmlToText(s string) string {
	s = htmlBlockBreakPattern.ReplaceAllString(s, "\n")
	s = htmlTagPattern.ReplaceAllString(s, "")
	s = html.UnescapeString(s)

	var out []string
	blank := false
	for _, line := range strings.Split(s, "\n") {
		line = strings.TrimSpace(strings.ReplaceAll(line, "\u00a0", " "))
		if line == "" {
			// 只保留一个空行，并去掉首尾空行
			if blank || len(out) == 0 {
				continue
			}
			blank = true
			out = append(out, "")
			continue
		}
		blank = false
		out = append(out, line)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

// truncateRunes 按字符（而不是字节）截断，避免把中文截成半个 UTF-8 序列。
func truncateRunes(s string, max int) string {
	r := []rune(s)
	if len(r) <= max {
		return s
	}
	return string(r[:max]) + "…"
}
