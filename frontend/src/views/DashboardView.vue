<script setup lang="ts">
import { BookOutline, MusicalNotesOutline, SettingsOutline } from '@vicons/ionicons5'
import { NButton, NCard, NEmpty, NIcon, NProgress, NSkeleton, NSpace, NStatistic, NTag } from 'naive-ui'
import { onBeforeUnmount, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import type { Task } from '../api/client'
import AppPageHeader from '../components/layout/AppPageHeader.vue'
import { useSettingsStore } from '../stores/settings'
import { useTasksStore } from '../stores/tasks'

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
    <AppPageHeader title="主页看板">
      <template #right>
        <NButton
          size="small"
          class="smh-hdr-btn"
          @click="router.push({ name: 'settings', hash: '#user-guide' })"
        >
          <template #icon><NIcon><BookOutline /></NIcon></template>
          使用说明
        </NButton>
      </template>
    </AppPageHeader>
    <div class="smh-dashboard-fit">
    <NCard class="smh-hero" size="small">
      <div class="smh-hero-inner">
        <div>
          <h1 style="margin: 0 0 6px; font-size: 24px">数字乐谱手稿工坊</h1>
          <div class="heti smh-prose">
            <p style="margin: 0">
              聚合 DuET、MuScriptor、Transkun、ByteDance Piano 与 Aria-AMT
              五大开源扒谱模型，提供统一配置、串行排队、实时音符块轨与多格式乐谱预览。
            </p>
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
          开始制谱
        </NButton>
      </div>
    </NCard>

    <div class="smh-kpi-row">
      <NCard size="small" class="smh-stat-card" hoverable @click="router.push({ name: 'manage', query: { tab: 'draft' } })">
        <NStatistic label="配置中" :value="tasksStore.counts.draft" />
      </NCard>
      <NCard size="small" class="smh-stat-card" hoverable @click="router.push({ name: 'manage', query: { tab: 'queue' } })">
        <NStatistic label="排队运行中" :value="tasksStore.counts.queue" />
      </NCard>
      <NCard size="small" class="smh-stat-card" hoverable @click="router.push({ name: 'manage', query: { tab: 'completed' } })">
        <NStatistic label="已完成" :value="tasksStore.counts.completed" />
      </NCard>
    </div>

    <div class="smh-recent-grid">
      <NCard size="small" title="最近配置中" class="smh-recent-card">
        <Transition name="smh-fade-fast" mode="out-in">
          <NSkeleton v-if="tasksStore.dashboardLoading && !tasksStore.dashboard" key="sk-draft" text :repeat="3" />
          <NEmpty
            v-else-if="!tasksStore.dashboard?.recent.draft.length"
            key="empty-draft"
            description="暂无配置中任务"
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

      <NCard size="small" title="最近排队运行中" class="smh-recent-card">
        <Transition name="smh-fade-fast" mode="out-in">
          <NSkeleton v-if="tasksStore.dashboardLoading && !tasksStore.dashboard" key="sk-queue" text :repeat="3" />
          <NEmpty
            v-else-if="!tasksStore.dashboard?.recent.queue.length"
            key="empty-queue"
            description="当前队列空闲"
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
                    {{ t.status === 'running' ? '运行中' : '排队' }}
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

      <NCard size="small" title="最近已完成" class="smh-recent-card">
        <Transition name="smh-fade-fast" mode="out-in">
          <NSkeleton v-if="tasksStore.dashboardLoading && !tasksStore.dashboard" key="sk-done" text :repeat="3" />
          <NEmpty
            v-else-if="!tasksStore.dashboard?.recent.completed.length"
            key="empty-done"
            description="暂无已完成任务"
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
                {{ t.status === 'failed' ? '失败' : '已完成' }}
              </NTag>
            </div>
          </NSpace>
        </Transition>
      </NCard>
    </div>

    <NCard size="small" title="环境与模型就绪状态" class="smh-env-card">
      <template #header-extra>
        <NSpace :size="6">
          <NButton
            size="small"
            quaternary
            type="primary"
            @click="router.push({ name: 'settings', hash: '#user-guide' })"
          >
            <template #icon><NIcon><BookOutline /></NIcon></template>
            查看使用说明
          </NButton>
          <NButton size="small" quaternary type="primary" @click="router.push({ name: 'settings' })">
            <template #icon><NIcon><SettingsOutline /></NIcon></template>
            进入设置
          </NButton>
        </NSpace>
      </template>
      <NSpace :size="10" wrap>
        <NTag :type="settingsStore.cudaAvailable ? 'success' : 'warning'">
          CUDA：{{ settingsStore.cudaAvailable ? '联合校验通过' : '未就绪（点击设置检测）' }}
        </NTag>
        <NTag :type="settingsStore.hfTokenConfigured ? 'success' : 'warning'">
          HF Token：{{ settingsStore.hfTokenConfigured ? '已配置' : '未配置（MuScriptor 受限）' }}
        </NTag>
        <NTag :type="settingsStore.readyWeightsCount > 0 ? 'success' : 'default'">
          模型权重：{{ settingsStore.readyWeightsCount }} / {{ settingsStore.weights.length || 7 }} 就绪
        </NTag>
        <NTag type="info"> 默认端口：<span class="smh-mono">947</span> </NTag>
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
