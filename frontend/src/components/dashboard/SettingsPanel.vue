<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { api } from '../../api/client'
import { siteName, siteIcon, updateSiteTitle, updateSiteIcon } from '../../composables/useSiteConfig'
import { useToast } from '../../composables/useToast'
import { useI18n } from '../../composables/useI18n'

const { t } = useI18n()
const { show: toast } = useToast()

const settings = ref<Record<string, string>>({})
const loading = ref(true)
const saving = ref(false)

const iconPreview = ref('')

async function load() {
  loading.value = true
  try {
    const res = await api.getSettings()
    settings.value = res.data
    iconPreview.value = res.data['site_icon'] || ''
  } catch (e: any) {
    toast(e.message || t('admin.settings.loadFailed'))
  } finally {
    loading.value = false
  }
}

async function save() {
  saving.value = true
  try {
    // 只提交系统设置页负责的字段，避免误覆盖监控设置页维护的参数
    const payload: Record<string, string> = {
      site_name: settings.value['site_name'] ?? '',
      site_icon: settings.value['site_icon'] ?? '',
      show_admin_footer_button: settings.value['show_admin_footer_button'] ?? 'true',
      custom_footer: settings.value['custom_footer'] ?? '',
    }
    await api.updateSettings(payload)

    // Sync to live site config
    if (settings.value['site_name']) {
      updateSiteTitle(settings.value['site_name'])
    }
    if (settings.value['site_icon']) {
      updateSiteIcon(settings.value['site_icon'])
    }

    toast(t('admin.settings.saveSuccess'), 'success')
  } catch (e: any) {
    toast(e.message || t('admin.settings.saveFailed'))
  } finally {
    saving.value = false
  }
}

function onIconFileChange(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return

  const reader = new FileReader()
  reader.onload = () => {
    const dataUrl = reader.result as string
    settings.value['site_icon'] = dataUrl
    iconPreview.value = dataUrl
  }
  reader.readAsDataURL(file)
}

function resetIcon() {
  settings.value['site_icon'] = ''
  iconPreview.value = ''
}

const importMsg = ref('')
const importMsgType = ref('success')

async function handleExport() {
  try {
    const token = localStorage.getItem('token')
    const resp = await fetch('/api/v1/admin/export', {
      headers: token ? { Authorization: `Bearer ${token}` } : {},
    })
    if (!resp.ok) {
      const err = await resp.json().catch(() => ({}))
      throw new Error(err.message || t('admin.settings.exportFailed'))
    }
    const blob = await resp.blob()
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    const disposition = resp.headers.get('Content-Disposition') || ''
    const match = disposition.match(/filename=(.+)/)
    a.download = match?.[1] || `lumipulse-export-${new Date().toISOString().slice(0, 10)}.json`
    a.click()
    URL.revokeObjectURL(url)
    toast(t('admin.settings.exportSuccess'), 'success')
  } catch (e: any) {
    toast(e.message || t('admin.settings.exportFailed'))
  }
}

async function handleImportFile(e: Event) {
  const input = e.target as HTMLInputElement
  const file = input.files?.[0]
  if (!file) return

  try {
    if (!confirm(t('admin.settings.importConfirm'))) {
      importMsg.value = t('admin.settings.importCancelled')
      importMsgType.value = 'error'
      return
    }

    const text = await file.text()
    const data = JSON.parse(text)

    const res = await api.request<{ code: number; message: string }>('POST', '/admin/import?confirm=true', data, true)
    importMsg.value = res.message || t('admin.settings.importSuccess')
    importMsgType.value = 'success'
    toast(t('admin.settings.importSuccessRefresh'), 'success')
  } catch (e: any) {
    importMsg.value = e.message || t('admin.settings.importFailed')
    importMsgType.value = 'error'
  } finally {
    ;(input as any).value = ''
  }
}

onMounted(load)
</script>

