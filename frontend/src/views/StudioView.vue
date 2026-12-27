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
  NTabPane,
  NTabs,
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
const selectedFile = ref<File | null>(null)
const uploading = ref(false)
const starting = ref(false)

const acceptExts = computed(() => {
  const m = settingsStore.models.find((x) => x.id === studioStore.modelId)
  return m ? m.accepted_exts.join(',') : '.wav,.mp3,.flac,.ogg,.m4a'
})

const derivedTaskName = computed(() => {
  if (studioStore.currentTask?.name) return studioStore.currentTask.name
  if (!selectedFile.value) return ''
  const raw = selectedFile.value.name
  const dot = raw.lastIndexOf('.')
  return dot > 0 ? raw.slice(0, dot) : raw
})

function selectModel(m: ModelSpec) {
  if (!m.available) {
    message.warning(m.disabled_reason || '该模型当前不可用')
    return
  }
  if (studioStore.isBusy) return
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
      activeTab.value = 'compose'
      message.success(`已创建配置任务：${studioStore.currentTask?.name}`)
    } catch (e) {
      message.error(e instanceof Error ? e.message : '创建任务失败')
    } finally {
      uploading.value = false
    }
    return
  }
  activeTab.value = 'compose'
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
  activeTab.value = 'config'
  void router.replace({ name: 'studio' })
}

watch(
  () => [route.query.task, route.query.tab],
  async ([taskId, tab]) => {
    if (typeof tab === 'string' && tab) activeTab.value = tab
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
  await Promise.all([settingsStore.loadAll(), studioStore.loadInstruments()])
  const qTask = route.query.task
  if (typeof qTask === 'string' && qTask) {
    try {
      await studioStore.loadTask(qTask)
    } catch {
      message.error('未找到指定任务')
    }
  }
})

onBeforeUnmount(() => {
  studioStore.disconnectSSE()
})
</script>

