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
import { useI18n } from 'vue-i18n'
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

const { t, locale, te } = useI18n()
const isZh = computed(() => locale.value === 'zh-CN')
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
  uploading.value ? t('studio.overlayCreating') : t('studio.overlayLoading'),
)

const studioTabs = computed<HeaderTabItem[]>(() => [
  { key: 'config', label: t('studio.tabConfig') },
  { key: 'compose', label: t('studio.tabCompose') },
  { key: 'preview', label: t('studio.tabPreview') },
])

function modelXmlBadge(m: ModelSpec): string {
  if (m.musicxml_label_key && te(m.musicxml_label_key)) return t(m.musicxml_label_key)
  return m.musicxml_label || ''
}

function modelDescription(m: ModelSpec): string {
  if (m.description_key && te(m.description_key)) return t(m.description_key)
  return m.description
}

function modelDisabledReason(m: ModelSpec): string {
  if (m.disabled_reason_key && te(m.disabled_reason_key)) return t(m.disabled_reason_key)
  return m.disabled_reason || t('models.disabled.unavailable')
}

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
    message.warning(modelDisabledReason(m))
    return
  }
  if (studioStore.isBusy || studioStore.currentTask?.status === 'completed') {
    const wasBusy = studioStore.isBusy
    studioStore.resetDraft(m.id)
    void router.replace({ name: 'studio', query: { tab: 'config' } })
    if (wasBusy) {
      message.info(t('studio.toastBusySwitched'))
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
    message.warning(t('studio.toastNeedAudio'))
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
      message.success(t('studio.toastCreated', { name: studioStore.currentTask?.name || '' }))
    } catch (e) {
      message.error(e instanceof Error ? e.message : t('studio.toastCreateFailed'))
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
    message.success(t('studio.toastQueued'))
  } catch (e) {
    message.error(e instanceof Error ? e.message : t('studio.toastStartFailed'))
  } finally {
    starting.value = false
  }
}

