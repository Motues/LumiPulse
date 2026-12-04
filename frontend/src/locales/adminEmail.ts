import { registerMessages } from '../composables/useI18n'

/**
 * 管理后台「邮件管理」页文案。
 * 命名空间：admin.email。
 */
export const adminEmailZh: Record<string, string> = {
  'admin.email.title': '邮件发送记录',
  'admin.email.subtitle': '系统发出的告警、订阅通知、报告与测试邮件都会在这里留痕，过期记录会自动清理。',

  'admin.email.categoryAll': '全部邮件',
  'admin.email.category.alert': '故障告警',
  'admin.email.category.resolved': '恢复通知',
  'admin.email.category.escalation': '告警升级',
  'admin.email.category.maintenance': '维护提醒',
  'admin.email.category.cert': '证书到期',
  'admin.email.category.subscriber': '订阅通知',
  'admin.email.category.weekly_report': '周报',
  'admin.email.category.monthly_report': '月报',
  'admin.email.category.test': '测试邮件',
  'admin.email.category.other': '其他',

  'admin.email.colTime': '发送时间',
  'admin.email.colCategory': '分类',
  'admin.email.colRecipient': '收件人',
  'admin.email.colSubject': '主题',
  'admin.email.colStatus': '状态',

  'admin.email.status.sent': '成功',
  'admin.email.status.failed': '失败',

  'admin.email.records': '共 {n} 条',
  'admin.email.loadFailed': '加载邮件记录失败',
  'admin.email.detailLoadFailed': '加载邮件详情失败',
  'admin.email.emptyTitle': '暂无邮件记录',
  'admin.email.emptyHint': '系统发送告警、订阅通知或报告邮件后会在这里留下记录。',
  'admin.email.pageOf': '第 {page} / {total} 页',
  'admin.email.prevPage': '上一页',
  'admin.email.nextPage': '下一页',

  'admin.email.detailTitle': '邮件详情',
  'admin.email.recipient': '收件人',
  'admin.email.sentAt': '发送时间',
  'admin.email.service': '关联服务',
  'admin.email.incident': '关联事件',
  'admin.email.error': '失败原因',
  'admin.email.bodyTitle': '正文（纯文本）',
  'admin.email.noBody': '（正文为空）',
}

export const adminEmailEn: Record<string, string> = {
  'admin.email.title': 'Email delivery log',
  'admin.email.subtitle': 'Alerts, subscriber notifications, reports and test emails sent by the system are recorded here. Old records are cleaned up automatically.',

  'admin.email.categoryAll': 'All emails',
  'admin.email.category.alert': 'Alert',
  'admin.email.category.resolved': 'Recovery',
  'admin.email.category.escalation': 'Escalation',
  'admin.email.category.maintenance': 'Maintenance',
  'admin.email.category.cert': 'Certificate',
  'admin.email.category.subscriber': 'Subscriber',
  'admin.email.category.weekly_report': 'Weekly report',
  'admin.email.category.monthly_report': 'Monthly report',
  'admin.email.category.test': 'Test email',
  'admin.email.category.other': 'Other',

  'admin.email.colTime': 'Sent at',
  'admin.email.colCategory': 'Category',
  'admin.email.colRecipient': 'Recipient',
  'admin.email.colSubject': 'Subject',
  'admin.email.colStatus': 'Status',

  'admin.email.status.sent': 'Sent',
  'admin.email.status.failed': 'Failed',

  'admin.email.records': '{n} records',
  'admin.email.loadFailed': 'Failed to load email records',
  'admin.email.detailLoadFailed': 'Failed to load email details',
  'admin.email.emptyTitle': 'No email records yet',
  'admin.email.emptyHint': 'Records appear here after the system sends an alert, subscriber notification or report email.',
  'admin.email.pageOf': 'Page {page} of {total}',
  'admin.email.prevPage': 'Previous',
  'admin.email.nextPage': 'Next',

  'admin.email.detailTitle': 'Email details',
  'admin.email.recipient': 'Recipient',
  'admin.email.sentAt': 'Sent at',
  'admin.email.service': 'Service',
  'admin.email.incident': 'Incident',
  'admin.email.error': 'Error',
  'admin.email.bodyTitle': 'Body (plain text)',
  'admin.email.noBody': '(empty body)',
}

registerMessages('zh-CN', adminEmailZh)
registerMessages('en-US', adminEmailEn)
