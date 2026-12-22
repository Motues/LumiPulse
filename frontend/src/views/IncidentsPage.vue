<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { api } from '../api/client'
import type { Incident } from '../api/types'
import PublicHeader from '../components/PublicHeader.vue'
import PublicFooter from '../components/PublicFooter.vue'
import PublicSubscribeModal from '../components/PublicSubscribeModal.vue'
import PublicIncidentCard from '../components/PublicIncidentCard.vue'
import { useI18n } from '../composables/useI18n'

const router = useRouter()
const { t } = useI18n()

const incidents = ref<Incident[]>([])
const page = ref(1)
const totalPage = ref(0)
const limit = 10
const loading = ref(true)
const error = ref('')
const showSubscribeModal = ref(false)

async function load() {
  loading.value = true
  error.value = ''
  try {
    const res = await api.getPublicIncidents(page.value, limit)
    incidents.value = res.data.incidents || []
    totalPage.value = res.data.pagination.totalPage
  } catch (e: any) {
    error.value = e.message || t('common.loadFailed')
    incidents.value = []
    totalPage.value = 0
  } finally {
    loading.value = false
  }
}

function goPage(p: number) {
  if (p < 1 || p > totalPage.value || p === page.value) return
  page.value = p
  load()
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

onMounted(load)
</script>

<template>
  <PublicHeader :on-subscribe="() => (showSubscribeModal = true)" />

  <main class="max-w-[864px] mx-auto px-6 pt-6 pb-10">
    <div class="flex items-center mb-5">
      <button @click="router.push('/')" class="flex items-center gap-1.5 text-sm transition-opacity" style="color: var(--text-color); opacity: 0.5;" @mouseenter="($event.currentTarget as HTMLElement).style.opacity = '0.8'" @mouseleave="($event.currentTarget as HTMLElement).style.opacity = '0.5'">
        <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24" stroke-width="2"><path stroke-linecap="round" stroke-linejoin="round" d="M15 19l-7-7 7-7" /></svg>
        {{ t('common.backToStatus') }}
      </button>
    </div>

    <h1 class="text-2xl font-bold mb-5" style="color: var(--text-color);">{{ t('home.pastIncidents') }}</h1>

    <div v-if="loading" class="text-center py-20" style="color: var(--text-color); opacity: 0.4;">{{ t('common.loading') }}</div>
    <div v-else-if="error" class="text-center py-20 text-red-500">{{ error }}</div>

    <template v-else>
      <div v-if="incidents.length === 0" class="rounded-2xl py-16 text-center text-sm" style="border: 1px solid var(--button-border-color); color: var(--text-color); opacity: 0.4;">
        {{ t('incidents.empty') }}
      </div>
      <div v-else class="rounded-2xl overflow-hidden" style="border: 1px solid var(--button-border-color);">
        <template v-for="(inc, idx) in incidents" :key="inc.publicHash">
          <PublicIncidentCard :incident="inc" />
          <div v-if="idx < incidents.length - 1" class="h-px mx-6" style="background-color: var(--button-border-color);" />
        </template>
      </div>

      <div v-if="totalPage > 1" class="flex items-center justify-center gap-2 mt-5">
        <button
          @click="goPage(page - 1)"
          :disabled="page <= 1"
          class="px-3 py-1.5 text-sm rounded-lg disabled:opacity-30 disabled:cursor-not-allowed transition-colors"
          style="border: 1px solid var(--button-border-color); color: var(--text-color); opacity: 0.7;"
        >
          {{ t('incidents.prevPage') }}
        </button>
        <span class="text-sm px-3" style="color: var(--text-color); opacity: 0.5;">
          {{ t('incidents.pageOf', { page, total: totalPage }) }}
        </span>
        <button
          @click="goPage(page + 1)"
          :disabled="page >= totalPage"
          class="px-3 py-1.5 text-sm rounded-lg disabled:opacity-30 disabled:cursor-not-allowed transition-colors"
          style="border: 1px solid var(--button-border-color); color: var(--text-color); opacity: 0.7;"
        >
          {{ t('incidents.nextPage') }}
        </button>
      </div>
    </template>
  </main>

  <PublicFooter />

  <PublicSubscribeModal
    v-if="showSubscribeModal"
    @close="showSubscribeModal = false"
  />
</template>
