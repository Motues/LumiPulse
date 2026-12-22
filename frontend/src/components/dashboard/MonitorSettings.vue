<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { api } from '../../api/client'
import { useToast } from '../../composables/useToast'
import { useI18n } from '../../composables/useI18n'
import CustomSelect from './CustomSelect.vue'

/**
 * 监控设置：放置与探测、自动事件创建/恢复判定相关的设置。
 * 站点外观与数据导入导出仍保留在「系统设置」中。
 */
const { t } = useI18n()
const { show: toast } = useToast()

const settings = ref<Record<string, string>>({})
const loading = ref(true)
const saving = ref(false)

const monitoringKeys = [
  'default_incident_impact',
  'anomaly_detection_enabled',
  'anomaly_window_minutes',
  'anomaly_min_samples',
  'anomaly_min_failures',
  'anomaly_failure_threshold_percent',
  'anomaly_recovery_minutes',
] as const

const monitoringDefaults: Record<string, string> = {
  default_incident_impact: 'major',
  anomaly_detection_enabled: 'true',
  anomaly_window_minutes: '10',
  anomaly_min_samples: '5',
  anomaly_min_failures: '3',
  anomaly_failure_threshold_percent: '30',
  anomaly_recovery_minutes: '10',
}

const impactOptions = computed(() => [
  { label: t('incident.impact.minor'), value: 'minor' },
  { label: t('incident.impact.major'), value: 'major' },
  { label: t('incident.impact.critical'), value: 'critical' },
])

async function load() {
  loading.value = true
  try {
    const res = await api.getSettings()
    const next: Record<string, string> = {}
    for (const key of monitoringKeys) {
      next[key] = res.data[key] ?? monitoringDefaults[key]
    }
    settings.value = next
  } catch (e: any) {
    toast(e.message || t('admin.settings.loadFailed'))
  } finally {
    loading.value = false
  }
}

