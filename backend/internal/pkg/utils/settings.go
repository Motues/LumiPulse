package utils

import (
	"encoding/json"
	"fmt"
	"net"
	"strings"
	"sync"

	"github.com/jmoiron/sqlx"
	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

const (
	DefaultAdminName     = "lumi"
	DefaultAdminPassword = "lumi"
)

var (
	settingsDB   *sqlx.DB
	settingsOnce sync.Once

	// 设置项内存缓存：设置读取非常频繁（CORS 中间件每个请求都会读），
	// 全部落库会带来大量无谓查询；写入时同步失效。
	settingsMu    sync.RWMutex
	settingsCache = make(map[string]string)
	settingsReady bool
)

func InitSettingsDB(db *sqlx.DB) {
	settingsOnce.Do(func() {
		settingsDB = db
	})
}

func GetSetting(key string) string {
	if settingsDB == nil {
		return ""
	}

	settingsMu.RLock()
	if settingsReady {
		v, ok := settingsCache[key]
		settingsMu.RUnlock()
		if ok {
			return v
		}
		// 缓存已就绪但没有该键，说明确实为空，无需再查库
		return ""
	}
	settingsMu.RUnlock()

	return loadSettingFromDB(key)
}

// loadSettingFromDB 直接读库（仅用于缓存未就绪或主动回填）
func loadSettingFromDB(key string) string {
	var value string
	if err := settingsDB.Get(&value, "SELECT value FROM Settings WHERE key = ?", key); err != nil {
		return ""
	}
	return value
}

// WarmupSettings 启动时把全部设置读进内存
func WarmupSettings() {
	if settingsDB == nil {
		return
	}

	type row struct {
		Key   string `db:"key"`
		Value string `db:"value"`
	}
	var rows []row
	if err := settingsDB.Select(&rows, "SELECT key, value FROM Settings"); err != nil {
		return
	}

	settingsMu.Lock()
	defer settingsMu.Unlock()
	settingsCache = make(map[string]string, len(rows))
	for _, r := range rows {
		settingsCache[r.Key] = r.Value
	}
	settingsReady = true
}

func SetSetting(key, value string) error {
	if settingsDB == nil {
		return fmt.Errorf("settings DB not initialized")
	}
	_, err := settingsDB.Exec(
		`INSERT INTO Settings (key, value, updated_at) VALUES (?, ?, datetime('now'))
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		key, value,
	)
	if err != nil {
		return err
	}

	settingsMu.Lock()
	if settingsReady {
		settingsCache[key] = value
	}
	settingsMu.Unlock()
	return nil
}

func GetAllSettings() map[string]string {
	result := make(map[string]string)
	if settingsDB == nil {
		return result
	}

	settingsMu.RLock()
	if settingsReady {
		for k, v := range settingsCache {
			result[k] = v
		}
		settingsMu.RUnlock()
		return result
	}
	settingsMu.RUnlock()

	type row struct {
		Key   string `db:"key"`
		Value string `db:"value"`
	}

	var rows []row
	if err := settingsDB.Select(&rows, "SELECT key, value FROM Settings"); err != nil {
		return result
	}

	for _, r := range rows {
		result[r.Key] = r.Value
	}
	return result
}

func IsDefaultAdmin() bool {
	return GetSetting("password_changed") != "true"
}

func CheckAdminCredentials(name, password string) bool {
	dbName := GetSetting("admin_name")
	dbPass := GetSetting("admin_password")

	if dbName != "" && dbPass != "" {
		// bcrypt hash 检测
		if len(dbPass) > 0 && dbPass[0] == '$' {
			// 用户名同样必须匹配，否则任意用户名 + 正确密码都能登录
			if name != dbName {
				return false
			}
			err := bcrypt.CompareHashAndPassword([]byte(dbPass), []byte(password))
			return err == nil
		}
		// 明文兼容 + 自动升级为 hash
		if name == dbName && password == dbPass {
			hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
			if err == nil {
				SetSetting("admin_password", string(hashed))
			}
			return true
		}
		return false
	}

	cfgName := DefaultAdminName
	cfgPass := DefaultAdminPassword

	return name == cfgName && password == cfgPass
}

func ChangeAdminPassword(name, password string) error {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}
	if err := SetSetting("admin_name", name); err != nil {
		return err
	}
	if err := SetSetting("admin_password", string(hashed)); err != nil {
		return err
	}
	if err := SetSetting("password_changed", "true"); err != nil {
		return err
	}
	return nil
}

func IsEmailEnabled() bool {
	enabled := GetSetting("email_enabled")
	return enabled != "false"
}

// DefaultIncidentImpact 返回新建事件（含自动创建）使用的默认影响等级。
// 设置值非法或未配置时退回 major，保持自动事件的历史默认行为。
func DefaultIncidentImpact() string {
	switch strings.ToLower(strings.TrimSpace(GetSetting("default_incident_impact"))) {
	case "minor":
		return "minor"
	case "major":
		return "major"
	case "critical":
		return "critical"
	default:
		return "major"
	}
}

func GetTemplate(key, fallback string) string {
	t := GetSetting(key)
	if t == "" {
		return fallback
	}
	return t
}

// CheckIPBlacklist 检查 IP 是否在黑名单中（支持 CIDR）
func CheckIPBlacklist(ip string) bool {
	raw := GetSetting("ip_blacklist")
	if raw == "" {
		return false
	}
	var list []string
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		return false
	}
	for _, entry := range list {
		if entry == ip {
			return true
		}
		if _, cidr, err := net.ParseCIDR(entry); err == nil {
			if cidr.Contains(net.ParseIP(ip)) {
				return true
			}
		}
	}
	return false
}

// CheckEmailBlacklist 检查邮箱是否在黑名单中
func CheckEmailBlacklist(email string) bool {
	raw := GetSetting("email_blacklist")
	if raw == "" {
		return false
	}
	var list []string
	if err := json.Unmarshal([]byte(raw), &list); err != nil {
		return false
	}
	for _, entry := range list {
		if entry == email {
			return true
		}
	}
	return false
}

// GetCommentStatus 根据设置返回评论状态（pending/approved）
func GetCommentStatus() string {
	val := GetSetting("comment_auto_approve")
	if val == "false" {
		return "pending"
	}
	return "approved"
}
