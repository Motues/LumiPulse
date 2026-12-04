<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'
import { api } from '../../api/client'
import type { EmailCategory, EmailLog } from '../../api/types'
import CustomSelect from './CustomSelect.vue'
import { useToast } from '../../composables/useToast'
import { useI18n } from '../../composables/useI18n'

const { t, formatDateTime } = useI18n()
const { show: toast } = useToast()

/** 筛选与徽章使用的分类顺序，与后端 model.EmailCategory* 一一对应 */
const CATEGORIES: EmailCategory[] = [
  'alert',
  'resolved',
  'escalation',
  'maintenance',
  'cert',
  'subscriber',
  'weekly_report',
  'monthly_report',
  'test',
  'other',
]

const categoryStyles: Record<string, string> = {
  alert: 'bg-red-50 text-red-600 border-red-100 dark:bg-red-500/15 dark:text-red-300 dark:border-red-500/20',
  resolved: 'bg-emerald-50 text-emerald-600 border-emerald-100 dark:bg-emerald-500/15 dark:text-emerald-300 dark:border-emerald-500/20',
  escalation: 'bg-amber-50 text-amber-600 border-amber-100 dark:bg-amber-500/15 dark:text-amber-300 dark:border-amber-500/20',
  maintenance: 'bg-blue-50 text-blue-600 border-blue-100 dark:bg-blue-500/15 dark:text-blue-300 dark:border-blue-500/20',
  cert: 'bg-orange-50 text-orange-600 border-orange-100 dark:bg-orange-500/15 dark:text-orange-300 dark:border-orange-500/20',
  subscriber: 'bg-purple-50 text-purple-600 border-purple-100 dark:bg-purple-500/15 dark:text-purple-300 dark:border-purple-500/20',
  weekly_report: 'bg-indigo-50 text-indigo-600 border-indigo-100 dark:bg-indigo-500/15 dark:text-indigo-300 dark:border-indigo-500/20',
  monthly_report: 'bg-indigo-50 text-indigo-600 border-indigo-100 dark:bg-indigo-500/15 dark:text-indigo-300 dark:border-indigo-500/20',
  test: 'bg-gray-100 text-gray-600 border-gray-200 dark:bg-white/10 dark:text-gray-300 dark:border-white/10',
  other: 'bg-gray-100 text-gray-600 border-gray-200 dark:bg-white/10 dark:text-gray-300 dark:border-white/10',
}

const logs = ref<EmailLog[]>([])
const loading = ref(true)
const page = ref(1)
const totalPage = ref(0)
const totalCount = ref(0)
const category = ref('all')

const detail = ref<EmailLog | null>(null)
const detailLoading = ref(false)
const showDetail = ref(false)

const categoryOptions = computed(() => [
  { label: t('admin.email.categoryAll'), value: 'all' },
  ...CATEGORIES.map(c => ({ label: t(`admin.email.category.${c}`), value: c as string })),
])

function categoryLabel(value: string): string {
  return t(`admin.email.category.${value}`)
}

function categoryStyle(value: string): string {
  return categoryStyles[value] || categoryStyles.other
}

function statusLabel(status: string): string {
  return status === 'sent' ? t('admin.email.status.sent') : t('admin.email.status.failed')
}

async function load() {
  loading.value = true
  try {
    const res = await api.getEmailLogs(page.value, 20, category.value)
    logs.value = res.data.logs ?? []
    totalPage.value = res.data.pagination.totalPage
    totalCount.value = res.data.total ?? 0
  } catch (e: any) {
    toast(e.message || t('admin.email.loadFailed'))
  } finally {
    loading.value = false
  }
}

function onCategoryChange() {
  page.value = 1
  load()
}

function prevPage() {
  if (page.value > 1) {
    page.value--
    load()
  }
}

function nextPage() {
  if (page.value < totalPage.value) {
    page.value++
    load()
  }
}

/** 列表不带正文，打开详情时再单独拉一次完整记录 */
async function openDetail(log: EmailLog) {
  showDetail.value = true
  detail.value = null
  detailLoading.value = true
  try {
    const res = await api.getEmailLog(log.id)
    detail.value = res.data
  } catch (e: any) {
    toast(e.message || t('admin.email.detailLoadFailed'))
    showDetail.value = false
  } finally {
    detailLoading.value = false
  }
}

function closeDetail() {
  showDetail.value = false
  detail.value = null
}

onMounted(load)
</script>