<template>
  <NCard size="small" class="smh-studio-fit">
    <template #header>
      <NSpace align="center" justify="space-between" style="width: 100%" wrap>
        <NSpace align="center" :size="10">
          <span>制作工作台</span>
          <NTag v-if="studioStore.currentTask" size="small" :bordered="false">
            {{ studioStore.currentTask.name }} · {{ studioStore.currentTask.model_id }}
          </NTag>
          <NTag v-if="studioStore.isRunning" size="small" type="info">运行中</NTag>
          <NTag v-else-if="studioStore.isQueued" size="small" type="warning">排队中</NTag>
          <NTag v-else-if="studioStore.currentTask?.status === 'completed'" size="small" type="success">
            已完成
          </NTag>
        </NSpace>
        <NSpace :size="8">
          <NButton secondary size="small" @click="handleNewTask">
            <template #icon><NIcon><AddOutline /></NIcon></template>
            新建任务
          </NButton>
          <NButton secondary size="small" @click="router.push({ name: 'dashboard' })">
            <template #icon><NIcon><HomeOutline /></NIcon></template>
            回主页
          </NButton>
        </NSpace>
      </NSpace>
    </template>

    <NTabs v-model:value="activeTab" type="line" animated class="smh-studio-tabs">
      <!-- Tab 1: 配置 -->
      <NTabPane name="config" tab="配置" class="smh-studio-pane">
        <div class="smh-config-grid">
          <div class="smh-studio-scroll">
            <div class="heti smh-prose" style="margin-bottom: 10px; font-size: 13px">
              <p style="margin: 0">
                第一步选择扒谱模型，上传音频（DuET 额外支持演奏 MIDI），并设置输出目录父路径。
              </p>
            </div>
            <NSpace vertical :size="10">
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
                      v-if="m.available"
                      :type="modelWeightsReady(m.id) ? 'success' : 'warning'"
                      size="small"
                    >
                      {{ modelWeightsReady(m.id) ? '权重就绪' : '待下载权重' }}
                    </NTag>
                    <NTag :type="m.available ? 'info' : 'error'" size="small">
                      {{ m.available ? (m.category === 'band' ? '乐队多乐器' : '钢琴谱') : '已锁定' }}
                    </NTag>
                  </NSpace>
                </template>
                <div class="heti smh-prose" style="font-size: 12px">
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
                <NSpace v-else-if="!modelWeightsReady(m.id)" justify="end" style="margin-top: 6px" @click.stop>
                  <NButton size="small" quaternary type="primary" @click="goToGate('settings_weights')">
                    前往设置下载模型
                  </NButton>
                </NSpace>
              </NCard>
            </NSpace>
          </div>

          <div class="smh-studio-scroll">
            <NSpace vertical :size="14">
              <NUpload
                :max="1"
                :accept="acceptExts"
                :default-upload="false"
                @change="handleFileChange"
              >
                <NUploadDragger>
                  <div style="padding: 20px 0">
                    <NIcon size="36" style="color: var(--smh-primary)">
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
          </div>
        </div>

        <div class="smh-studio-footer">
          <NButton quaternary @click="router.push({ name: 'dashboard' })">回主页</NButton>
          <NButton type="primary" size="large" :loading="uploading" @click="handleCreateDraftAndNext">
            下一步：编写模型参数
          </NButton>
        </div>
      </NTabPane>

      <!-- Tab 2: 编写 -->
      <NTabPane name="compose" tab="编写" class="smh-studio-pane">
        <div class="smh-studio-scroll">
          <NSpace vertical :size="14">
            <NAlert v-if="!studioStore.currentTask" type="info" :bordered="false">
              尚未创建任务，请先在「配置」页上传音频并点击下一步。
            </NAlert>

            <NCard size="small" :title="`模型详细配置：${studioStore.modelId}`">
              <MuScriptorForm
                v-if="studioStore.modelId === 'muscriptor'"
                :config="studioStore.modelConfig"
                :cuda-available="settingsStore.cudaAvailable"
                :instrument-groups="studioStore.instrumentGroups"
                :disabled="studioStore.isBusy"
                @update:config="(v) => (studioStore.modelConfig = v)"
              />
              <DuETForm
                v-else-if="studioStore.modelId === 'duet'"
                :config="studioStore.modelConfig"
                :cuda-available="settingsStore.cudaAvailable"
                :disabled="studioStore.isBusy"
                @update:config="(v) => (studioStore.modelConfig = v)"
              />
              <TranskunForm
                v-else-if="studioStore.modelId === 'transkun'"
                :config="studioStore.modelConfig"
                :cuda-available="settingsStore.cudaAvailable"
                :disabled="studioStore.isBusy"
                @update:config="(v) => (studioStore.modelConfig = v)"
              />
              <ByteDanceForm
                v-else-if="studioStore.modelId === 'bytedance'"
                :config="studioStore.modelConfig"
                :cuda-available="settingsStore.cudaAvailable"
                :disabled="studioStore.isBusy"
                @update:config="(v) => (studioStore.modelConfig = v)"
              />
              <AriaForm
                v-else-if="studioStore.modelId === 'aria_amt'"
                :config="studioStore.modelConfig"
                :cuda-available="settingsStore.cudaAvailable"
                :disabled="studioStore.isBusy"
                @update:config="(v) => (studioStore.modelConfig = v)"
              />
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

            <!-- MuScriptor 专属实时音符块轨 -->
            <LiveNoteTrack
              v-if="studioStore.modelId === 'muscriptor'"
              :notes="studioStore.liveNotes"
              :beat-grid="studioStore.beatGrid"
            />
          </NSpace>
        </div>

        <div class="smh-studio-footer">
          <NButton quaternary @click="router.push({ name: 'dashboard' })">回主页</NButton>
          <NSpace :size="10">
            <NButton
              v-if="studioStore.currentTask?.status === 'completed'"
              type="success"
              secondary
              @click="activeTab = 'preview'"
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
      </NTabPane>

      <!-- Tab 3: 预览 -->
      <NTabPane name="preview" tab="预览" class="smh-studio-pane">
        <NAlert v-if="!studioStore.currentTask" type="info" :bordered="false" style="flex: 0 0 auto">
          尚未选择任务，请从主页/管理页打开已完成任务，或在「配置」「编写」中运行任务。
        </NAlert>
        <ArtifactPreviewPanel
          v-else
          :task-id="studioStore.currentTask.id"
          :task-name="studioStore.currentTask.name"
        />
        <div class="smh-studio-footer">
          <NButton quaternary @click="router.push({ name: 'dashboard' })">回主页</NButton>
        </div>
      </NTabPane>
    </NTabs>
  </NCard>
</template>

<style scoped>
.smh-studio-fit {
  height: 100%;
  display: flex;
  flex-direction: column;
  min-height: 0;
}

.smh-studio-fit :deep(.n-card__content) {
  flex: 1 1 0;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.smh-studio-tabs {
  flex: 1 1 0;
  min-height: 0;
  display: flex;
  flex-direction: column;
}

.smh-studio-tabs :deep(.n-tabs-nav) {
  flex: 0 0 auto;
}

.smh-studio-tabs :deep(.n-tabs-pane-wrapper) {
  flex: 1 1 0;
  min-height: 0;
  display: flex;
  flex-direction: column;
}

.smh-studio-tabs :deep(.n-tab-pane) {
  flex: 1 1 0;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  padding-top: 10px;
}

.smh-config-grid {
  flex: 1 1 0;
  min-height: 0;
  display: grid;
  grid-template-columns: 1.25fr 1fr;
  gap: 14px;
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
  padding-top: 10px;
  margin-top: 8px;
  border-top: 1px solid var(--smh-border);
}

.smh-model-card {
  cursor: pointer;
  transition: border-color 0.15s, box-shadow 0.15s;
}

.smh-model-card.is-selected {
  border-color: var(--smh-primary);
  box-shadow: 0 0 0 1px var(--smh-primary), 0 0 10px var(--smh-led-glow);
}

.smh-model-card.is-disabled {
  opacity: 0.76;
  cursor: not-allowed;
}

@media (max-width: 900px) {
  .smh-config-grid {
    grid-template-columns: 1fr;
    overflow-y: auto;
  }
}
</style>
