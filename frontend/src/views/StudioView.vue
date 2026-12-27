<script setup lang="ts">
import {
  AddOutline,
  CloudUploadOutline,
  HomeOutline,
  PlayOutline,
  SettingsOutline,
  StopOutline,
} from '@vicons/ionicons5'
import {
  NAlert,
  NButton,
  NCard,
  NIcon,
  NInput,
  NProgress,
  NSpace,
  NTag,
  NUpload,
  NUploadDragger,
  useMessage,
  type UploadFileInfo,
} from 'naive-ui'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import type { ModelSpec } from '../api/client'
import DirectoryPickerInput from '../components/common/DirectoryPickerInput.vue'
import WorkspaceLoadingOverlay from '../components/common/WorkspaceLoadingOverlay.vue'
import AppPageHeader, { type HeaderTabItem } from '../components/layout/AppPageHeader.vue'
import LiveNoteTrack from '../components/live/LiveNoteTrack.vue'
import AriaForm from '../components/model-forms/AriaForm.vue'
import ByteDanceForm from '../components/model-forms/ByteDanceForm.vue'
import DuETForm from '../components/model-forms/DuETForm.vue'
import MuScriptorForm from '../components/model-forms/MuScriptorForm.vue'
import TranskunForm from '../components/model-forms/TranskunForm.vue'
import ArtifactPreviewPanel from '../components/preview/ArtifactPreviewPanel.vue'
import { useSettingsStore } from '../stores/settings'
import { useStudioStore } from '../stores/studio'

const route = useRoute()
const router = useRouter()
const message = useMessage()
const settingsStore = useSettingsStore()
const studioStore = useStudioStore()

const activeTab = ref(String(route.query.tab || 'config'))
const tabTransitionName = ref('smh-slide-left')
const selectedFile = ref<File | null>(null)
const uploading = ref(false)
const starting = ref(false)

const TAB_ORDER: Record<string, number> = { config: 0, compose: 1, preview: 2 }

function setActiveTab(next: string) {
  const prevIdx = TAB_ORDER[activeTab.value] ?? 0
  const nextIdx = TAB_ORDER[next] ?? 0
  if (next !== activeTab.value) {
    tabTransitionName.value = nextIdx >= prevIdx ? 'smh-slide-left' : 'smh-slide-right'
    activeTab.value = next
  }
}

const studioOverlayVisible = computed(() => studioStore.taskLoading || uploading.value)
const studioOverlayText = computed(() =>
  uploading.value ? '正在创建任务并进入编写...' : '正在加载工作区...',
)

const studioTabs: HeaderTabItem[] = [
  { key: 'config', label: '配置' },
  { key: 'compose', label: '编写' },
  { key: 'preview', label: '预览' },
]

const acceptExts = computed(() => {
  const m = settingsStore.models.find((x) => x.id === studioStore.modelId)
  return m ? m.accepted_exts.join(',') : '.wav,.mp3,.flac,.ogg,.m4a'
})

const derivedTaskName = computed(() => {
  if (selectedFile.value) {
    const raw = selectedFile.value.name
    const dot = raw.lastIndexOf('.')
    return dot > 0 ? raw.slice(0, dot) : raw
  }
  return studioStore.currentTask?.name || ''
})

function selectModel(m: ModelSpec) {
  if (!m.available) {
    message.warning(m.disabled_reason || '该模型当前不可用')
    return
  }
  if (studioStore.isBusy || studioStore.currentTask?.status === 'completed') {
    const wasBusy = studioStore.isBusy
    studioStore.resetDraft(m.id)
    void router.replace({ name: 'studio', query: { tab: 'config' } })
    if (wasBusy) {
      message.info('原任务仍在后台运行，已切换为新建下一条任务配置（启动后自动串行排队）')
    }
    return
  }
  studioStore.modelId = m.id
  studioStore.modelConfig = {}
}

function goToGate(action?: string) {
  if (action === 'settings_hf') void router.push({ name: 'settings', hash: '#hf-token' })
  else if (action === 'settings_cuda') void router.push({ name: 'settings', hash: '#cuda' })
  else void router.push({ name: 'settings', hash: '#weights' })
}

function modelWeightsReady(modelId: string): boolean {
  const list = settingsStore.weights.filter((w) => w.model_id === modelId)
  return list.some((w) => w.status === 'ready' || w.status === 'builtin')
}

