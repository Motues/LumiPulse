<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { RouterLink } from 'vue-router'
import { siteName, siteIcon, subEnabledAny } from '../composables/useSiteConfig'
import { useDarkMode } from '../composables/useDarkMode'
import { useI18n } from '../composables/useI18n'

/**
 * 公开页顶部导航（首页与事件详情页共用），含主题切换。
 * 两处原本各有一份重复实现，抽出来同时解决 i18n 与后续维护问题。
 * 语言切换只在页脚提供，顶部不再保留入口，避免同一功能出现两个入口。
 * 主题按钮直接循环切换：浅色 → 深色 → 跟随系统 → 浅色，不再弹出菜单。
 */
defineProps<{
  onSubscribe: () => void
}>()

const { themeMode, toggle } = useDarkMode()
const { t } = useI18n()

/** 页面滚动后才显示顶部栏边框，位于页面顶部时保持无边框 */
const scrolled = ref(false)

function onScroll() {
  scrolled.value = window.scrollY > 0
}

onMounted(() => {
  onScroll()
  window.addEventListener('scroll', onScroll, { passive: true })
})

onUnmounted(() => {
  window.removeEventListener('scroll', onScroll)
})
</script>

<template>
  <!-- 悬浮吸顶导航：与内容同宽，滚动时保持毛玻璃效果 -->
  <div class="header-shell sticky top-0 z-40 pt-3">
    <nav class="max-w-[864px] mx-auto px-6">
      <div
        class="glass-bar h-14 rounded-2xl flex items-center justify-between pl-4 pr-[9px]"
        :class="{ 'is-scrolled': scrolled }"
      >
        <RouterLink
          to="/"
          class="flex items-center gap-2.5 min-w-0 transition-opacity hover:opacity-70"
          :title="t('common.backToStatus')"
        >
          <img v-if="siteIcon" :src="siteIcon" class="w-6 h-6 object-contain flex-shrink-0" />
          <img v-else src="/assets/logo.svg" class="w-6 h-6 object-contain flex-shrink-0" />
          <span class="text-lg font-bold tracking-tight truncate" style="color: var(--text-color);">{{ siteName }}</span>
        </RouterLink>
        <div class="flex items-center gap-2 flex-shrink-0">
          <a v-if="subEnabledAny" href="#" @click.prevent="onSubscribe" class="btn-ghost h-9 px-3.5 inline-flex items-center text-sm font-medium rounded-xl">{{ t('header.subscribe') }}</a>

          <!-- 主题切换：点击直接循环，浅色 → 深色 → 跟随系统 -->
          <button
            @click="toggle"
            class="btn-ghost w-9 h-9 inline-flex items-center justify-center rounded-xl"
            :title="t('header.switchTheme')"
            :aria-label="t('header.switchTheme')"
          >
            <svg v-if="themeMode === 'light'" class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24" stroke-width="2">
              <path stroke-linecap="round" stroke-linejoin="round" d="M12 3v1m0 16v1m9-9h-1M4 12H3m15.364 6.364l-.707-.707M6.343 6.343l-.707-.707m12.728 0l-.707.707M6.343 17.657l-.707.707M16 12a4 4 0 11-8 0 4 4 0 018 0z" />
            </svg>
            <svg v-else-if="themeMode === 'dark'" class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
              <path d="M20.985 12.486a9 9 0 1 1-9.473-9.472c.405-.022.617.46.402.803a6 6 0 0 0 8.268 8.268c.344-.215.825-.004.803.401" />
            </svg>
            <svg v-else class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24" stroke-width="1.5">
              <path stroke-linecap="round" stroke-linejoin="round" d="M9 17.25v1.007a3 3 0 01-.879 2.122L7.5 21h9l-.621-.621A3 3 0 0115 18.257V17.25m6-12V15a2.25 2.25 0 01-2.25 2.25H5.25A2.25 2.25 0 013 15V5.25A2.25 2.25 0 015.25 3h13.5A2.25 2.25 0 0121 5.25z" />
            </svg>
          </button>
        </div>
      </div>
    </nav>
  </div>
</template>

<style scoped>
/* 顶部留白里淡出滚动内容，避免栏上方的 12px 缝隙露出锐利内容 */
.header-shell::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  height: 0.75rem;
  background: linear-gradient(to bottom, var(--bg-color), transparent);
  pointer-events: none;
}
.btn-ghost {
  color: var(--text-color);
  border: 1px solid var(--glass-border);
  background-color: transparent;
  transition: background-color 0.2s ease, transform 0.1s ease;
  -webkit-tap-highlight-color: transparent;
}
.btn-ghost:hover {
  background-color: var(--button-hover-color);
}
.btn-ghost:active {
  background-color: var(--button-hover-color);
  transform: scale(0.88);
}
</style>