async function save() {
  saving.value = true
  try {
    const payload: Record<string, string> = {}
    for (const key of monitoringKeys) {
      payload[key] = settings.value[key] ?? monitoringDefaults[key]
    }
    await api.updateSettings(payload)
    toast(t('admin.settings.saveSuccess'), 'success')
  } catch (e: any) {
    toast(e.message || t('admin.settings.saveFailed'))
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<template>
  <div>
    <div v-if="loading" class="text-center py-12" style="color: var(--text-color); opacity: 0.4;">{{ t('common.loading') }}</div>

    <div v-else class="rounded-xl p-6" style="background-color: var(--bg-color); border: 1px solid var(--button-border-color);">
      <h2 class="text-lg font-bold mb-1" style="color: var(--text-color);">{{ t('admin.monitoringSettings.title') }}</h2>
      <p class="text-xs mb-6" style="color: var(--text-color); opacity: 0.4;">{{ t('admin.monitoringSettings.hint') }}</p>
      <div class="space-y-6 max-w-md">
        <div>
          <label class="block text-sm font-medium mb-1" style="color: var(--text-color);">{{ t('admin.settings.defaultIncidentImpact') }}</label>
          <CustomSelect v-model="settings['default_incident_impact']" :options="impactOptions" />
          <p class="text-xs mt-1" style="color: var(--text-color); opacity: 0.4;">{{ t('admin.settings.defaultIncidentImpactHint') }}</p>
        </div>

        <!-- 抖动 / 不稳定异常检测 -->
        <div class="pt-4 space-y-4" style="border-top: 1px solid var(--button-border-color);">
          <div class="flex items-center justify-between">
            <div>
              <label class="text-sm font-medium" style="color: var(--text-color);">{{ t('admin.settings.anomalyEnabled') }}</label>
              <p class="text-xs mt-0.5" style="color: var(--text-color); opacity: 0.4;">{{ t('admin.settings.anomalyEnabledHint') }}</p>
            </div>
            <label class="relative inline-flex items-center cursor-pointer">
              <input type="checkbox" :checked="settings['anomaly_detection_enabled'] !== 'false'" @change="settings['anomaly_detection_enabled'] = ($event.target as HTMLInputElement).checked ? 'true' : 'false'" class="sr-only" />
              <span
                class="flex items-center rounded-full transition-colors duration-200"
                :class="settings['anomaly_detection_enabled'] !== 'false' ? 'bg-emerald-500' : 'bg-gray-300 dark:bg-gray-600'"
                style="width: 40px; height: 22px; flex-shrink: 0;"
              >
                <span
                  class="bg-white rounded-full shadow transition-transform duration-200"
                  :class="settings['anomaly_detection_enabled'] !== 'false' ? 'translate-x-[19px]' : 'translate-x-[3px]'"
                  style="width: 16px; height: 16px;"
                ></span>
              </span>
            </label>
          </div>
          <div class="grid grid-cols-2 gap-4" :style="settings['anomaly_detection_enabled'] === 'false' ? { opacity: 0.4 } : {}">
            <div>
              <label class="block text-xs font-medium mb-1" style="color: var(--text-color);">{{ t('admin.settings.anomalyWindowMinutes') }}</label>
              <input v-model="settings['anomaly_window_minutes']" type="number" min="1" max="1440" :disabled="settings['anomaly_detection_enabled'] === 'false'" class="w-full px-3 py-2 border rounded-lg text-sm focus:outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500" style="border-color: var(--button-border-color); background-color: var(--bg-color); color: var(--text-color);" />
            </div>
            <div>
              <label class="block text-xs font-medium mb-1" style="color: var(--text-color);">{{ t('admin.settings.anomalyMinSamples') }}</label>
              <input v-model="settings['anomaly_min_samples']" type="number" min="1" max="1000" :disabled="settings['anomaly_detection_enabled'] === 'false'" class="w-full px-3 py-2 border rounded-lg text-sm focus:outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500" style="border-color: var(--button-border-color); background-color: var(--bg-color); color: var(--text-color);" />
            </div>
            <div>
              <label class="block text-xs font-medium mb-1" style="color: var(--text-color);">{{ t('admin.settings.anomalyMinFailures') }}</label>
              <input v-model="settings['anomaly_min_failures']" type="number" min="1" max="10000" :disabled="settings['anomaly_detection_enabled'] === 'false'" class="w-full px-3 py-2 border rounded-lg text-sm focus:outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500" style="border-color: var(--button-border-color); background-color: var(--bg-color); color: var(--text-color);" />
            </div>
            <div>
              <label class="block text-xs font-medium mb-1" style="color: var(--text-color);">{{ t('admin.settings.anomalyFailureThreshold') }}</label>
              <input v-model="settings['anomaly_failure_threshold_percent']" type="number" min="1" max="100" :disabled="settings['anomaly_detection_enabled'] === 'false'" class="w-full px-3 py-2 border rounded-lg text-sm focus:outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500" style="border-color: var(--button-border-color); background-color: var(--bg-color); color: var(--text-color);" />
            </div>
            <div>
              <label class="block text-xs font-medium mb-1" style="color: var(--text-color);">{{ t('admin.settings.anomalyRecoveryMinutes') }}</label>
              <input v-model="settings['anomaly_recovery_minutes']" type="number" min="1" max="1440" :disabled="settings['anomaly_detection_enabled'] === 'false'" class="w-full px-3 py-2 border rounded-lg text-sm focus:outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500" style="border-color: var(--button-border-color); background-color: var(--bg-color); color: var(--text-color);" />
            </div>
          </div>
          <p class="text-xs" style="color: var(--text-color); opacity: 0.4;">{{ t('admin.settings.anomalyHint') }}</p>
        </div>

        <div class="pt-4">
          <button
            @click="save"
            :disabled="saving"
            class="px-6 py-2 bg-emerald-500 hover:bg-emerald-600 disabled:cursor-not-allowed text-white text-sm font-medium rounded-lg transition-colors"
            :style="saving ? { opacity: 0.3 } : {}"
          >
            {{ saving ? t('admin.settings.saving') : t('admin.settings.save') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