function handleFileChange(data: { file: UploadFileInfo }) {
  if (data.file.file) {
    selectedFile.value = data.file.file
  }
}

async function handleCreateDraftAndNext() {
  if (!selectedFile.value && !studioStore.currentTask) {
    message.warning('请先上传音频文件（DuET 亦支持 .mid/.midi）')
    return
  }
  if (selectedFile.value) {
    uploading.value = true
    try {
      await studioStore.uploadAndCreateDraft(
        selectedFile.value,
        studioStore.modelId,
        studioStore.outputParentDir,
      )
      selectedFile.value = null
      setActiveTab('compose')
      message.success(`已创建配置任务：${studioStore.currentTask?.name}`)
    } catch (e) {
      message.error(e instanceof Error ? e.message : '创建任务失败')
    } finally {
      uploading.value = false
    }
    return
  }
  setActiveTab('compose')
}

async function handleStartRun() {
  starting.value = true
  try {
    await studioStore.startRun()
    message.success('任务已加入全局串行队列，离开本页仍会在后台运行')
  } catch (e) {
    message.error(e instanceof Error ? e.message : '启动运行失败')
  } finally {
    starting.value = false
  }
}

async function handleStopRun() {
  try {
    await studioStore.stopRun()
    message.info('任务已停止并退回配置中')
  } catch (e) {
    message.error(e instanceof Error ? e.message : '停止失败')
  }
}

function handleNewTask() {
  selectedFile.value = null
  studioStore.resetDraft('duet')
  setActiveTab('config')
  void router.replace({ name: 'studio' })
}

watch(
  () => [route.query.task, route.query.tab, route.query.new],
  async ([taskId, tab, isNew]) => {
    if (isNew === '1') {
      handleNewTask()
      return
    }
    if (typeof tab === 'string' && tab) setActiveTab(tab)
    if (typeof taskId === 'string' && taskId && taskId !== studioStore.currentTask?.id) {
      try {
        await studioStore.loadTask(taskId)
      } catch {
        message.error('加载任务失败')
      }
    }
  },
)

onMounted(async () => {
  if (route.query.new === '1') {
    handleNewTask()
    await Promise.all([settingsStore.loadAll(), studioStore.loadInstruments()])
    return
  }
  const qTask = route.query.task
  const jobs: Promise<unknown>[] = [settingsStore.loadAll(), studioStore.loadInstruments()]
  if (typeof qTask === 'string' && qTask) {
    jobs.push(
      studioStore.loadTask(qTask).catch(() => {
        message.error('未找到指定任务')
      }),
    )
  }
  await Promise.all(jobs)
})

onBeforeUnmount(() => {
  studioStore.disconnectSSE()
})
</script>