<template>
  <div>
    <!-- 页头 -->
    <div class="mb-5">
      <h2 class="text-lg font-bold" style="color: var(--text-color);">{{ t('admin.email.title') }}</h2>
      <p class="text-xs mt-1" style="color: var(--text-color); opacity: 0.45;">{{ t('admin.email.subtitle') }}</p>
    </div>

    <!-- 工具栏 -->
    <div class="flex items-center gap-3 flex-wrap mb-4">
      <CustomSelect
        v-model="category"
        @update:modelValue="onCategoryChange"
        :options="categoryOptions"
        min-width="150px"
      />
      <span class="text-xs" style="color: var(--text-color); opacity: 0.4;">
        {{ t('admin.email.records', { n: totalCount }) }}
      </span>
    </div>

    <!-- 列表 -->
    <div class="rounded-xl overflow-hidden" style="background-color: var(--bg-color); border: 1px solid var(--button-border-color);">
      <div v-if="loading" class="text-center py-16 text-sm" style="color: var(--text-color); opacity: 0.4;">
        {{ t('common.loading') }}
      </div>

      <div v-else-if="logs.length === 0" class="py-16 text-center">
        <svg class="w-14 h-14 mx-auto mb-4" style="color: var(--text-color); opacity: 0.25;" fill="none" stroke="currentColor" stroke-width="1" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" d="M3 8l7.89 5.26a2 2 0 002.22 0L21 8M5 19h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z" />
        </svg>
        <p class="text-base font-medium" style="color: var(--text-color); opacity: 0.5;">{{ t('admin.email.emptyTitle') }}</p>
        <p class="text-sm mt-1" style="color: var(--text-color); opacity: 0.4;">{{ t('admin.email.emptyHint') }}</p>
      </div>

      <template v-else>
        <div class="overflow-x-auto thin-scroll">
          <table class="w-full text-sm">
            <thead>
              <tr class="text-xs uppercase tracking-wider" style="border-bottom: 1px solid var(--button-border-color); color: var(--text-color); opacity: 0.5;">
                <th class="text-left px-4 py-3 font-medium">{{ t('admin.email.colTime') }}</th>
                <th class="text-left px-4 py-3 font-medium">{{ t('admin.email.colCategory') }}</th>
                <th class="text-left px-4 py-3 font-medium">{{ t('admin.email.colRecipient') }}</th>
                <th class="text-left px-4 py-3 font-medium">{{ t('admin.email.colSubject') }}</th>
                <th class="text-left px-4 py-3 font-medium">{{ t('admin.email.colStatus') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="log in logs"
                :key="log.id"
                class="cursor-pointer transition-colors hover:bg-black/[0.02] dark:hover:bg-white/[0.03]"
                style="border-bottom: 1px solid var(--button-border-color);"
                @click="openDetail(log)"
              >
                <td class="px-4 py-3 text-xs whitespace-nowrap font-mono" style="color: var(--text-color); opacity: 0.55;">
                  {{ formatDateTime(log.createdAt) }}
                </td>
                <td class="px-4 py-3 whitespace-nowrap">
                  <span class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium border" :class="categoryStyle(log.category)">
                    {{ categoryLabel(log.category) }}
                  </span>
                </td>
                <td class="px-4 py-3 text-xs whitespace-nowrap" style="color: var(--text-color); opacity: 0.7;">
                  {{ log.recipient }}
                </td>
                <td class="px-4 py-3 text-xs max-w-[22rem] truncate" :title="log.subject" style="color: var(--text-color); opacity: 0.75;">
                  {{ log.subject || '-' }}
                </td>
                <td class="px-4 py-3 whitespace-nowrap">
                  <span
                    class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full text-xs font-medium"
                    :class="log.status === 'sent'
                      ? 'bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
                      : 'bg-red-50 dark:bg-red-900/30 text-red-700 dark:text-red-300'"
                  >
                    <span class="w-1.5 h-1.5 rounded-full" :class="log.status === 'sent' ? 'bg-emerald-500' : 'bg-red-500'" />
                    {{ statusLabel(log.status) }}
                  </span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- 分页 -->
        <div v-if="totalPage > 1" class="flex items-center justify-between px-4 py-3" style="border-top: 1px solid var(--button-border-color);">
          <span class="text-xs" style="color: var(--text-color); opacity: 0.5;">
            {{ t('admin.email.pageOf', { page, total: totalPage }) }}
          </span>
          <div class="flex items-center gap-2">
            <button
              @click="prevPage"
              :disabled="page <= 1"
              class="px-3 py-1 text-xs rounded-md border disabled:opacity-30 disabled:cursor-not-allowed transition-colors"
              style="border-color: var(--button-border-color); color: var(--text-color);"
            >{{ t('admin.email.prevPage') }}</button>
            <button
              @click="nextPage"
              :disabled="page >= totalPage"
              class="px-3 py-1 text-xs rounded-md border disabled:opacity-30 disabled:cursor-not-allowed transition-colors"
              style="border-color: var(--button-border-color); color: var(--text-color);"
            >{{ t('admin.email.nextPage') }}</button>
          </div>
        </div>
      </template>
    </div>

    <!-- 详情弹窗 -->
    <div v-if="showDetail" class="fixed inset-0 z-50 flex items-center justify-center bg-black/30 p-4" @click.self="closeDetail">
      <div class="rounded-xl w-full max-w-2xl max-h-[85vh] flex flex-col" style="background-color: var(--bg-color); border: 1px solid var(--button-border-color);">
        <div class="flex items-start justify-between gap-4 px-6 pt-5 pb-4" style="border-bottom: 1px solid var(--button-border-color);">
          <div class="min-w-0">
            <h3 class="text-base font-bold break-words" style="color: var(--text-color);">
              {{ detail?.subject || t('admin.email.detailTitle') }}
            </h3>
            <p class="text-xs mt-1" style="color: var(--text-color); opacity: 0.45;">{{ t('admin.email.detailTitle') }}</p>
          </div>
          <button
            @click="closeDetail"
            class="flex-shrink-0 p-1 rounded-md transition-colors hover:bg-black/[0.05] dark:hover:bg-white/[0.08]"
            style="color: var(--text-color); opacity: 0.5;"
            :aria-label="t('common.close')"
          >
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24" stroke-width="2">
              <path stroke-linecap="round" stroke-linejoin="round" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>

        <div class="px-6 py-5 overflow-y-auto thin-scroll">
          <div v-if="detailLoading" class="text-center py-10 text-sm" style="color: var(--text-color); opacity: 0.4;">
            {{ t('common.loading') }}
          </div>

          <template v-else-if="detail">
            <dl class="grid grid-cols-1 sm:grid-cols-2 gap-x-6 gap-y-4 text-sm">
              <div>
                <dt class="text-xs mb-1" style="color: var(--text-color); opacity: 0.45;">{{ t('admin.email.colCategory') }}</dt>
                <dd>
                  <span class="inline-flex items-center px-2 py-0.5 rounded text-xs font-medium border" :class="categoryStyle(detail.category)">
                    {{ categoryLabel(detail.category) }}
                  </span>
                </dd>
              </div>
              <div>
                <dt class="text-xs mb-1" style="color: var(--text-color); opacity: 0.45;">{{ t('admin.email.colStatus') }}</dt>
                <dd>
                  <span
                    class="inline-flex items-center gap-1.5 px-2 py-0.5 rounded-full text-xs font-medium"
                    :class="detail.status === 'sent'
                      ? 'bg-emerald-50 dark:bg-emerald-500/15 text-emerald-700 dark:text-emerald-300'
                      : 'bg-red-50 dark:bg-red-900/30 text-red-700 dark:text-red-300'"
                  >
                    <span class="w-1.5 h-1.5 rounded-full" :class="detail.status === 'sent' ? 'bg-emerald-500' : 'bg-red-500'" />
                    {{ statusLabel(detail.status) }}
                  </span>
                </dd>
              </div>
              <div class="sm:col-span-2">
                <dt class="text-xs mb-1" style="color: var(--text-color); opacity: 0.45;">{{ t('admin.email.recipient') }}</dt>
                <dd class="break-all" style="color: var(--text-color);">{{ detail.recipient }}</dd>
              </div>
              <div>
                <dt class="text-xs mb-1" style="color: var(--text-color); opacity: 0.45;">{{ t('admin.email.sentAt') }}</dt>
                <dd style="color: var(--text-color);">{{ formatDateTime(detail.createdAt) }}</dd>
              </div>
              <div v-if="detail.serviceName">
                <dt class="text-xs mb-1" style="color: var(--text-color); opacity: 0.45;">{{ t('admin.email.service') }}</dt>
                <dd style="color: var(--text-color);">
                  {{ detail.serviceName }}<span v-if="detail.serviceId" style="opacity: 0.4;"> #{{ detail.serviceId }}</span>
                </dd>
              </div>
              <div v-if="detail.incidentId">
                <dt class="text-xs mb-1" style="color: var(--text-color); opacity: 0.45;">{{ t('admin.email.incident') }}</dt>
                <dd style="color: var(--text-color);">#{{ detail.incidentId }}</dd>
              </div>
            </dl>

            <div
              v-if="detail.status === 'failed' && detail.error"
              class="mt-5 rounded-lg p-3 text-xs leading-relaxed bg-red-50 dark:bg-red-900/20 text-red-700 dark:text-red-300 border border-red-100 dark:border-red-500/20 break-words"
            >
              <div class="font-medium mb-1">{{ t('admin.email.error') }}</div>
              <div class="font-mono">{{ detail.error }}</div>
            </div>

            <div class="mt-5">
              <div class="text-xs font-medium mb-2" style="color: var(--text-color); opacity: 0.5;">{{ t('admin.email.bodyTitle') }}</div>
              <pre
                v-if="detail.body"
                class="text-xs leading-relaxed whitespace-pre-wrap break-words rounded-lg p-4 max-h-80 overflow-y-auto thin-scroll font-mono"
                style="background-color: var(--button-hover-color); color: var(--text-color);"
              >{{ detail.body }}</pre>
              <p v-else class="text-xs" style="color: var(--text-color); opacity: 0.4;">{{ t('admin.email.noBody') }}</p>
            </div>
          </template>
        </div>
      </div>
    </div>
  </div>
</template>