<template>
  <div>
    <div v-if="loading" class="text-center py-12" style="color: var(--text-color); opacity: 0.4;">{{ t('common.loading') }}</div>

    <div v-else class="rounded-xl p-6" style="background-color: var(--bg-color); border: 1px solid var(--button-border-color);">
      <h2 class="text-lg font-bold mb-6" style="color: var(--text-color);">{{ t('admin.settings.title') }}</h2>
      <div class="space-y-6 max-w-md">
        <!-- Site Name -->
        <div>
          <label class="block text-sm font-medium mb-1" style="color: var(--text-color);">{{ t('admin.settings.siteName') }}</label>
          <input
            v-model="settings['site_name']"
            type="text"
            placeholder="LumiPulse"
            class="w-full px-3 py-2 border rounded-lg text-sm focus:outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500"
            style="border-color: var(--button-border-color); background-color: var(--bg-color); color: var(--text-color);"
          />
          <p class="text-xs mt-1" style="color: var(--text-color); opacity: 0.4;">{{ t('admin.settings.siteNameHint') }}</p>
        </div>

        <!-- Site Icon -->
        <div>
          <label class="block text-sm font-medium mb-1" style="color: var(--text-color);">{{ t('admin.settings.siteIcon') }}</label>
          <div class="flex items-center gap-4">
            <div
              class="w-12 h-12 rounded-xl border flex items-center justify-center overflow-hidden"
              style="border-color: var(--button-border-color); background-color: var(--bg-color);"
            >
              <img v-if="iconPreview" :src="iconPreview" class="w-8 h-8 object-contain" />
              <svg v-else class="w-6 h-6" style="color: var(--text-color); opacity: 0.3;" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="1.5" d="M4 16l4.586-4.586a2 2 0 012.828 0L16 16m-2-2l1.586-1.586a2 2 0 012.828 0L20 14m-6-6h.01M6 20h12a2 2 0 002-2V6a2 2 0 00-2-2H6a2 2 0 00-2 2v12a2 2 0 002 2z" />
              </svg>
            </div>
            <label class="px-4 py-2 border rounded-lg text-sm cursor-pointer transition-colors hover:opacity-100" style="background-color: var(--bg-color); border-color: var(--button-border-color); color: var(--text-color); opacity: 0.6;" @mouseenter="($event.target as HTMLElement).style.backgroundColor = 'var(--button-hover-color)'" @mouseleave="($event.target as HTMLElement).style.backgroundColor = 'var(--bg-color)'">
              {{ t('admin.settings.uploadIcon') }}
              <input type="file" accept="image/svg+xml,image/png,image/jpeg" class="hidden" @change="onIconFileChange" />
            </label>
            <button v-if="iconPreview" @click="resetIcon" class="text-sm text-red-500 hover:text-red-700">{{ t('admin.settings.resetDefault') }}</button>
          </div>
          <p class="text-xs mt-1" style="color: var(--text-color); opacity: 0.4;">{{ t('admin.settings.iconFormatsHint') }}</p>
        </div>

        <!-- Show Admin Footer Button -->
        <div class="flex items-center justify-between pt-4">
          <div>
            <label class="text-sm font-medium" style="color: var(--text-color);">{{ t('admin.settings.showAdminEntry') }}</label>
            <p class="text-xs mt-0.5" style="color: var(--text-color); opacity: 0.4;">{{ t('admin.settings.showAdminEntryHint') }}</p>
          </div>
          <label class="relative inline-flex items-center cursor-pointer">
            <input type="checkbox" :checked="settings['show_admin_footer_button'] !== 'false'" @change="settings['show_admin_footer_button'] = ($event.target as HTMLInputElement).checked ? 'true' : 'false'" class="sr-only" />
            <span
              class="flex items-center rounded-full transition-colors duration-200"
              :class="settings['show_admin_footer_button'] !== 'false' ? 'bg-emerald-500' : 'bg-gray-300 dark:bg-gray-600'"
              style="width: 40px; height: 22px; flex-shrink: 0;"
            >
              <span
                class="bg-white rounded-full shadow transition-transform duration-200"
                :class="settings['show_admin_footer_button'] !== 'false' ? 'translate-x-[19px]' : 'translate-x-[3px]'"
                style="width: 16px; height: 16px;"
              ></span>
            </span>
          </label>
        </div>

        <!-- Custom Footer HTML -->
        <div class="pt-4">
          <label class="block text-sm font-medium mb-1" style="color: var(--text-color);">{{ t('admin.settings.customFooter') }}</label>
          <p class="text-xs mb-2" style="color: var(--text-color); opacity: 0.4;">{{ t('admin.settings.customFooterHint') }}</p>
          <textarea
            v-model="settings['custom_footer']"
            rows="4"
            class="w-full px-3 py-2 border rounded-lg text-sm focus:outline-none focus:border-emerald-500 focus:ring-1 focus:ring-emerald-500 font-mono"
            style="border-color: var(--button-border-color); background-color: var(--bg-color); color: var(--text-color);"
            :placeholder="t('admin.settings.customFooterPlaceholder')"
          ></textarea>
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

    <!-- Data Export/Import -->
    <div class="rounded-xl p-6 mt-6" style="background-color: var(--bg-color); border: 1px solid var(--button-border-color);">
      <h2 class="text-lg font-bold mb-2" style="color: var(--text-color);">{{ t('admin.settings.dataTransfer') }}</h2>
      <p class="text-sm mb-4" style="color: var(--text-color); opacity: 0.5;">{{ t('admin.settings.dataTransferHint') }}</p>
      <div class="flex gap-3">
        <button
          @click="handleExport"
          class="px-4 py-2 bg-emerald-500 hover:bg-emerald-600 text-white text-sm font-medium rounded-lg transition-colors"
        >
          {{ t('admin.settings.exportData') }}
        </button>
        <label class="px-4 py-2 border rounded-lg text-sm font-medium cursor-pointer transition-colors hover:bg-[var(--button-hover-color)]" style="border-color: var(--button-border-color); color: var(--text-color);">
          {{ t('admin.settings.importData') }}
          <input type="file" accept=".json" class="hidden" @change="handleImportFile" />
        </label>
      </div>
      <p v-if="importMsg" :class="['text-sm mt-3', importMsgType === 'success' ? 'text-emerald-600 dark:text-emerald-400' : 'text-red-500']">{{ importMsg }}</p>
    </div>
  </div>
</template>
