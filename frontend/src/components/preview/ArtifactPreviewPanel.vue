<script setup lang="ts">
import { ArchiveOutline, RefreshOutline } from '@vicons/ionicons5'
import {
  NAlert,
  NButton,
  NCard,
  NEmpty,
  NIcon,
  NSpace,
  NSpin,
  NTag,
  NTree,
  type TreeOption,
} from 'naive-ui'
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import {
  artifactFileUrl,
  artifactZipUrl,
  fetchArtifactTree,
  type ArtifactNode,
} from '../../api/client'
import AudioPreview from './AudioPreview.vue'
import DataPreview from './DataPreview.vue'
import MidiPreview from './MidiPreview.vue'
import MusicXmlPreview from './MusicXmlPreview.vue'
import PdfPreview from './PdfPreview.vue'
import { flattenArtifactFiles, formatFileSize, pickDefaultPreviewFile } from './previewUtils'

const { t } = useI18n()

const props = defineProps<{
  taskId: string
  taskName?: string
}>()

const loading = ref(false)
const error = ref('')
const rawTree = ref<ArtifactNode[]>([])
const fileCount = ref(0)
const totalBytes = ref(0)
const selectedPath = ref<string | null>(null)

const allFiles = computed(() => flattenArtifactFiles(rawTree.value))
const selectedNode = computed(() => allFiles.value.find((f) => f.path === selectedPath.value) ?? null)

function toTreeOptions(nodes: ArtifactNode[]): TreeOption[] {
  return nodes.map((n) => ({
    key: n.path,
    label: n.is_dir ? n.name : `${n.name} (${formatFileSize(n.size)})`,
    isLeaf: !n.is_dir,
    children: n.children ? toTreeOptions(n.children) : undefined,
  }))
}

const treeOptions = computed(() => toTreeOptions(rawTree.value))

async function loadTree() {
  if (!props.taskId) return
  loading.value = true
  error.value = ''
  try {
    const resp = await fetchArtifactTree(props.taskId)
    rawTree.value = resp.tree ?? []
    fileCount.value = resp.file_count ?? 0
    totalBytes.value = resp.total_bytes ?? 0
    if (!selectedPath.value || !allFiles.value.some((f) => f.path === selectedPath.value)) {
      const def = pickDefaultPreviewFile(rawTree.value)
      selectedPath.value = def?.path ?? null
    }
  } catch (e) {
    error.value = e instanceof Error ? e.message : t('preview.loadTreeFailed')
    rawTree.value = []
    fileCount.value = 0
    totalBytes.value = 0
  } finally {
    loading.value = false
  }
}

function handleSelectKeys(keys: Array<string | number>) {
  const key = String(keys[0] ?? '')
  if (allFiles.value.some((f) => f.path === key)) {
    selectedPath.value = key
  }
}

watch(() => props.taskId, loadTree)
onMounted(loadTree)
</script>

<template>
  <div class="smh-preview-fit">
    <NSpace justify="space-between" align="center" wrap class="smh-preview-toolbar">
      <NSpace :size="8" align="center">
        <NTag size="small" :bordered="false" class="smh-mono">{{ t('preview.fileCount', { count: fileCount }) }}</NTag>
        <NTag size="small" :bordered="false" class="smh-mono">{{ t('preview.totalSize', { size: formatFileSize(totalBytes) }) }}</NTag>
      </NSpace>
      <NSpace :size="8">
        <NButton size="small" @click="loadTree">
          <template #icon><NIcon><RefreshOutline /></NIcon></template>
          {{ t('preview.refreshTree') }}
        </NButton>
        <NButton
          tag="a"
          :href="artifactZipUrl(taskId)"
          type="primary"
          size="small"
          :disabled="fileCount === 0"
        >
          <template #icon><NIcon><ArchiveOutline /></NIcon></template>
          {{ t('preview.exportZip') }}
        </NButton>
      </NSpace>
    </NSpace>

    <NAlert v-if="error" type="error" :bordered="false" style="flex: 0 0 auto">{{ error }}</NAlert>

    <NSpin :show="loading" class="smh-preview-spin">
      <NEmpty
        v-if="!loading && fileCount === 0"
        :description="t('preview.emptyArtifacts')"
        style="padding: 40px 0"
      />
      <div v-else class="smh-preview-split">
        <NCard size="small" :title="t('preview.treeTitle')" class="smh-preview-pane">
          <NTree
            block-line
            default-expand-all
            :data="treeOptions"
            :selected-keys="selectedPath ? [selectedPath] : []"
            @update:selected-keys="handleSelectKeys"
          />
        </NCard>
        <NCard size="small" :title="t('preview.panelTitle')" class="smh-preview-pane">
          <Transition name="smh-fade-fast" mode="out-in">
            <div v-if="selectedNode" :key="selectedNode.path" class="smh-preview-content-wrap">
              <MidiPreview
                v-if="selectedNode.kind === 'midi'"
                :url="artifactFileUrl(taskId, selectedNode.path)"
                :filename="selectedNode.name"
              />
              <PdfPreview
                v-else-if="selectedNode.kind === 'pdf'"
                :url="artifactFileUrl(taskId, selectedNode.path)"
                :download-url="artifactFileUrl(taskId, selectedNode.path, true)"
                :filename="selectedNode.name"
              />
              <MusicXmlPreview
                v-else-if="selectedNode.kind === 'musicxml'"
                :url="artifactFileUrl(taskId, selectedNode.path)"
                :filename="selectedNode.name"
              />
              <AudioPreview
                v-else-if="selectedNode.kind === 'audio'"
                :url="artifactFileUrl(taskId, selectedNode.path)"
                :download-url="artifactFileUrl(taskId, selectedNode.path, true)"
                :filename="selectedNode.name"
              />
              <DataPreview
                v-else
                :url="artifactFileUrl(taskId, selectedNode.path)"
                :download-url="artifactFileUrl(taskId, selectedNode.path, true)"
                :filename="selectedNode.name"
                :kind="selectedNode.kind"
              />
            </div>
            <NEmpty v-else key="empty-preview" :description="t('preview.selectPrompt')" />
          </Transition>
        </NCard>
      </div>
    </NSpin>
  </div>
</template>

<style scoped>
.smh-preview-fit {
  flex: 1 1 0;
  min-height: 0;
  display: flex;
  flex-direction: column;
  gap: 10px;
  overflow: hidden;
}

.smh-preview-toolbar {
  flex: 0 0 auto;
}

.smh-preview-spin {
  flex: 1 1 0;
  min-height: 0;
  height: 100%;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.smh-preview-spin :deep(.n-spin-container),
.smh-preview-spin :deep(.n-spin-content) {
  flex: 1 1 0;
  min-height: 0;
  height: 100%;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.smh-preview-split {
  flex: 1 1 0;
  min-height: 0;
  height: 100%;
  display: grid;
  grid-template-columns: 280px minmax(0, 1fr);
  grid-template-rows: minmax(0, 1fr);
  gap: 12px;
  overflow: hidden;
}

.smh-preview-pane {
  height: 100%;
  display: flex;
  flex-direction: column;
  min-height: 0;
  overflow: hidden;
}

.smh-preview-pane :deep(.n-card__content) {
  flex: 1 1 0;
  min-height: 0;
  overflow-y: auto;
  display: flex;
  flex-direction: column;
}

.smh-preview-content-wrap {
  flex: 1 1 0;
  min-height: 0;
  height: 100%;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

@media (max-width: 900px) {
  .smh-preview-split {
    grid-template-columns: 1fr;
    grid-template-rows: auto minmax(0, 1fr);
    overflow-y: auto;
  }
}
</style>
