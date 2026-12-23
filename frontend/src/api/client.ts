import type { ApiResponse } from './types'
import { t } from '../composables/useI18n'

const BASE = '/api/v1'

function getToken(): string | null {
  return localStorage.getItem('token')
}

async function request<T>(
  method: string,
  path: string,
  body?: any,
  auth = false,
): Promise<T> {
  const headers: Record<string, string> = {
    'Content-Type': 'application/json',
  }
  if (auth) {
    const token = getToken()
    if (token) headers['Authorization'] = `Bearer ${token}`
  }

  const res = await fetch(`${BASE}${path}`, {
    method,
    headers,
    body: body ? JSON.stringify(body) : undefined,
  })

  // Token invalid — redirect to login (skip if already there)
  if (res.status === 401 && auth && !['/', '/login'].includes(window.location.pathname)) {
    localStorage.removeItem('token')
    window.location.href = '/login'
    throw new Error('Token expired')
  }

  // 后端可能返回空 body（如未知接口）或 HTML（反代错误页），
  // 直接 res.json() 会抛出难以理解的解析错误，这里统一转成友好提示。
  const raw = await res.text()
  if (!raw) {
    throw new Error(res.ok ? t('common.emptyResponse') : t('common.requestFailedWithStatus', { status: res.status }))
  }

  let json: any
  try {
    json = JSON.parse(raw)
  } catch {
    throw new Error(t('common.unexpectedResponse'))
  }

  if (typeof json?.code === 'number' && json.code >= 400) {
    throw new Error(json.message || t('common.requestFailed'))
  }
  if (!res.ok) {
    throw new Error(json?.message || t('common.requestFailedWithStatus', { status: res.status }))
  }
  return json as T
}

