<script setup lang="ts">
import { BookOutline, MusicalNotesOutline, SettingsOutline } from '@vicons/ionicons5'
import { NButton, NCard, NEmpty, NIcon, NProgress, NSkeleton, NSpace, NStatistic, NTag } from 'naive-ui'
import { computed, onBeforeUnmount, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import type { Task } from '../api/client'
import AppPageHeader from '../components/layout/AppPageHeader.vue'
import { useSettingsStore } from '../stores/settings'
import { useTasksStore } from '../stores/tasks'

const { t: tr, locale } = useI18n()
const isZh = computed(() => locale.value === 'zh-CN')
const router = useRouter()
const settingsStore = useSettingsStore()
const tasksStore = useTasksStore()

function openTask(task: Task) {
  const tab = task.status === 'completed' ? 'preview' : 'compose'
  void router.push({ name: 'studio', query: { task: task.id, tab } })
}

onMounted(() => {
  void Promise.all([settingsStore.loadAll(), tasksStore.loadDashboard()])
})

onBeforeUnmount(() => {
  tasksStore.stopPolling()
})
</script>

<template>
  <div class="smh-page-shell">
    <AppPageHeader :title="tr('dashboard.headerTitle')">
      <template #right>
        <NButton
          size="small"
          class="smh-hdr-btn"
          @click="router.push({ name: 'settings', hash: '#user-guide' })"
        >
          <template #icon><NIcon><BookOutline /></NIcon></template>
          {{ tr('dashboard.userGuideBtn') }}
        </NButton>
      </template>
    </AppPageHeader>
    <div class="smh-dashboard-fit">
    <NCard class="smh-hero" size="small">
      <div class="smh-hero-inner">
        <div>
          <h1 style="margin: 0 0 6px; font-size: 24px">{{ tr('dashboard.heroTitle') }}</h1>
          <div :class="isZh ? 'heti smh-prose' : 'smh-prose'">
            <p style="margin: 0">{{ tr('dashboard.heroDesc') }}</p>
          </div>
        </div>
        <NButton
          type="primary"
          size="large"
          class="smh-cta"
          @click="router.push({ name: 'studio', query: { new: '1' } })"
        >
          <template #icon>
            <NIcon><MusicalNotesOutline /></NIcon>
          </template>
          {{ tr('dashboard.ctaStart') }}
        </NButton>
      </div>
    </NCard>

    <div class="smh-kpi-row">
      <NCard size="small" class="smh-stat-card" hoverable @click="router.push({ name: 'manage', query: { tab: 'draft' } })">
        <NStatistic :label="tr('dashboard.kpiDraft')" :value="tasksStore.counts.draft" />
      </NCard>
      <NCard size="small" class="smh-stat-card" hoverable @click="router.push({ name: 'manage', query: { tab: 'queue' } })">
        <NStatistic :label="tr('dashboard.kpiQueue')" :value="tasksStore.counts.queue" />
      </NCard>
      <NCard size="small" class="smh-stat-card" hoverable @click="router.push({ name: 'manage', query: { tab: 'completed' } })">
        <NStatistic :label="tr('dashboard.kpiCompleted')" :value="tasksStore.counts.completed" />
      </NCard>
    </div>

    <div class="smh-recent-grid">
      <NCard size="small" :title="tr('dashboard.recentDraft')" class="smh-recent-card">
        <Transition name="smh-fade-fast" mode="out-in">
          <NSkeleton v-if="tasksStore.dashboardLoading && !tasksStore.dashboard" key="sk-draft" text :repeat="3" />
          <NEmpty
            v-else-if="!tasksStore.dashboard?.recent.draft.length"
            key="empty-draft"
            :description="tr('dashboard.emptyDraft')"
            size="small"
          />
          <NSpace v-else key="list-draft" vertical :size="8">
            <div
              v-for="t in tasksStore.dashboard.recent.draft"
              :key="t.id"
              class="smh-recent-item"
              @click="openTask(t)"
            >
              <span class="smh-recent-name">{{ t.name }}</span>
              <NTag size="tiny" :bordered="false">{{ t.model_id }}</NTag>
            </div>
          </NSpace>
        </Transition>
      </NCard>

      <NCard size="small" :title="tr('dashboard.recentQueue')" class="smh-recent-card">
        <Transition name="smh-fade-fast" mode="out-in">
          <NSkeleton v-if="tasksStore.dashboardLoading && !tasksStore.dashboard" key="sk-queue" text :repeat="3" />
          <NEmpty
            v-else-if="!tasksStore.dashboard?.recent.queue.length"
            key="empty-queue"
            :description="tr('dashboard.emptyQueue')"
            size="small"
          />
          <NSpace v-else key="list-queue" vertical :size="8">
            <div
              v-for="t in tasksStore.dashboard.recent.queue"
              :key="t.id"
              class="smh-recent-item"
              @click="openTask(t)"
            >
              <div style="flex: 1; min-width: 0">
                <div style="display: flex; justify-content: space-between; gap: 8px">
                  <span class="smh-recent-name">{{ t.name }}</span>
                  <NTag size="tiny" :type="t.status === 'running' ? 'info' : 'warning'">
                    {{ t.status === 'running' ? tr('status.running') : tr('status.queueBadge') }}
                  </NTag>
                </div>
                <NProgress
                  v-if="t.status === 'running'"
                  type="line"
                  :percentage="t.progress"
                  processing
                  :height="6"
                  style="margin-top: 4px"
                />
              </div>
            </div>
          </NSpace>
        </Transition>
      </NCard>

      <NCard size="small" :title="tr('dashboard.recentCompleted')" class="smh-recent-card">
        <Transition name="smh-fade-fast" mode="out-in">
          <NSkeleton v-if="tasksStore.dashboardLoading && !tasksStore.dashboard" key="sk-done" text :repeat="3" />
          <NEmpty
            v-else-if="!tasksStore.dashboard?.recent.completed.length"
            key="empty-done"
            :description="tr('dashboard.emptyCompleted')"
            size="small"
          />
          <NSpace v-else key="list-done" vertical :size="8">
            <div
              v-for="t in tasksStore.dashboard.recent.completed"
              :key="t.id"
              class="smh-recent-item"
              @click="openTask(t)"
            >
              <span class="smh-recent-name">{{ t.name }}</span>
              <NTag size="tiny" :type="t.status === 'failed' ? 'error' : 'success'">
                {{ t.status === 'failed' ? tr('status.failed') : tr('status.completed') }}
              </NTag>
            </div>
          </NSpace>
        </Transition>
      </NCard>
    </div>

    <NCard size="small" :title="tr('dashboard.envTitle')" class="smh-env-card">
      <template #header-extra>
        <NSpace :size="6">
          <NButton
            size="small"
            quaternary
            type="primary"
            @click="router.push({ name: 'settings', hash: '#user-guide' })"
          >
            <template #icon><NIcon><BookOutline /></NIcon></template>
            {{ tr('dashboard.viewGuide') }}
          </NButton>
          <NButton size="small" quaternary type="primary" @click="router.push({ name: 'settings' })">
            <template #icon><NIcon><SettingsOutline /></NIcon></template>
            {{ tr('dashboard.openSettings') }}
          </NButton>
        </NSpace>
      </template>
      <NSpace :size="10" wrap>
        <NTag :type="settingsStore.cudaAvailable ? 'success' : 'warning'">
          {{ settingsStore.cudaAvailable ? tr('dashboard.cudaTagOk') : tr('dashboard.cudaTagMissing') }}
        </NTag>
        <NTag :type="settingsStore.hfTokenConfigured ? 'success' : 'warning'">
          {{ settingsStore.hfTokenConfigured ? tr('dashboard.hfTagOk') : tr('dashboard.hfTagMissing') }}
        </NTag>
        <NTag :type="settingsStore.readyWeightsCount > 0 ? 'success' : 'default'">
          {{ tr('dashboard.weightsTag', { ready: settingsStore.readyWeightsCount, total: settingsStore.weights.length || 7 }) }}
        </NTag>
        <NTag type="info"> {{ tr('dashboard.defaultPortTag') }}<span class="smh-mono">947</span> </NTag>
      </NSpace>
    </NCard>
    </div>
  </div>
</template>

<style scoped>
.smh-page-shell {
  height: 100%;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.smh-dashboard-fit {
  flex: 1 1 0;
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-height: 0;
  padding: 14px 18px;
  overflow: hidden;
}

.smh-hero {
  flex: 0 0 auto;
  background: var(--smh-hero-bg);
  border-left: 5px solid var(--smh-primary);
}

.smh-kpi-row {
  flex: 0 0 auto;
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
}

.smh-stat-card {
  cursor: pointer;
  border-top: 3px solid var(--smh-border);
  transition: border-color 0.15s ease, transform 0.15s ease;
}

.smh-stat-card:hover {
  border-top-color: var(--smh-primary);
  transform: translateY(-2px);
}

.smh-recent-grid {
  flex: 1 1 0;
  min-height: 0;
  display: grid;
  grid-template-columns: repeat(3, minmax(0, 1fr));
  gap: 12px;
}

.smh-recent-card {
  height: 100%;
  display: flex;
  flex-direction: column;
  min-height: 0;
  overflow: hidden;
}

.smh-recent-card :deep(.n-card__content) {
  flex: 1 1 0;
  min-height: 0;
  overflow-y: auto;
}

.smh-env-card {
  flex: 0 0 auto;
}

.smh-hero-inner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20px;
  flex-wrap: wrap;
}

.smh-cta {
  min-width: 170px;
  height: 48px;
  font-size: 16px;
  font-weight: 700;
}

.smh-recent-item {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding: 6px 8px;
  border-radius: 6px;
  cursor: pointer;
  background: var(--smh-surface-muted);
  transition: background-color 0.15s ease, transform 0.15s ease;
}

.smh-recent-item:hover {
  outline: 1px solid var(--smh-primary);
  transform: translateX(2px);
}

.smh-recent-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 13px;
}

@media (max-width: 900px) {
  .smh-dashboard-fit {
    overflow-y: auto;
  }
  .smh-kpi-row,
  .smh-recent-grid {
    grid-template-columns: 1fr;
  }
}
</style>
