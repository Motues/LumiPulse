<script setup lang="ts">
import { computed } from 'vue'
import type { ServiceTimeline, TimelineSegment } from '../api/types'
import { useI18n } from '../composables/useI18n'

/** 事件详情页单个服务的状态时间线（公开端与管理端共用） */
const props = defineProps<{
  timeline: ServiceTimeline
}>()

const { t, formatTime, formatFullDateTime } = useI18n()

const colors: Record<string, string> = {
  operational: '#34a761',
  degraded: '#fda305',
  outage: '#df2d2a',
  maintenance: '#3b82f6',
}

const statusLabel = computed<Record<string, string>>(() => ({
  operational: t('status.operational'),
  degraded: t('status.degraded'),
  outage: t('status.outage'),
  maintenance: t('status.maintenance'),
}))

const startMs = computed(() => new Date(props.timeline.start).getTime())
const endMs = computed(() => new Date(props.timeline.end).getTime())
const totalMs = computed(() => Math.max(1, endMs.value - startMs.value))

function segmentWidth(seg: TimelineSegment): string {
  const s = new Date(seg.start).getTime()
  const e = new Date(seg.end).getTime()
  const pct = Math.max(0, Math.min(100, ((e - s) / totalMs.value) * 100))
  return `${pct}%`
}

function segmentColor(status: string): string {
  return colors[status] || colors.operational
}

function segmentTitle(seg: TimelineSegment): string {
  const label = statusLabel.value[seg.status] || seg.status
  return `${label} · ${formatFullDateTime(seg.start)} ~ ${formatFullDateTime(seg.end)}`
}

const serviceName = computed(() => props.timeline.serviceName || t('home.serviceLabel', { id: props.timeline.serviceId }))
</script>

<template>
  <div class="py-3 first:pt-0 last:pb-0">
    <div class="flex items-center justify-between gap-3 mb-2">
      <span class="text-sm font-medium truncate" style="color: var(--text-color);">{{ serviceName }}</span>
      <span class="text-xs flex-shrink-0 tabular-nums" style="color: var(--text-color); opacity: 0.45;">
        {{ formatTime(timeline.start) }} – {{ formatTime(timeline.end) }}
      </span>
    </div>
    <div
      class="flex w-full h-4 sm:h-5 rounded-md overflow-hidden"
      style="background-color: var(--button-hover-color);"
      role="img"
      :aria-label="t('home.serviceTimeline') + ': ' + serviceName"
    >
      <div
        v-for="(seg, idx) in timeline.segments"
        :key="idx"
        class="h-full transition-opacity hover:opacity-80"
        :style="{ width: segmentWidth(seg), backgroundColor: segmentColor(seg.status) }"
        :title="segmentTitle(seg)"
      />
    </div>
  </div>
</template>
