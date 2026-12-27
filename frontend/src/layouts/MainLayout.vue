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
  NLayoutContent,
  NLayoutHeader,
  NLayoutSider,
  NMenu,
  NSpace,
  NTag,
  type MenuOption,
} from 'naive-ui'
import { computed, h, onMounted, ref, type Component } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { fetchHealth, type HealthResponse } from '../api/client'
import { useSettingsStore } from '../stores/settings'
import { useThemeStore } from '../stores/theme'

const COLLAPSE_KEY = 'smh-sider-collapsed'

const route = useRoute()
const router = useRouter()
const themeStore = useThemeStore()
const settingsStore = useSettingsStore()

const collapsed = ref(localStorage.getItem(COLLAPSE_KEY) === '1')
const health = ref<HealthResponse | null>(null)
const backendOnline = ref(false)

function renderIcon(icon: Component) {
  return () => h(NIcon, null, { default: () => h(icon) })
}

const menuOptions: MenuOption[] = [
  { label: '主页', key: 'dashboard', icon: renderIcon(HomeOutline) },
  { label: '制作', key: 'studio', icon: renderIcon(MusicalNotesOutline) },
  { label: '管理', key: 'manage', icon: renderIcon(ListOutline) },
  { label: '设置', key: 'settings', icon: renderIcon(SettingsOutline) },
]

const activeKey = computed(() => String(route.name || 'dashboard'))
const pageTitle = computed(() => String(route.meta.title || '主页看板'))
const isScrollPage = computed(() => route.name === 'settings')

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
      :width="220"
      class="smh-sider"
    >
      <div class="smh-led-bar" />
      <div class="smh-brand" @click="router.push({ name: 'dashboard' })">
        <span class="smh-brand-mark">♪</span>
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

      <div class="smh-sider-footer">
        <NButton
          quaternary
          block
          :aria-label="collapsed ? '展开侧边栏' : '收起侧边栏'"
          @click="toggleCollapse"
        >
          <template #icon>
            <NIcon>
              <ChevronForwardOutline v-if="collapsed" />
              <ChevronBackOutline v-else />
            </NIcon>
          </template>
          <span v-if="!collapsed">收起导航</span>
        </NButton>
      </div>
    </NLayoutSider>

    <NLayout>
      <NLayoutHeader bordered class="smh-header">
        <span class="smh-header-title">{{ pageTitle }}</span>
        <NSpace align="center" :size="12">
          <NTag
            :type="backendOnline ? 'success' : 'warning'"
            size="small"
            round
            class="smh-header-tag"
          >
            {{ backendOnline ? `后端在线 · ${health?.storage.mode || 'mysql'}` : '后端未连接' }}
          </NTag>
          <NTag
            size="small"
            round
            :bordered="false"
            :type="themeStore.isDark ? 'info' : 'error'"
            class="smh-header-tag"
          >
            {{ themeStore.resolved === 'yamaha-montage' ? 'Yamaha Montage M8x' : 'Nord Stage 4' }}
          </NTag>
          <NButton
            quaternary
            circle
            class="smh-header-btn"
            :title="themeStore.isDark ? '切换至 Nord Stage 4（浅色）' : '切换至 Yamaha Montage M8x（深色）'"
            @click="handleQuickThemeToggle"
            aria-label="切换明暗主题"
          >
            <template #icon>
              <NIcon>
                <SunnyOutline v-if="themeStore.isDark" />
                <MoonOutline v-else />
              </NIcon>
            </template>
          </NButton>
        </NSpace>
      </NLayoutHeader>

      <NLayoutContent
        :class="['smh-content', isScrollPage ? 'smh-content--scroll' : 'smh-content--fit']"
        :native-scrollbar="false"
      >
        <router-view />
      </NLayoutContent>
    </NLayout>
  </NLayout>
</template>

<style scoped>
.smh-sider {
  display: flex;
  flex-direction: column;
  background: var(--smh-sider-bg);
}

.smh-sider :deep(.n-layout-sider-scroll-container) {
  display: flex;
  flex-direction: column;
  height: 100%;
  background: transparent;
}

.smh-brand {
  height: 56px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 10px;
  cursor: pointer;
  border-bottom: 1px solid var(--smh-sider-border);
  font-weight: 700;
  color: var(--smh-sider-text);
}

.smh-brand-mark {
  font-size: 22px;
  color: var(--smh-sider-mark);
}

.smh-brand-text {
  font-size: 16px;
  letter-spacing: 0.3px;
  white-space: nowrap;
}

.smh-sider-footer {
  margin-top: auto;
  padding: 10px;
  border-top: 1px solid var(--smh-sider-border);
}

.smh-sider-footer :deep(.n-button) {
  color: var(--smh-sider-text);
}

.smh-header {
  height: 56px;
  padding: 0 20px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: var(--smh-header-bg);
  color: var(--smh-header-text);
  border-bottom: 1px solid var(--smh-sider-border);
}

.smh-header-title {
  font-size: 17px;
  font-weight: 700;
  color: var(--smh-header-text);
}

.smh-header-btn {
  color: var(--smh-header-text);
}

html[data-theme='nord-stage'] .smh-header-tag {
  background: rgba(255, 255, 255, 0.94);
}

.smh-content {
  height: calc(100vh - 56px);
  background: var(--smh-bg);
}

.smh-content--scroll {
  overflow-y: auto;
  padding: 20px;
}

.smh-content--fit {
  overflow: hidden;
  padding: 14px 18px;
}

.smh-content--fit :deep(.n-layout-scroll-container) {
  height: 100%;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
</style>
