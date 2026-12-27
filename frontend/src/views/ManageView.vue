<script setup lang="ts">
import {
  ArchiveOutline,
  ArrowDownOutline,
  ArrowUpOutline,
  LockClosedOutline,
  PlayOutline,
  RefreshOutline,
  ReorderThreeOutline,
  StopOutline,
  TrashOutline,
} from '@vicons/ionicons5'
import {
  NAlert,
  NButton,
  NEmpty,
  NIcon,
  NModal,
  NProgress,
  NRadio,
  NRadioGroup,
  NSpace,
  NSpin,
  NTag,
  useMessage,
} from 'naive-ui'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { artifactZipUrl, type Task, type TaskTab } from '../api/client'
import AppPageHeader, { type HeaderTabItem } from '../components/layout/AppPageHeader.vue'
import { useTasksStore } from '../stores/tasks'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const tasksStore = useTasksStore()

const activeTab = ref<TaskTab>(normalizeTab(route.query.tab))
const dragId = ref<string | null>(null)
const dragOverId = ref<string | null>(null)

// 双次删除弹窗状态
const deleteTarget = ref<Task | null>(null)
const deleteStep1Open = ref(false)
const deleteStep2Open = ref(false)
const deleteFiles = ref(false)
const deleting = ref(false)

function normalizeTab(raw: unknown): TaskTab {
  const s = String(raw || 'all')
  if (s === 'draft' || s === 'queue' || s === 'completed') return s
  return 'all'
}

const statusMeta = (status: Task['status']) => {
  switch (status) {
    case 'running':
      return { label: '运行中', type: 'info' as const }
    case 'queued':
      return { label: '排队中', type: 'warning' as const }
    case 'completed':
      return { label: '已完成', type: 'success' as const }
    case 'failed':
      return { label: '失败', type: 'error' as const }
    default:
      return { label: '配置中', type: 'default' as const }
  }
}

const queuedTasks = computed(() => tasksStore.tasks.filter((t) => t.status === 'queued'))

const manageTabs = computed<HeaderTabItem[]>(() => [
  { key: 'all', label: '全部', badge: tasksStore.counts.all },
  { key: 'draft', label: '配置中', badge: tasksStore.counts.draft },
  { key: 'queue', label: '排队运行中', badge: tasksStore.counts.queue },
  { key: 'completed', label: '已完成', badge: tasksStore.counts.completed },
])

function handleTabChange(val: string) {
  const tab = normalizeTab(val)
  activeTab.value = tab
  void router.replace({ query: { ...route.query, tab } })
  void tasksStore.loadTasks(tab)
}

async function handleStart(task: Task) {
  try {
    await tasksStore.startTask(task.id)
    message.success(`已加入串行队列：${task.name}`)
  } catch (e) {
    message.error(e instanceof Error ? e.message : '启动失败')
  }
}

async function handleStop(task: Task) {
  try {
    await tasksStore.stopTask(task.id)
    message.info(
      task.status === 'running'
        ? `已停止「${task.name}」并退回配置中，队列下一条将自动运行`
        : `已将「${task.name}」移出队列并退回配置中`,
    )
  } catch (e) {
    message.error(e instanceof Error ? e.message : '停止失败')
  }
}

function openDeleteStep1(task: Task) {
  deleteTarget.value = task
  deleteFiles.value = false
  deleteStep1Open.value = true
  deleteStep2Open.value = false
}

function proceedDeleteStep2() {
  deleteStep1Open.value = false
  deleteStep2Open.value = true
}

function backToDeleteStep1() {
  deleteStep2Open.value = false
  deleteStep1Open.value = true
}

async function confirmFinalDelete() {
  if (!deleteTarget.value) return
  deleting.value = true
  try {
    const name = deleteTarget.value.name
    await tasksStore.deleteTask(deleteTarget.value.id, deleteFiles.value)
    deleteStep2Open.value = false
    deleteTarget.value = null
    message.success(deleteFiles.value ? `已删除记录与输出目录：${name}` : `已仅删除任务记录：${name}`)
  } catch (e) {
    message.error(e instanceof Error ? e.message : '删除失败')
  } finally {
    deleting.value = false
  }
}

function onDragStart(task: Task) {
  if (task.status !== 'queued') return
  dragId.value = task.id
}

function onDragOver(task: Task, ev: DragEvent) {
  if (!dragId.value || task.status !== 'queued' || dragId.value === task.id) return
  ev.preventDefault()
  dragOverId.value = task.id
}

function onDragLeave() {
  dragOverId.value = null
}

async function onDrop(target: Task) {
  const fromId = dragId.value
  dragId.value = null
  dragOverId.value = null
  if (!fromId || target.status !== 'queued' || fromId === target.id) return

  const ids = queuedTasks.value.map((t) => t.id)
  const fromIdx = ids.indexOf(fromId)
  const toIdx = ids.indexOf(target.id)
  if (fromIdx < 0 || toIdx < 0) return

  ids.splice(fromIdx, 1)
  ids.splice(toIdx, 0, fromId)
  try {
    await tasksStore.reorderQueue(ids)
    message.success('排队顺序已更新')
  } catch (e) {
    message.error(e instanceof Error ? e.message : '排序失败')
  }
}