<template>
  <div class="smh-page-shell">
    <AppPageHeader
      title="制作工作台"
      :tabs="studioTabs"
      :active-tab="activeTab"
      @update:active-tab="setActiveTab"
    >
      <template #right>
        <span v-if="studioStore.currentTask" class="smh-hdr-pill">
          {{ studioStore.currentTask.name }}
        </span>
        <NButton size="small" class="smh-hdr-btn" @click="handleNewTask">
          <template #icon><NIcon><AddOutline /></NIcon></template>
          新建
        </NButton>
        <NButton size="small" class="smh-hdr-btn" @click="router.push({ name: 'dashboard' })">
          <template #icon><NIcon><HomeOutline /></NIcon></template>
          回主页
        </NButton>
      </template>
    </AppPageHeader>

    <div class="smh-studio-body">
      <WorkspaceLoadingOverlay :show="studioOverlayVisible" :text="studioOverlayText" />
      <Transition :name="tabTransitionName" mode="out-in">
      <!-- Tab 1: 配置 -->
      <div v-if="activeTab === 'config'" key="config" class="smh-studio-pane">
        <div class="smh-config-grid">
          <div class="smh-studio-scroll">
            <NAlert
              v-if="studioStore.isBusy"
              type="info"
              :bordered="false"
              style="margin-bottom: 8px"
            >
              当前任务正在后台运行；直接点击任意模型或上传新音频即可新建下一条任务并排入串行队列。
            </NAlert>
            <div class="heti smh-prose" style="margin-bottom: 8px; font-size: 12px">
              <p style="margin: 0">
                第一步选择扒谱模型，上传音频（DuET 额外支持演奏 MIDI），并设置输出目录父路径。
              </p>
            </div>
            <NSpace vertical :size="8">
              <NCard
                v-for="m in settingsStore.models"
                :key="m.id"
                size="small"
                :title="m.display_name"
                class="smh-model-card"
                :class="{
                  'is-selected': studioStore.modelId === m.id,
                  'is-disabled': !m.available,
                }"
                @click="selectModel(m)"
              >
                <template #header-extra>
                  <NSpace :size="6">
                    <NTag
                      v-if="m.musicxml_label"
                      :type="m.musicxml_mode === 'native' ? 'success' : 'warning'"
                      size="tiny"
                      :bordered="false"
                    >
                      {{ m.musicxml_label }}
                    </NTag>
                    <NTag
                      v-if="m.available"
                      :type="modelWeightsReady(m.id) ? 'success' : 'warning'"
                      size="tiny"
                    >
                      {{ modelWeightsReady(m.id) ? '权重就绪' : '待下载权重' }}
                    </NTag>
                    <NTag :type="m.available ? 'info' : 'error'" size="tiny">
                      {{ m.available ? (m.category === 'band' ? '乐队多乐器' : '钢琴谱') : '已锁定' }}
                    </NTag>
                  </NSpace>
                </template>
                <div class="heti smh-prose smh-model-desc">
                  <p style="margin: 0">{{ m.description }}</p>
                </div>
                <NSpace
                  v-if="!m.available"
                  align="center"
                  justify="space-between"
                  style="margin-top: 6px"
                  @click.stop
                >
                  <NTag type="error" size="small">{{ m.disabled_reason }}</NTag>
                  <NButton size="small" type="primary" quaternary @click="goToGate(m.disabled_action)">
                    <template #icon><NIcon><SettingsOutline /></NIcon></template>
                    前往设置配置
                  </NButton>
                </NSpace>
                <NSpace v-else-if="!modelWeightsReady(m.id)" justify="end" style="margin-top: 4px" @click.stop>
                  <NButton size="tiny" quaternary type="primary" @click="goToGate('settings_weights')">
                    前往设置下载模型
                  </NButton>
                </NSpace>
              </NCard>
            </NSpace>
          </div>

          <div class="smh-studio-scroll">
            <NCard size="small" title="音频与输出配置">
              <NSpace vertical :size="12">
                <NUpload
                  :max="1"
                  :accept="acceptExts"
                  :default-upload="false"
                  @change="handleFileChange"
                >
                  <NUploadDragger>
                    <div style="padding: 14px 0">
                      <NIcon size="32" style="color: var(--smh-primary)">
                        <CloudUploadOutline />
                      </NIcon>
                      <div style="font-weight: 600; margin-top: 6px">
                        {{ selectedFile ? `已选择：${selectedFile.name}` : '点击或拖拽上传音频文件' }}
                      </div>
                      <div class="smh-mono" style="font-size: 12px; color: var(--smh-text-muted); margin-top: 4px">
                        支持格式：{{ acceptExts }}
                      </div>
                    </div>
                  </NUploadDragger>
                </NUpload>

                <div>
                  <div style="font-size: 13px; margin-bottom: 6px; font-weight: 600">
                    本次任务名称（自动取自文件名去后缀）
                  </div>
                  <NInput :value="derivedTaskName" disabled placeholder="上传音频后自动生成" />
                </div>

                <div>
                  <div style="font-size: 13px; margin-bottom: 6px; font-weight: 600">
                    输出目录父路径（留空则使用默认路径）
                  </div>
                  <DirectoryPickerInput
                    v-model="studioStore.outputParentDir"
                    :placeholder="settingsStore.settings?.default_output_dir || '/data/outputs'"
                  />
                </div>
              </NSpace>
            </NCard>
          </div>
        </div>

        <div class="smh-studio-footer">
          <span class="smh-mono" style="font-size: 12px; color: var(--smh-text-muted)">
            当前模型：{{ studioStore.modelId }}
          </span>
          <NButton type="primary" size="large" :loading="uploading" @click="handleCreateDraftAndNext">
            下一步：编写模型参数
          </NButton>
        </div>
      </div>

      <!-- Tab 2: 编写 -->
      <div v-else-if="activeTab === 'compose'" key="compose" class="smh-studio-pane">
        <!-- MuScriptor 专属双栏自适应布局：左配置 + 右状态与实时音符块轨 -->
        <div v-if="studioStore.modelId === 'muscriptor'" class="smh-compose-split">
          <NCard size="small" title="模型详细配置：muscriptor" class="smh-pane-card">
            <NAlert
              v-if="!studioStore.taskLoading && !studioStore.currentTask"
              type="info"
              :bordered="false"
              style="margin-bottom: 10px"
            >
              尚未创建任务，请先在「配置」页上传音频并点击下一步。
            </NAlert>
            <MuScriptorForm
              :config="studioStore.modelConfig"
              :cuda-available="settingsStore.cudaAvailable"
              :instrument-groups="studioStore.instrumentGroups"
              :disabled="studioStore.isBusy"
              @update:config="(v) => (studioStore.modelConfig = v)"
            />
          </NCard>

          <div class="smh-compose-right">
            <NCard size="small" title="执行状态" class="smh-status-card">
              <NSpace vertical :size="6">
                <NSpace align="center" justify="space-between">
                  <span style="font-size: 13px">
                    {{ studioStore.liveStage || studioStore.currentTask?.stage_text || '等待运行' }}
                  </span>
                  <span class="smh-mono" style="font-size: 12px">{{ studioStore.liveProgress }}%</span>
                </NSpace>
                <NProgress
                  type="line"
                  :percentage="studioStore.liveProgress"
                  :processing="studioStore.isRunning"
                  :status="studioStore.liveError ? 'error' : studioStore.liveProgress === 100 ? 'success' : 'default'"
                />
                <NAlert v-if="studioStore.liveError" type="error" :bordered="false">
                  {{ studioStore.liveError }}
                </NAlert>
              </NSpace>
            </NCard>

            <div class="smh-live-slot">
              <LiveNoteTrack
                :notes="studioStore.liveNotes"
                :beat-grid="studioStore.beatGrid"
              />
            </div>
          </div>
        </div>

        <!-- 其他 4 个钢琴模型：紧凑单屏自适应布局 -->
        <div v-else class="smh-studio-scroll">
          <NSpace vertical :size="12">
            <NAlert v-if="!studioStore.taskLoading && !studioStore.currentTask" type="info" :bordered="false">
              尚未创建任务，请先在「配置」页上传音频并点击下一步。
            </NAlert>

            <NCard size="small" :title="`模型详细配置：${studioStore.modelId}`">
              <Transition name="smh-fade-fast" mode="out-in">
                <DuETForm
                  v-if="studioStore.modelId === 'duet'"
                  key="duet"
                  :config="studioStore.modelConfig"
                  :cuda-available="settingsStore.cudaAvailable"
                  :disabled="studioStore.isBusy"
                  @update:config="(v) => (studioStore.modelConfig = v)"
                />
                <TranskunForm
                  v-else-if="studioStore.modelId === 'transkun'"
                  key="transkun"
                  :config="studioStore.modelConfig"
                  :cuda-available="settingsStore.cudaAvailable"
                  :disabled="studioStore.isBusy"
                  @update:config="(v) => (studioStore.modelConfig = v)"
                />
                <ByteDanceForm
                  v-else-if="studioStore.modelId === 'bytedance'"
                  key="bytedance"
                  :config="studioStore.modelConfig"
                  :cuda-available="settingsStore.cudaAvailable"
                  :disabled="studioStore.isBusy"
                  @update:config="(v) => (studioStore.modelConfig = v)"
                />
                <AriaForm
                  v-else-if="studioStore.modelId === 'aria_amt'"
                  key="aria_amt"
                  :config="studioStore.modelConfig"
                  :cuda-available="settingsStore.cudaAvailable"
                  :disabled="studioStore.isBusy"
                  @update:config="(v) => (studioStore.modelConfig = v)"
                />
              </Transition>
            </NCard>

            <NCard v-if="studioStore.isBusy || studioStore.liveProgress > 0 || studioStore.liveError" size="small" title="执行状态">
              <NSpace vertical :size="8">
                <NSpace align="center" justify="space-between">
                  <span>{{ studioStore.liveStage || studioStore.currentTask?.stage_text || '等待运行' }}</span>
                  <span class="smh-mono">{{ studioStore.liveProgress }}%</span>
                </NSpace>
                <NProgress
                  type="line"
                  :percentage="studioStore.liveProgress"
                  :processing="studioStore.isRunning"
                  :status="studioStore.liveError ? 'error' : studioStore.liveProgress === 100 ? 'success' : 'default'"
                />
                <NAlert v-if="studioStore.liveError" type="error" :bordered="false">
                  {{ studioStore.liveError }}
                </NAlert>
              </NSpace>
            </NCard>
          </NSpace>
        </div>

        <div class="smh-studio-footer">
          <span class="smh-mono" style="font-size: 12px; color: var(--smh-text-muted)">
            {{ studioStore.currentTask ? `任务：${studioStore.currentTask.name}` : '未创建任务' }}
          </span>
          <NSpace :size="10">
            <NButton
              v-if="studioStore.currentTask?.status === 'completed'"
              type="success"
              secondary
              @click="setActiveTab('preview')"
            >
              前往预览成果
            </NButton>
            <NButton
              v-if="studioStore.isBusy"
              type="warning"
              size="large"
              @click="handleStopRun"
            >
              <template #icon><NIcon><StopOutline /></NIcon></template>
              停止任务
            </NButton>
            <NButton
              v-else
              type="primary"
              size="large"
              :disabled="!studioStore.currentTask"
              :loading="starting"
              @click="handleStartRun"
            >
              <template #icon><NIcon><PlayOutline /></NIcon></template>
              开始运行
            </NButton>
          </NSpace>
        </div>
      </div>

      <!-- Tab 3: 预览 -->
      <div v-else key="preview" class="smh-studio-pane">
        <NAlert v-if="!studioStore.taskLoading && !studioStore.currentTask" type="info" :bordered="false" style="flex: 0 0 auto">
          尚未选择任务，请从主页/管理页打开已完成任务，或在「配置」「编写」中运行任务。
        </NAlert>
        <ArtifactPreviewPanel
          v-else-if="!studioStore.taskLoading && studioStore.currentTask"
          :key="studioStore.currentTask.id"
          :task-id="studioStore.currentTask.id"
          :task-name="studioStore.currentTask.name"
        />
      </div>
      </Transition>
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

