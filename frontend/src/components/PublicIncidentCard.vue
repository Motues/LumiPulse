<script setup lang="ts">
import { useRouter } from 'vue-router'
import type { Incident } from '../api/types'
import { useI18n } from '../composables/useI18n'

/** 公开首页与公开事件列表页共用的事件卡片 */
const props = defineProps<{
  incident: Incident
}>()

const router = useRouter()
const { t, formatDateWithWeekday } = useI18n()

function incidentStatusLabel(status: string): string {
  const key = `incident.status.${status}`
  const label = t(key)
  return label === key ? status : label
}

function open() {
  router.push(`/incidents/${props.incident.publicHash}`)
}
</script>

<template>
  <div
    class="px-6 py-5 cursor-pointer transition-colors hover:bg-[var(--card-hover)]"
    @click="open"
  >
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-2">
      <div class="flex items-center gap-2 min-w-0">
        <h3 class="text-base font-bold truncate" :class="{
          'text-red-500 dark:text-red-400': incident.impact === 'critical',
          'text-orange-500 dark:text-orange-400': incident.impact === 'major',
          'text-yellow-500 dark:text-yellow-400': incident.impact === 'minor',
        }">{{ incident.title }}</h3>
        <span v-if="incident.updates && incident.updates.length > 0" class="text-xs font-medium px-2 py-0.5 rounded flex-shrink-0" :class="{
          'bg-orange-100 text-orange-700 dark:bg-orange-900/30 dark:text-orange-400': incident.updates[incident.updates.length - 1].status === 'investigating' || incident.updates[incident.updates.length - 1].status === 'identified',
          'bg-blue-100 text-blue-700 dark:bg-blue-900/30 dark:text-blue-400': incident.updates[incident.updates.length - 1].status === 'monitoring',
          'bg-green-100 text-green-700 dark:bg-green-900/30 dark:text-green-400': incident.updates[incident.updates.length - 1].status === 'resolved',
        }">{{ incidentStatusLabel(incident.updates[incident.updates.length - 1].status) }}</span>
      </div>
      <div class="text-sm font-medium flex-shrink-0" style="color: var(--text-color); opacity: 0.5;">{{ formatDateWithWeekday(incident.createdAt) }}</div>
    </div>
    <p v-if="incident.updates && incident.updates.length > 0" class="text-sm mt-2" style="color: var(--text-color); opacity: 0.5;">
      {{ incident.updates[incident.updates.length - 1].content }}
    </p>
  </div>
</template>