async function moveQueued(task: Task, delta: number) {
  const ids = queuedTasks.value.map((t) => t.id)
  const idx = ids.indexOf(task.id)
  const nextIdx = idx + delta
  if (idx < 0 || nextIdx < 0 || nextIdx >= ids.length) return
  const [moved] = ids.splice(idx, 1)
  ids.splice(nextIdx, 0, moved)
  try {
    await tasksStore.reorderQueue(ids)
  } catch (e) {
    message.error(e instanceof Error ? e.message : '排序失败')
  }
}

watch(
  () => route.query.tab,
  (val) => {
    const next = normalizeTab(val)
    if (next !== activeTab.value) {
      activeTab.value = next
      void tasksStore.loadTasks(next)
    }
  },
)

onMounted(() => {
  void tasksStore.loadTasks(activeTab.value)
})

onBeforeUnmount(() => {
  tasksStore.stopPolling()
})
</script>

<template>
  <div class="smh-page-shell">
    <AppPageHeader
      title="任务管理"
      :tabs="manageTabs"
      :active-tab="activeTab"
      @update:active-tab="handleTabChange"
    >
      <template #right>
        <NButton size="small" class="smh-hdr-btn" @click="tasksStore.loadTasks(activeTab)">
          <template #icon><NIcon><RefreshOutline /></NIcon></template>
          刷新
        </NButton>
      </template>
    </AppPageHeader>

    <div class="smh-manage-body">
      <div
        v-if="activeTab === 'queue' && tasksStore.tasks.length > 0"
        class="heti smh-prose"
        style="flex: 0 0 auto; margin-bottom: 10px; font-size: 13px"
      >
        <p style="margin: 0">
          全局严格串行执行。运行中条目锁定置顶不可拖动；其余排队条目可拖动左侧把手调整顺序，点击「停止」将自动退回配置中（若停止正在运行的任务，下一条会自动启动）。
        </p>
      </div>

      <div class="smh-task-scroll">
        <NSpin :show="tasksStore.loading && tasksStore.tasks.length === 0" class="smh-manage-spin">
        <NEmpty v-if="!tasksStore.loading && tasksStore.tasks.length === 0" description="当前分组暂无任务" style="padding: 36px 0" />

        <TransitionGroup v-else name="smh-list" tag="div" class="smh-task-list">
      <div
        v-for="(task, idx) in tasksStore.tasks"
        :key="task.id"
        class="smh-task-row"
        :class="{
          'is-running': task.status === 'running',
          'is-drag-over': dragOverId === task.id,
        }"
        :draggable="activeTab === 'queue' && task.status === 'queued'"
        @dragstart="onDragStart(task)"
        @dragover="onDragOver(task, $event)"
        @dragleave="onDragLeave"
        @drop="onDrop(task)"
        @dragend="
          () => {
            dragId = null
            dragOverId = null
          }
        "
      >
        <div class="smh-task-handle">
          <NIcon v-if="task.status === 'running'" size="18" title="运行中已锁定置顶">
            <LockClosedOutline />
          </NIcon>
          <NIcon
            v-else-if="activeTab === 'queue' && task.status === 'queued'"
            size="20"
            class="smh-drag-icon"
            title="拖动调整排队顺序"
          >
            <ReorderThreeOutline />
          </NIcon>
          <span v-else class="smh-mono" style="font-size: 12px; color: var(--smh-text-muted)">
            {{ idx + 1 }}
          </span>
        </div>

        <div class="smh-task-main">
          <NSpace align="center" :size="8" wrap>
            <span style="font-weight: 700; font-size: 15px">{{ task.name }}</span>
            <NTag size="small" :bordered="false">{{ task.model_id }}</NTag>
            <NTag size="small" :type="statusMeta(task.status).type">
              {{ statusMeta(task.status).label }}
            </NTag>
            <span v-if="task.stage_text" style="font-size: 12px; color: var(--smh-text-muted)">
              {{ task.stage_text }}
            </span>
          </NSpace>
          <div class="smh-mono" style="font-size: 11px; color: var(--smh-text-muted); margin-top: 4px">
            输出目录：{{ task.output_dir || '（未生成）' }}
          </div>
          <NProgress
            v-if="task.status === 'running'"
            type="line"
            :percentage="task.progress"
            processing
            :height="8"
            style="margin-top: 8px; max-width: 420px"
          />
        </div>

        <NSpace :size="6" align="center" wrap>
          <template v-if="activeTab === 'queue' && task.status === 'queued'">
            <NButton
              size="tiny"
              quaternary
              :disabled="queuedTasks[0]?.id === task.id"
              @click="moveQueued(task, -1)"
              title="上移"
            >
              <template #icon><NIcon><ArrowUpOutline /></NIcon></template>
            </NButton>
            <NButton
              size="tiny"
              quaternary
              :disabled="queuedTasks[queuedTasks.length - 1]?.id === task.id"
              @click="moveQueued(task, 1)"
              title="下移"
            >
              <template #icon><NIcon><ArrowDownOutline /></NIcon></template>
            </NButton>
          </template>

          <NButton
            v-if="task.status === 'draft' || task.status === 'failed'"
            size="small"
            type="primary"
            secondary
            @click="handleStart(task)"
          >
            <template #icon><NIcon><PlayOutline /></NIcon></template>
            开始运行
          </NButton>

          <NButton
            v-if="task.status === 'running' || task.status === 'queued'"
            size="small"
            type="warning"
            secondary
            @click="handleStop(task)"
          >
            <template #icon><NIcon><StopOutline /></NIcon></template>
            停止
          </NButton>

          <NButton
            v-if="task.status === 'completed'"
            size="small"
            quaternary
            type="primary"
            @click="router.push({ name: 'studio', query: { task: task.id, tab: 'preview' } })"
          >
            去预览
          </NButton>

          <NButton
            v-if="task.status === 'completed'"
            tag="a"
            :href="artifactZipUrl(task.id)"
            size="small"
            type="primary"
            secondary
          >
            <template #icon><NIcon><ArchiveOutline /></NIcon></template>
            导出 ZIP
          </NButton>

          <NButton
            v-if="task.status !== 'running'"
            size="small"
            type="error"
            quaternary
            @click="openDeleteStep1(task)"
          >
            <template #icon><NIcon><TrashOutline /></NIcon></template>
            删除
          </NButton>
        </NSpace>
      </div>
      </TransitionGroup>
      </NSpin>
    </div>

    <!-- 第一次删除弹窗：选择删除范围 -->
    <NModal
      v-model:show="deleteStep1Open"
      preset="card"
      title="删除任务（第 1 步 / 共 2 步）"
      style="max-width: 480px"
    >
      <NSpace vertical :size="14">
        <div class="heti smh-prose">
          <p>请选择对任务「<strong>{{ deleteTarget?.name }}</strong>」的删除方式：</p>
        </div>
        <NRadioGroup v-model:value="deleteFiles">
          <NSpace vertical :size="8">
            <NRadio :value="false">仅删除任务记录（保留输出目录与产物文件）</NRadio>
            <NRadio :value="true">同时删除任务记录与输出目录（物理删除磁盘产物）</NRadio>
          </NSpace>
        </NRadioGroup>
        <NSpace justify="end" :size="8">
          <NButton @click="deleteStep1Open = false">取消</NButton>
          <NButton type="warning" @click="proceedDeleteStep2">下一步</NButton>
        </NSpace>
      </NSpace>
    </NModal>

    <!-- 第二次删除弹窗：最终确认 -->
    <NModal
      v-model:show="deleteStep2Open"
      preset="card"
      title="确认删除（第 2 步 / 共 2 步）"
      style="max-width: 500px"
    >
      <NSpace vertical :size="14">
        <NAlert :type="deleteFiles ? 'error' : 'warning'" :bordered="false">
          <template v-if="deleteFiles">
            此操作将<strong>永久删除</strong>任务记录及对应磁盘输出目录，删除后无法恢复！
          </template>
          <template v-else>
            此操作将删除任务记录，但保留磁盘中的输出目录与产物文件。
          </template>
        </NAlert>
        <div class="smh-mono" style="font-size: 12px; color: var(--smh-text-muted); word-break: break-all">
          任务名称：{{ deleteTarget?.name }}<br />
          输出目录：{{ deleteTarget?.output_dir || '（无）' }}<br />
          删除策略：{{ deleteFiles ? '记录 + 输出目录' : '仅记录' }}
        </div>
        <NSpace justify="end" :size="8">
          <NButton @click="backToDeleteStep1">返回上一步</NButton>
          <NButton type="error" :loading="deleting" @click="confirmFinalDelete">确认删除</NButton>
        </NSpace>
      </NSpace>
    </NModal>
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

.smh-manage-body {
  flex: 1 1 0;
  min-height: 0;
  padding: 14px 18px;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.smh-task-scroll {
  flex: 1 1 0;
  min-height: 0;
  overflow-y: auto;
  padding-right: 4px;
}

.smh-manage-spin {
  min-height: 180px;
}

.smh-task-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.smh-task-row {
  display: flex;
  align-items: center;
  gap: 14px;
  padding: 12px 16px;
  border-radius: 10px;
  border: 1px solid var(--smh-border);
  background: var(--smh-surface);
  transition: border-color 0.15s, box-shadow 0.15s;
}

.smh-task-row.is-running {
  border-color: var(--smh-primary);
  box-shadow: 0 0 0 1px var(--smh-led-glow);
}

.smh-task-row.is-drag-over {
  border-top: 3px solid var(--smh-primary);
}

.smh-task-handle {
  width: 24px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: var(--smh-text-muted);
}

.smh-drag-icon {
  cursor: grab;
}

.smh-task-main {
  flex: 1;
  min-width: 0;
}
</style>
