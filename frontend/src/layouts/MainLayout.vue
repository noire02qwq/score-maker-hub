<script setup lang="ts">
import {
  ChevronBackOutline,
  ChevronForwardOutline,
  HomeOutline,
  ListOutline,
  MoonOutline,
  MusicalNotesOutline,
  SettingsOutline,
  SunnyOutline,
} from '@vicons/ionicons5'
import {
  NButton,
  NIcon,
  NLayout,
  NLayoutSider,
  NMenu,
  useLoadingBar,
  type MenuOption,
} from 'naive-ui'
import { computed, h, onBeforeUnmount, onMounted, ref, type Component } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute, useRouter } from 'vue-router'
import { fetchHealth, type HealthResponse } from '../api/client'
import { useSettingsStore } from '../stores/settings'
import { useThemeStore } from '../stores/theme'

const COLLAPSE_KEY = 'smh-sider-collapsed'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const loadingBar = useLoadingBar()
const themeStore = useThemeStore()
const settingsStore = useSettingsStore()

const removeBeforeHook = router.beforeEach(() => {
  loadingBar.start()
})
const removeAfterHook = router.afterEach(() => {
  loadingBar.finish()
})
const removeErrorHook = router.onError(() => {
  loadingBar.error()
})

onBeforeUnmount(() => {
  removeBeforeHook()
  removeAfterHook()
  removeErrorHook()
})

const collapsed = ref(localStorage.getItem(COLLAPSE_KEY) === '1')
const health = ref<HealthResponse | null>(null)
const backendOnline = ref(false)

function renderIcon(icon: Component) {
  return () => h(NIcon, null, { default: () => h(icon) })
}

const menuOptions = computed<MenuOption[]>(() => [
  { label: t('nav.dashboard'), key: 'dashboard', icon: renderIcon(HomeOutline) },
  { label: t('nav.studio'), key: 'studio', icon: renderIcon(MusicalNotesOutline) },
  { label: t('nav.manage'), key: 'manage', icon: renderIcon(ListOutline) },
  { label: t('nav.settings'), key: 'settings', icon: renderIcon(SettingsOutline) },
])

const activeKey = computed(() => String(route.name || 'dashboard'))
const backendStatusText = computed(() =>
  backendOnline.value
    ? t('nav.backendOnline', { mode: health.value?.storage.mode || 'mysql' })
    : t('nav.backendOffline'),
)
const themeShortLabel = computed(() =>
  themeStore.resolved === 'yamaha-montage' ? 'Montage M8x' : 'Nord Stage 4',
)

function toggleCollapse() {
  collapsed.value = !collapsed.value
  localStorage.setItem(COLLAPSE_KEY, collapsed.value ? '1' : '0')
}

function handleMenuSelect(key: string) {
  void router.push({ name: key })
}

async function refreshHealth() {
  try {
    health.value = await fetchHealth()
    backendOnline.value = true
  } catch {
    backendOnline.value = false
  }
}

function handleQuickThemeToggle() {
  themeStore.toggleQuick()
  void settingsStore.saveSettings({ theme: themeStore.mode }).catch(() => {
    // 后端未连接时仅更新本地主题
  })
}

onMounted(() => {
  void refreshHealth()
})
</script>