.smh-studio-body {
  position: relative;
  flex: 1 1 0;
  min-height: 0;
  padding: 12px 16px;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.smh-studio-pane {
  flex: 1 1 0;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.smh-config-grid {
  flex: 1 1 0;
  min-height: 0;
  display: grid;
  grid-template-columns: 1.25fr 1fr;
  grid-template-rows: minmax(0, 1fr);
  gap: 12px;
  overflow: hidden;
}

.smh-compose-split {
  flex: 1 1 0;
  min-height: 0;
  display: grid;
  grid-template-columns: minmax(340px, 1.05fr) minmax(360px, 1.15fr);
  grid-template-rows: minmax(0, 1fr);
  gap: 12px;
  overflow: hidden;
}

.smh-pane-card {
  height: 100%;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.smh-pane-card :deep(.n-card__content) {
  flex: 1 1 0;
  min-height: 0;
  overflow-y: auto;
}

.smh-compose-right {
  height: 100%;
  min-height: 0;
  display: flex;
  flex-direction: column;
  gap: 10px;
  overflow: hidden;
}

.smh-status-card {
  flex: 0 0 auto;
}

.smh-live-slot {
  flex: 1 1 0;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.smh-studio-scroll {
  flex: 1 1 0;
  min-height: 0;
  overflow-y: auto;
  padding-right: 4px;
}

.smh-studio-footer {
  flex: 0 0 auto;
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding-top: 8px;
  margin-top: 8px;
  border-top: 1px solid var(--smh-border);
}

.smh-model-card {
  cursor: pointer;
  transition: border-color 0.15s, box-shadow 0.15s;
}

.smh-model-card :deep(.n-card-header) {
  padding: 8px 12px;
}

.smh-model-card :deep(.n-card__content) {
  padding: 0 12px 8px;
}

.smh-model-desc {
  font-size: 12px;
  line-height: 1.45;
  display: -webkit-box;
  -webkit-line-clamp: 2;
  -webkit-box-orient: vertical;
  overflow: hidden;
}

.smh-model-card.is-selected {
  border-color: var(--smh-primary);
  box-shadow: 0 0 0 1px var(--smh-primary), 0 0 10px var(--smh-led-glow);
}

.smh-model-card.is-disabled {
  opacity: 0.76;
  cursor: not-allowed;
}

@media (max-width: 960px) {
  .smh-config-grid,
  .smh-compose-split {
    grid-template-columns: 1fr;
    grid-template-rows: auto;
    overflow-y: auto;
  }
}
</style>