export const api = {
  // Public
  getSummary: () => request<ApiResponse<import('./types').SummaryResponse>>('GET', '/summary'),
  // 公开服务接口一律用随机 hash 定位，不暴露数据库自增 ID
  getServiceHistory: (hash: string, days = 90) =>
    request<ApiResponse<import('./types').ServiceHistoryResponse>>('GET', `/services/${encodeURIComponent(hash)}/history?days=${days}`),
  getServiceLatency: (hash: string, days = 1) =>
    request<ApiResponse<import('./types').LatencyResponse>>('GET', `/services/${encodeURIComponent(hash)}/latency?days=${days}`),
  // 响应时间热力图：后端在 SQL 里按「日期 × 小时」聚合，避免下发 7 天的原始分桶
  getServiceLatencyHeatmap: (hash: string, days = 7) =>
    request<ApiResponse<import('./types').LatencyHeatmapResponse>>('GET', `/services/${encodeURIComponent(hash)}/latency-heatmap?days=${days}`),
  getPublicIncidents: (page = 1, limit = 20) =>
    request<ApiResponse<{ incidents: import('./types').Incident[]; pagination: import('./types').Pagination }>>('GET', `/incidents?page=${page}&limit=${limit}`),
  // 公开事件详情使用随机 hash 访问，不暴露数据库自增 ID
  getPublicIncident: (hash: string) =>
    request<ApiResponse<import('./types').Incident>>('GET', `/incidents/${encodeURIComponent(hash)}`),
  getMaintenances: () => request<ApiResponse<import('./types').Maintenance[]>>('GET', '/maintenances'),
  getServiceDailyStats: (hash: string, days = 90) =>
    request<ApiResponse<import('./types').ServiceDailyStats>>('GET', `/services/${encodeURIComponent(hash)}/daily-stats?days=${days}`),
  // 批量版本：首页一次性取回所有服务的状态矩阵，避免按服务逐个请求
  getBatchDailyStats: (days = 90) =>
    request<ApiResponse<import('./types').BatchDailyStatsResponse>>('GET', `/daily-stats?days=${days}`),
  getSiteConfig: () =>
    request<ApiResponse<Record<string, string>>>('GET', '/site-config'),
  getPublicServices: () =>
    request<ApiResponse<import('./types').ServiceSummary[]>>('GET', '/services'),

  // Public subscription
  subscribe: (email: string, services?: number[]) =>
    request<ApiResponse<void>>('POST', '/subscribe', services ? { email, services } : { email }),
  // 订阅者自助管理：邮箱 + 签名令牌（令牌来自邮件里的链接）
  getSubscription: (email: string, token: string) =>
    request<ApiResponse<import('./types').SubscriptionView>>('GET', `/subscription?email=${encodeURIComponent(email)}&token=${encodeURIComponent(token)}`),
  updateSubscription: (email: string, token: string, services: number[]) =>
    request<ApiResponse<void>>('PUT', '/subscription', { email, token, services }),
  unsubscribe: (email: string, token: string) =>
    request<ApiResponse<void>>('DELETE', `/subscription?email=${encodeURIComponent(email)}&token=${encodeURIComponent(token)}`),

  // Auth
  login: (username: string, password: string) =>
    request<ApiResponse<{ token: string; needsSetup: boolean }>>('POST', '/admin/login', { username, password }),

  // Admin - Setup
  setup: (username: string, password: string) =>
    request<ApiResponse<void>>('POST', '/admin/setup', { username, password }),

  // Admin - Settings
  getSettings: () => request<ApiResponse<Record<string, string>>>('GET', '/admin/settings', undefined, true),
  updateSettings: (settings: Record<string, string>) =>
    request<ApiResponse<void>>('PUT', '/admin/settings', settings, true),

  // Admin - Dashboard
  getStats: () => request<ApiResponse<import('./types').DashboardStats>>('GET', '/admin/stats', undefined, true),
  // 批量每日统计（含未在首页展示的服务），避免管理端按服务逐个请求
  getAdminBatchDailyStats: (days = 90) =>
    request<ApiResponse<import('./types').BatchDailyStatsResponse>>('GET', `/admin/daily-stats?days=${days}`, undefined, true),

  // Admin - 月度 SLA 报告
  getSLAReport: (month: string) =>
    request<ApiResponse<import('./types').MonthlySLAReport>>('GET', `/admin/sla-report?month=${encodeURIComponent(month)}`, undefined, true),
  getSLATrend: (months = 6) =>
    request<ApiResponse<import('./types').SLATrendResponse>>('GET', `/admin/sla-report/trend?months=${months}`, undefined, true),

  // Admin - Profile
  getCurrentUser: () => request<ApiResponse<{ username: string }>>('GET', '/admin/current-user', undefined, true),
  updateProfile: (data: { oldPassword: string; newUsername?: string; newPassword?: string }) =>
    request<ApiResponse<void>>('PUT', '/admin/profile', data, true),

  // Admin - Notifications
  testEmail: (to: string) =>
    request<ApiResponse<void>>('POST', '/admin/test-email', { to }, true),
  // 测试 webhook：使用已保存的设置发送一条测试消息
  testWebhook: () =>
    request<ApiResponse<void>>('POST', '/admin/test-webhook', undefined, true),

  // Admin - 邮件管理（历史投递记录）
  /** category 传 'all' 表示不过滤；列表不含正文 */
  getEmailLogs: (page = 1, limit = 20, category = 'all') =>
    request<ApiResponse<import('./types').EmailLogListResponse>>('GET', `/admin/email-logs?page=${page}&limit=${limit}&category=${encodeURIComponent(category)}`, undefined, true),
  /** 详情：返回纯文本正文与失败原因 */
  getEmailLog: (id: number) =>
    request<ApiResponse<import('./types').EmailLog>>('GET', `/admin/email-logs/${id}`, undefined, true),

  // Admin - Logs
  getLogs: (page = 1, limit = 50, serviceId = 0, status = 'all') =>
    request<ApiResponse<{ logs: import('./types').LogEntry[]; pagination: import('./types').Pagination }>>('GET', `/admin/logs?page=${page}&limit=${limit}&serviceId=${serviceId}&status=${status}`, undefined, true),

  // Admin - Services
  getAdminServices: () =>
    request<ApiResponse<(import('./types').Service & { uptime: number; latency: number })[]>>('GET', '/admin/services', undefined, true),
  createService: (data: any) =>
    request<ApiResponse<import('./types').Service>>('POST', '/admin/services', data, true),
  updateService: (id: number, data: any) =>
    request<ApiResponse<import('./types').Service>>('PUT', `/admin/services/${id}`, data, true),
  deleteService: (id: number) =>
    request<ApiResponse<void>>('DELETE', `/admin/services/${id}`, undefined, true),
  reorderServices: (services: { id: number; sortOrder: number }[]) =>
    request<ApiResponse<void>>('PUT', '/admin/services/reorder', { services }, true),

  // Admin - Incidents
  getAdminIncidents: (page = 1, limit = 20, hideChildren = false) =>
    request<ApiResponse<{ incidents: import('./types').Incident[]; pagination: import('./types').Pagination }>>('GET', `/admin/incidents?page=${page}&limit=${limit}${hideChildren ? '&hideChildren=true' : ''}`, undefined, true),
  createIncident: (data: any) =>
    request<ApiResponse<import('./types').Incident>>('POST', '/admin/incidents', data, true),
  updateIncident: (id: number, data: any) =>
    request<ApiResponse<import('./types').Incident>>('PATCH', `/admin/incidents/${id}`, data, true),
  deleteIncident: (id: number) =>
    request<ApiResponse<void>>('DELETE', `/admin/incidents/${id}`, undefined, true),
  createIncidentUpdate: (id: number, data: any) =>
    request<ApiResponse<import('./types').IncidentUpdate>>('POST', `/admin/incidents/${id}/updates`, data, true),
  updateIncidentUpdate: (incidentId: number, updateId: number, data: any) =>
    request<ApiResponse<void>>('PUT', `/admin/incidents/${incidentId}/updates/${updateId}`, data, true),
  deleteIncidentUpdate: (incidentId: number, updateId: number) =>
    request<ApiResponse<void>>('DELETE', `/admin/incidents/${incidentId}/updates/${updateId}`, undefined, true),

  // Admin - ApiKeys
  getApiKeys: () =>
    request<ApiResponse<import('./types').ApiKey[]>>('GET', '/admin/api-keys', undefined, true),
  createApiKey: (data: { name: string; expiresAt: string; scope?: string; rateLimitPerMinute?: number }) =>
    request<ApiResponse<import('./types').ApiKeyCreated>>('POST', '/admin/api-keys', data, true),
  deleteApiKey: (id: number) =>
    request<ApiResponse<void>>('DELETE', `/admin/api-keys/${id}`, undefined, true),
  updateApiKey: (id: number, data: { name: string; scope?: string; rateLimitPerMinute?: number }) =>
    request<ApiResponse<void>>('PUT', `/admin/api-keys/${id}`, data, true),

  // Admin - Maintenances
  getAdminMaintenances: () =>
    request<ApiResponse<import('./types').Maintenance[]>>('GET', '/admin/maintenances', undefined, true),
  createMaintenance: (data: any) =>
    request<ApiResponse<import('./types').Maintenance>>('POST', '/admin/maintenances', data, true),
  updateMaintenance: (id: number, data: any) =>
    request<ApiResponse<import('./types').Maintenance>>('PUT', `/admin/maintenances/${id}`, data, true),
  deleteMaintenance: (id: number) =>
    request<ApiResponse<void>>('DELETE', `/admin/maintenances/${id}`, undefined, true),

  // Admin - Servers
  getServers: () =>
    request<ApiResponse<import('./types').Server[]>>('GET', '/admin/servers', undefined, true),
  createServer: (data: any) =>
    request<ApiResponse<import('./types').Server>>('POST', '/admin/servers', data, true),
  updateServer: (id: number, data: any) =>
    request<ApiResponse<import('./types').Server>>('PUT', `/admin/servers/${id}`, data, true),
  deleteServer: (id: number) =>
    request<ApiResponse<void>>('DELETE', `/admin/servers/${id}`, undefined, true),

  // Admin - Service folders（服务分组 / 服务聚合文件夹）
  getServiceFolders: () =>
    request<ApiResponse<import('./types').ServiceFolder[]>>('GET', '/admin/service-folders', undefined, true),
  /** 全部分组的融合结果（含未在首页展示的分组），口径与公开首页一致 */
  getFolderSummaries: () =>
    request<ApiResponse<import('./types').FolderSummary[]>>('GET', '/admin/service-folders/summary', undefined, true),
  createServiceFolder: (data: { name: string; description?: string; showOnHomepage?: boolean; sortOrder?: number }) =>
    request<ApiResponse<import('./types').ServiceFolder>>('POST', '/admin/service-folders', data, true),
  updateServiceFolder: (id: number, data: { name?: string; description?: string; showOnHomepage?: boolean; sortOrder?: number }) =>
    request<ApiResponse<import('./types').ServiceFolder>>('PUT', `/admin/service-folders/${id}`, data, true),
  deleteServiceFolder: (id: number) =>
    request<ApiResponse<void>>('DELETE', `/admin/service-folders/${id}`, undefined, true),
  /** 把服务移动到指定分组；folderId 传 0 表示取消分组 */
  assignServiceFolder: (serviceId: number, folderId: number | null) =>
    request<ApiResponse<void>>('PUT', `/admin/services/${serviceId}/folder`, { folderId }, true),

  // Admin - Probe Tasks
  getProbeTasks: () =>
    request<ApiResponse<import('./types').ProbeTask[]>>('GET', '/admin/probe-tasks', undefined, true),
  createProbeTask: (data: any) =>
    request<ApiResponse<import('./types').ProbeTask>>('POST', '/admin/probe-tasks', data, true),
  updateProbeTask: (id: number, data: any) =>
    request<ApiResponse<import('./types').ProbeTask>>('PUT', `/admin/probe-tasks/${id}`, data, true),
  deleteProbeTask: (id: number) =>
    request<ApiResponse<void>>('DELETE', `/admin/probe-tasks/${id}`, undefined, true),

  // Admin - Incident detail (with children and all updates)
  getAdminIncident: (id: number) =>
    request<ApiResponse<import('./types').Incident>>('GET', `/admin/incidents/${id}`, undefined, true),

  // Admin - Incident merge/split
  mergeIncident: (id: number, sourceId: number) =>
    request<ApiResponse<void>>('POST', `/admin/incidents/${id}/merge`, { sourceId }, true),
  splitIncident: (id: number) =>
    request<ApiResponse<void>>('POST', `/admin/incidents/${id}/split`, undefined, true),

  // Generic request for custom endpoints
  request: <T = any>(method: string, path: string, body?: any, auth = false): Promise<T> =>
    request<T>(method, path, body, auth),
}
