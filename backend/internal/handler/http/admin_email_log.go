package http

import (
	"database/sql"
	"errors"
	"lumipluse-backend/internal/model"
	"lumipluse-backend/internal/pkg/utils"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

// AdminListEmailLogs 获取邮件发送记录（分页，可按业务分类筛选）。
//
// category 取 model.EmailCategory* 之一；缺省 / all 表示不过滤，
// 未知分类按「全部」处理，避免前端传错参数时得到一个空列表。
func (h *Handler) AdminListEmailLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	category := strings.TrimSpace(c.DefaultQuery("category", "all"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	if category != "" && category != "all" && !model.IsEmailCategory(category) {
		category = "all"
	}

	logs, total, err := h.Repo.ListEmailLogs(c.Request.Context(), category, page, limit)
	if err != nil {
		utils.Error("list email logs failed: %v", err)
		c.JSON(http.StatusInternalServerError, model.APIResponse{
			Code:    500,
			Message: "获取邮件记录失败",
		})
		return
	}
	// 列表不带正文，这里补空数组避免前端拿到 null
	if logs == nil {
		logs = []*model.EmailLog{}
	}

	totalPage := (total + int64(limit) - 1) / int64(limit)
	if total == 0 {
		totalPage = 0
	}

	c.JSON(http.StatusOK, model.APIResponse{
		Code:    200,
		Message: "ok",
		Data: gin.H{
			"logs":       logs,
			"total":      total,
			"pagination": model.Pagination{Page: page, Limit: limit, TotalPage: totalPage},
		},
	})
}

// AdminGetEmailLog 获取单封邮件的完整记录（含纯文本正文与失败原因）。
func (h *Handler) AdminGetEmailLog(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, model.APIResponse{Code: 400, Message: "无效的ID"})
		return
	}

	log, err := h.Repo.GetEmailLog(c.Request.Context(), id)
	if errors.Is(err, sql.ErrNoRows) {
		c.JSON(http.StatusNotFound, model.APIResponse{Code: 404, Message: "邮件记录不存在"})
		return
	}
	if err != nil {
		utils.Error("get email log %d failed: %v", id, err)
		c.JSON(http.StatusInternalServerError, model.APIResponse{Code: 500, Message: "获取邮件记录失败"})
		return
	}

	c.JSON(http.StatusOK, model.APIResponse{Code: 200, Message: "ok", Data: log})
}
