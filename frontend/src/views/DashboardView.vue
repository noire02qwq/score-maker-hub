<script setup lang="ts">
import { MusicalNotesOutline, SettingsOutline } from '@vicons/ionicons5'
import { NButton, NCard, NEmpty, NGrid, NGi, NIcon, NProgress, NSpace, NStatistic, NTag } from 'naive-ui'
import { onBeforeUnmount, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import type { Task } from '../api/client'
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
  <NSpace vertical :size="20">
    <NCard class="smh-hero">
      <div class="smh-hero-inner">
        <div>
          <h1 style="margin: 0 0 8px; font-size: 28px">数字乐谱手稿工坊</h1>
          <div class="heti smh-prose">
            <p>
              聚合 DuET、MuScriptor、Transkun、ByteDance Piano 与 Aria-AMT
              五大开源扒谱模型，提供统一配置、串行排队、实时音符块轨与多格式乐谱预览。
            </p>
          </div>
        </div>
        <NButton
          type="primary"
          size="large"
          class="smh-cta"
          @click="router.push({ name: 'studio' })"
        >
          <template #icon>
            <NIcon><MusicalNotesOutline /></NIcon>
          </template>
          开始制谱
        </NButton>
      </div>
    </NCard>

    <NGrid :cols="3" :x-gap="16" :y-gap="16" responsive="screen" item-responsive>
      <NGi span="3 m:1">
        <NCard class="smh-stat-card" hoverable @click="router.push({ name: 'manage', query: { tab: 'draft' } })">
          <NStatistic label="配置中" :value="tasksStore.counts.draft" />
        </NCard>
      </NGi>
      <NGi span="3 m:1">
        <NCard class="smh-stat-card" hoverable @click="router.push({ name: 'manage', query: { tab: 'queue' } })">
          <NStatistic label="排队运行中" :value="tasksStore.counts.queue" />
        </NCard>
      </NGi>
      <NGi span="3 m:1">
        <NCard class="smh-stat-card" hoverable @click="router.push({ name: 'manage', query: { tab: 'completed' } })">
          <NStatistic label="已完成" :value="tasksStore.counts.completed" />
        </NCard>
      </NGi>
    </NGrid>

    <NGrid :cols="3" :x-gap="16" :y-gap="16" responsive="screen" item-responsive>
      <NGi span="3 l:1">
        <NCard size="small" title="最近配置中">
          <NEmpty
            v-if="!tasksStore.dashboard?.recent.draft.length"
            description="暂无配置中任务"
            size="small"
          />
          <NSpace v-else vertical :size="8">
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
        </NCard>
      </NGi>

      <NGi span="3 l:1">
        <NCard size="small" title="最近排队运行中">
          <NEmpty
            v-if="!tasksStore.dashboard?.recent.queue.length"
            description="当前队列空闲"
            size="small"
          />
          <NSpace v-else vertical :size="8">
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
        </NCard>
      </NGi>

      <NGi span="3 l:1">
        <NCard size="small" title="最近已完成">
          <NEmpty
            v-if="!tasksStore.dashboard?.recent.completed.length"
            description="暂无已完成任务"
            size="small"
          />
          <NSpace v-else vertical :size="8">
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
        </NCard>
      </NGi>
    </NGrid>

    <NCard title="环境与模型就绪状态">
      <template #header-extra>
        <NButton size="small" quaternary type="primary" @click="router.push({ name: 'settings' })">
          <template #icon><NIcon><SettingsOutline /></NIcon></template>
          进入设置
        </NButton>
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
  </NSpace>
</template>

<style scoped>
.smh-hero {
  background: var(--smh-hero-bg);
  border-left: 5px solid var(--smh-primary);
}

.smh-stat-card {
  border-top: 3px solid var(--smh-border);
  transition: border-color 0.15s ease;
}

.smh-stat-card:hover {
  border-top-color: var(--smh-primary);
}

.smh-hero-inner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24px;
  flex-wrap: wrap;
}

.smh-cta {
  min-width: 180px;
  height: 52px;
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
}

.smh-recent-item:hover {
  outline: 1px solid var(--smh-primary);
}

.smh-recent-name {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  font-size: 13px;
}
</style>
