import { registerMessages } from '../composables/useI18n'

/**
 * 管理后台通用外壳与设置面板文案。
 * 命名空间：admin.settings.* / admin.topbar.* / admin.sidebar.*
 * （admin.sectionNav.* 与 admin.layout.* 暂无文案：SectionNav 由调用方传入文案，
 *   AdminLayout 仅做布局且当前未被引用。）
 */
export const adminSettingsZh: Record<string, string> = {
  // 系统设置面板
  'admin.settings.title': '系统设置',
  'admin.monitoringSettings.title': '监控设置',
  'admin.monitoringSettings.hint': '与探测、自动事件创建和恢复判定相关的设置',
  'admin.settings.siteName': '系统名称',
  'admin.settings.siteNameHint': '显示在浏览器标签栏和页面各处',
  'admin.settings.siteIcon': '系统图标',
  'admin.settings.uploadIcon': '上传图标',
  'admin.settings.resetDefault': '恢复默认',
  'admin.settings.iconFormatsHint': '支持 SVG、PNG、JPG 格式',
  'admin.settings.showAdminEntry': '显示管理后台入口',
  'admin.settings.showAdminEntryHint': '在公开页面页脚显示"管理后台"链接',
  'admin.settings.defaultIncidentImpact': '事件默认影响等级',
  'admin.settings.defaultIncidentImpactHint': '自动创建事件以及手动新建事件时的默认影响等级，创建后仍可单独修改',
  'admin.settings.anomalyEnabled': '启用不稳定异常检测',
  'admin.settings.anomalyEnabledHint': '短时间失败率过高时自动创建「服务不稳定」事件，并与连续失败快速通道配合',
  'admin.settings.anomalyWindowMinutes': '检测窗口（分钟）',
  'admin.settings.anomalyMinSamples': '最少样本数',
  'admin.settings.anomalyMinFailures': '最少失败次数',
  'admin.settings.anomalyFailureThreshold': '失败率阈值（%）',
  'admin.settings.anomalyRecoveryMinutes': '恢复稳定窗口（分钟）',
  'admin.settings.anomalyHint': '窗口内失败次数和失败率同时达到阈值时判定为不稳定；最近一个恢复稳定窗口内没有失败且连续成功达到阈值后才自动恢复，避免抖动期间事件反复开关。',
  'admin.settings.customFooter': '自定义页脚内容',
  'admin.settings.customFooterHint': '设置后替代默认页脚，支持 HTML 内容',
  'admin.settings.customFooterPlaceholder': '<a href="https://example.com">我的站点</a>',
  'admin.settings.saving': '保存中...',
  'admin.settings.save': '保存设置',
  'admin.settings.loadFailed': '加载失败',
  'admin.settings.saveSuccess': '设置已保存',
  'admin.settings.saveFailed': '保存失败',
  'admin.settings.dataTransfer': '数据导入导出',
  'admin.settings.dataTransferHint': '导出或导入服务、事件、维护计划和系统设置（不含日志和探测记录）。',
  'admin.settings.exportData': '导出数据',
  'admin.settings.importData': '导入数据',
  'admin.settings.exportSuccess': '导出成功',
  'admin.settings.exportFailed': '导出失败',
  'admin.settings.importConfirm': '导入将覆盖现有所有服务、事件、维护计划和系统设置，此操作不可撤销。\n\n确定要继续吗？',
  'admin.settings.importCancelled': '已取消导入',
  'admin.settings.importSuccess': '导入成功',
  'admin.settings.importSuccessRefresh': '导入成功，请刷新页面查看',
  'admin.settings.importFailed': '导入失败，请检查文件格式',

  // 顶栏
  'admin.topbar.role': '管理员',
  'admin.topbar.users': '用户管理',
  'admin.topbar.logout': '退出登录',
  'admin.topbar.langZh': '中文',
  'admin.topbar.langEn': 'English',

  // 侧边栏
  'admin.sidebar.versionLabel': '版本 v{version}',
}

export const adminSettingsEn: Record<string, string> = {
  // Settings panel
  'admin.settings.title': 'System Settings',
  'admin.monitoringSettings.title': 'Monitoring settings',
  'admin.monitoringSettings.hint': 'Settings related to probes, automatic incident creation and recovery detection',
  'admin.settings.siteName': 'Site name',
  'admin.settings.siteNameHint': 'Shown in the browser tab and across the site',
  'admin.settings.siteIcon': 'Site icon',
  'admin.settings.uploadIcon': 'Upload icon',
  'admin.settings.resetDefault': 'Reset to default',
  'admin.settings.iconFormatsHint': 'Supports SVG, PNG and JPG',
  'admin.settings.showAdminEntry': 'Show admin panel entry',
  'admin.settings.showAdminEntryHint': 'Show an "Admin" link in the public page footer',
  'admin.settings.defaultIncidentImpact': 'Default incident impact',
  'admin.settings.defaultIncidentImpactHint': 'Default impact for automatically and manually created incidents; it can still be changed per incident',
  'admin.settings.anomalyEnabled': 'Enable instability detection',
  'admin.settings.anomalyEnabledHint': 'Create an unstable-service incident when the short-term failure rate is high, alongside the consecutive-failure fast path',
  'admin.settings.anomalyWindowMinutes': 'Detection window (minutes)',
  'admin.settings.anomalyMinSamples': 'Minimum samples',
  'admin.settings.anomalyMinFailures': 'Minimum failures',
  'admin.settings.anomalyFailureThreshold': 'Failure rate threshold (%)',
  'admin.settings.anomalyRecoveryMinutes': 'Recovery stability window (minutes)',
  'admin.settings.anomalyHint': 'An incident is marked unstable when failures and failure rate both cross their thresholds in the window. It only resolves after a failure-free recovery window plus the consecutive-success threshold, preventing flapping from reopening incidents.',
  'admin.settings.customFooter': 'Custom footer content',
  'admin.settings.customFooterHint': 'Replaces the default footer when set; HTML is supported',
  'admin.settings.customFooterPlaceholder': '<a href="https://example.com">My site</a>',
  'admin.settings.saving': 'Saving...',
  'admin.settings.save': 'Save settings',
  'admin.settings.loadFailed': 'Failed to load',
  'admin.settings.saveSuccess': 'Settings saved',
  'admin.settings.saveFailed': 'Failed to save',
  'admin.settings.dataTransfer': 'Data import / export',
  'admin.settings.dataTransferHint': 'Export or import services, incidents, maintenance windows and system settings (logs and probe records are excluded).',
  'admin.settings.exportData': 'Export data',
  'admin.settings.importData': 'Import data',
  'admin.settings.exportSuccess': 'Exported successfully',
  'admin.settings.exportFailed': 'Export failed',
  'admin.settings.importConfirm': 'Importing will overwrite all existing services, incidents, maintenance windows and system settings. This action cannot be undone.\n\nContinue?',
  'admin.settings.importCancelled': 'Import cancelled',
  'admin.settings.importSuccess': 'Imported successfully',
  'admin.settings.importSuccessRefresh': 'Imported successfully. Refresh the page to see the changes',
  'admin.settings.importFailed': 'Import failed. Please check the file format',

  // Top bar
  'admin.topbar.role': 'Administrator',
  'admin.topbar.users': 'User management',
  'admin.topbar.logout': 'Sign out',
  'admin.topbar.langZh': 'Chinese',
  'admin.topbar.langEn': 'English',

  // Sidebar
  'admin.sidebar.versionLabel': 'Version v{version}',
}

registerMessages('zh-CN', adminSettingsZh)
registerMessages('en-US', adminSettingsEn)