async function handleStopRun() {
  try {
    await studioStore.stopRun()
    message.info(t('studio.toastStopped'))
  } catch (e) {
    message.error(e instanceof Error ? e.message : t('studio.toastStopFailed'))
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
        message.error(t('studio.toastLoadFailed'))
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
        message.error(t('studio.toastTaskNotFound'))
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
      :title="t('studio.headerTitle')"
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
          {{ t('studio.newTask') }}
        </NButton>
        <NButton size="small" class="smh-hdr-btn" @click="router.push({ name: 'dashboard' })">
          <template #icon><NIcon><HomeOutline /></NIcon></template>
          {{ t('studio.goHome') }}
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
              {{ t('studio.busyAlert') }}
            </NAlert>
            <div :class="isZh ? 'heti smh-prose' : 'smh-prose'" style="margin-bottom: 8px; font-size: 12px">
              <p style="margin: 0">{{ t('studio.configIntro') }}</p>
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
                      v-if="modelXmlBadge(m)"
                      :type="m.musicxml_mode === 'native' ? 'success' : 'warning'"
                      size="tiny"
                      :bordered="false"
                    >
                      {{ modelXmlBadge(m) }}
                    </NTag>
                    <NTag
                      v-if="m.available"
                      :type="modelWeightsReady(m.id) ? 'success' : 'warning'"
                      size="tiny"
                    >
                      {{ modelWeightsReady(m.id) ? t('models.weights.ready') : t('models.weights.missing') }}
                    </NTag>
                    <NTag :type="m.available ? 'info' : 'error'" size="tiny">
                      {{ m.available ? (m.category === 'band' ? t('models.category.band') : t('models.category.piano')) : t('models.category.locked') }}
                    </NTag>
                  </NSpace>
                </template>
                <div :class="isZh ? 'heti smh-prose smh-model-desc' : 'smh-prose smh-model-desc'">
                  <p style="margin: 0">{{ modelDescription(m) }}</p>
                </div>
                <NSpace
                  v-if="!m.available"
                  align="center"
                  justify="space-between"
                  style="margin-top: 6px"
                  @click.stop
                >
                  <NTag type="error" size="small">{{ modelDisabledReason(m) }}</NTag>
                  <NButton size="small" type="primary" quaternary @click="goToGate(m.disabled_action)">
                    <template #icon><NIcon><SettingsOutline /></NIcon></template>
                    {{ t('studio.goSettingsConfig') }}
                  </NButton>
                </NSpace>
                <NSpace v-else-if="!modelWeightsReady(m.id)" justify="end" style="margin-top: 4px" @click.stop>
                  <NButton size="tiny" quaternary type="primary" @click="goToGate('settings_weights')">
                    {{ t('studio.goSettingsDownload') }}
                  </NButton>
                </NSpace>
              </NCard>
            </NSpace>
          </div>

          <div class="smh-studio-scroll">
            <NCard size="small" :title="t('studio.audioAndOutput')">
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
                        {{ selectedFile ? t('studio.fileSelected', { name: selectedFile.name }) : t('studio.uploadPrompt') }}
                      </div>
                      <div class="smh-mono" style="font-size: 12px; color: var(--smh-text-muted); margin-top: 4px">
                        {{ t('studio.acceptedFormats', { exts: acceptExts }) }}
                      </div>
                    </div>
                  </NUploadDragger>
                </NUpload>

                <div>
                  <div style="font-size: 13px; margin-bottom: 6px; font-weight: 600">
                    {{ t('studio.taskNameLabel') }}
                  </div>
                  <NInput :value="derivedTaskName" disabled :placeholder="t('studio.taskNamePlaceholder')" />
                </div>

                <div>
                  <div style="font-size: 13px; margin-bottom: 6px; font-weight: 600">
                    {{ t('studio.outputParentLabel') }}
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
            {{ t('studio.currentModel', { id: studioStore.modelId }) }}
          </span>
          <NButton type="primary" size="large" :loading="uploading" @click="handleCreateDraftAndNext">
            {{ t('studio.nextToCompose') }}
          </NButton>
        </div>
      </div>

      <!-- Tab 2: 编写 -->
      <div v-else-if="activeTab === 'compose'" key="compose" class="smh-studio-pane">
        <!-- MuScriptor 专属双栏自适应布局：左配置 + 右状态与实时音符块轨 -->
        <div v-if="studioStore.modelId === 'muscriptor'" class="smh-compose-split">
          <NCard size="small" :title="t('studio.modelConfigTitle', { id: 'muscriptor' })" class="smh-pane-card">
            <NAlert
              v-if="!studioStore.taskLoading && !studioStore.currentTask"
              type="info"
              :bordered="false"
              style="margin-bottom: 10px"
            >
              {{ t('studio.noTaskAlert') }}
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
            <NCard size="small" :title="t('studio.executionStatus')" class="smh-status-card">
              <NSpace vertical :size="6">
                <NSpace align="center" justify="space-between">
                  <span style="font-size: 13px">
                    {{ studioStore.liveStage || studioStore.currentTask?.stage_text || t('status.waitingRun') }}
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
              {{ t('studio.noTaskAlert') }}
            </NAlert>

            <NCard size="small" :title="t('studio.modelConfigTitle', { id: studioStore.modelId })">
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

            <NCard v-if="studioStore.isBusy || studioStore.liveProgress > 0 || studioStore.liveError" size="small" :title="t('studio.executionStatus')">
              <NSpace vertical :size="8">
                <NSpace align="center" justify="space-between">
                  <span>{{ studioStore.liveStage || studioStore.currentTask?.stage_text || t('status.waitingRun') }}</span>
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
            {{ studioStore.currentTask ? t('studio.taskFooter', { name: studioStore.currentTask.name }) : t('studio.noTaskFooter') }}
          </span>
          <NSpace :size="10">
            <NButton
              v-if="studioStore.currentTask?.status === 'completed'"
              type="success"
              secondary
              @click="setActiveTab('preview')"
            >
              {{ t('studio.goPreview') }}
            </NButton>
            <NButton
              v-if="studioStore.isBusy"
              type="warning"
              size="large"
              @click="handleStopRun"
            >
              <template #icon><NIcon><StopOutline /></NIcon></template>
              {{ t('studio.stopTask') }}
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
              {{ t('common.startRun') }}
            </NButton>
          </NSpace>
        </div>
      </div>

      <!-- Tab 3: 预览 -->
      <div v-else key="preview" class="smh-studio-pane">
        <NAlert v-if="!studioStore.taskLoading && !studioStore.currentTask" type="info" :bordered="false" style="flex: 0 0 auto">
          {{ t('studio.previewNoTaskAlert') }}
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