<template>
  <NLayout has-sider style="height: 100vh">
    <NLayoutSider
      bordered
      collapse-mode="width"
      :collapsed="collapsed"
      :collapsed-width="64"
      :width="216"
      class="smh-sider"
    >
      <div class="smh-led-bar" />
      <div class="smh-brand" @click="router.push({ name: 'dashboard' })">
        <img src="/favicon.svg" alt="Score Maker Hub" class="smh-brand-icon" />
        <span v-if="!collapsed" class="smh-brand-text">Score Maker Hub</span>
      </div>

      <NMenu
        :value="activeKey"
        :collapsed="collapsed"
        :collapsed-width="64"
        :collapsed-icon-size="22"
        :options="menuOptions"
        @update:value="handleMenuSelect"
      />

      <div class="smh-sider-footer" :class="{ 'is-collapsed': collapsed }">
        <!-- 后端状态 -->
        <div class="smh-sider-status" :title="backendStatusText">
          <span class="smh-status-dot" :class="backendOnline ? 'is-online' : 'is-offline'" />
          <span v-if="!collapsed" class="smh-status-text">{{ backendStatusText }}</span>
        </div>

        <!-- 主题状态 + 切换 -->
        <div v-if="!collapsed" class="smh-sider-theme-row" :title="t('nav.currentTheme', { label: themeShortLabel })">
          <span class="smh-status-text">{{ themeShortLabel }}</span>
          <div class="smh-sider-icon-actions">
            <NButton
              quaternary
              circle
              size="small"
              class="smh-sider-icon-btn"
              :title="themeStore.isDark ? t('nav.switchToLight') : t('nav.switchToDark')"
              :aria-label="t('nav.toggleThemeAria')"
              @click="handleQuickThemeToggle"
            >
              <template #icon>
                <NIcon>
                  <SunnyOutline v-if="themeStore.isDark" />
                  <MoonOutline v-else />
                </NIcon>
              </template>
            </NButton>
            <NButton
              quaternary
              circle
              size="small"
              class="smh-sider-icon-btn"
              :title="t('nav.collapseNav')"
              :aria-label="t('nav.collapseAria')"
              @click="toggleCollapse"
            >
              <template #icon>
                <NIcon><ChevronBackOutline /></NIcon>
              </template>
            </NButton>
          </div>
        </div>

        <!-- 收起态：纯图标堆叠 -->
        <template v-else>
          <NButton
            quaternary
            circle
            size="small"
            class="smh-sider-icon-btn"
            :title="t('nav.currentThemeShort', { label: themeShortLabel })"
            :aria-label="t('nav.toggleThemeAria')"
            @click="handleQuickThemeToggle"
          >
            <template #icon>
              <NIcon>
                <SunnyOutline v-if="themeStore.isDark" />
                <MoonOutline v-else />
              </NIcon>
            </template>
          </NButton>
          <NButton
            quaternary
            circle
            size="small"
            class="smh-sider-icon-btn"
            :title="t('nav.expandNav')"
            :aria-label="t('nav.expandAria')"
            @click="toggleCollapse"
          >
            <template #icon>
              <NIcon><ChevronForwardOutline /></NIcon>
            </template>
          </NButton>
        </template>
      </div>
    </NLayoutSider>

    <NLayout class="smh-main-layout" content-style="height: 100%; overflow: hidden;">
      <div class="smh-main-viewport">
        <router-view v-slot="{ Component, route: currentRoute }">
          <Transition name="smh-page-fade" mode="out-in">
            <component :is="Component" :key="currentRoute.name" />
          </Transition>
        </router-view>
      </div>
    </NLayout>
  </NLayout>
</template>

<style scoped>
.smh-sider {
  display: flex;
  flex-direction: column;
  background: var(--smh-sider-bg) !important;
}

.smh-sider :deep(.n-layout-sider-scroll-container) {
  display: flex;
  flex-direction: column;
  height: 100%;
  background: transparent;
}

.smh-brand {
  height: 54px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  cursor: pointer;
  border-bottom: 1px solid var(--smh-sider-border);
  font-weight: 700;
  color: var(--smh-sider-text);
}

.smh-brand-icon {
  width: 30px;
  height: 30px;
  border-radius: 7px;
  display: block;
  flex: 0 0 auto;
  box-shadow: 0 2px 6px rgba(0, 0, 0, 0.25);
}

.smh-brand-text {
  font-size: 16px;
  letter-spacing: 0.3px;
  white-space: nowrap;
}

.smh-sider-footer {
  margin-top: auto;
  padding: 10px 12px;
  border-top: 1px solid var(--smh-sider-border);
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.smh-sider-footer.is-collapsed {
  align-items: center;
  padding: 10px 0;
}

.smh-sider-status {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 5px 8px;
  border-radius: 7px;
  background: rgba(0, 0, 0, 0.16);
  color: var(--smh-sider-text);
  font-size: 12px;
  white-space: nowrap;
  overflow: hidden;
}

.smh-sider-footer.is-collapsed .smh-sider-status {
  padding: 6px;
  justify-content: center;
}

.smh-status-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex: 0 0 auto;
}

.smh-status-dot.is-online {
  background: #4ade80;
  box-shadow: 0 0 6px rgba(74, 222, 128, 0.8);
}

.smh-status-dot.is-offline {
  background: #fbbf24;
  box-shadow: 0 0 6px rgba(251, 191, 36, 0.7);
}

.smh-status-text {
  color: var(--smh-sider-text);
  font-size: 12px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  opacity: 0.92;
}

.smh-sider-theme-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 6px;
  padding-left: 4px;
}

.smh-sider-icon-actions {
  display: inline-flex;
  align-items: center;
  gap: 2px;
}

.smh-sider-icon-btn {
  color: var(--smh-sider-text);
}

.smh-sider-icon-btn:hover {
  background: rgba(255, 255, 255, 0.16);
}

.smh-main-viewport {
  height: 100vh;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  background: var(--smh-bg);
}
</style>
