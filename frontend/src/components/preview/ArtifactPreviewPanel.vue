<script setup lang="ts">
import { ArchiveOutline, RefreshOutline } from '@vicons/ionicons5'
import {
  NAlert,
  NButton,
  NCard,
  NEmpty,
  NGrid,
  NGi,
  NIcon,
  NSpace,
  NSpin,
  NTag,
  NTree,
  type TreeOption,
} from 'naive-ui'
import { computed, onMounted, ref, watch } from 'vue'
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
    error.value = e instanceof Error ? e.message : '加载产物文件树失败'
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
  <NSpace vertical :size="14">
    <NSpace justify="space-between" align="center" wrap>
      <NSpace :size="8" align="center">
        <NTag size="small" :bordered="false" class="smh-mono">{{ fileCount }} 个文件</NTag>
        <NTag size="small" :bordered="false" class="smh-mono">共 {{ formatFileSize(totalBytes) }}</NTag>
      </NSpace>
      <NSpace :size="8">
        <NButton size="small" @click="loadTree">
          <template #icon><NIcon><RefreshOutline /></NIcon></template>
          刷新文件树
        </NButton>
        <NButton
          tag="a"
          :href="artifactZipUrl(taskId)"
          type="primary"
          size="small"
          :disabled="fileCount === 0"
        >
          <template #icon><NIcon><ArchiveOutline /></NIcon></template>
          导出成果 ZIP
        </NButton>
      </NSpace>
    </NSpace>

    <NAlert v-if="error" type="error" :bordered="false">{{ error }}</NAlert>

    <NSpin :show="loading">
      <NEmpty
        v-if="!loading && fileCount === 0"
        description="当前任务尚无产物文件，请先完成运行"
        style="padding: 40px 0"
      />
      <NGrid v-else :cols="12" :x-gap="14" :y-gap="14" responsive="screen" item-responsive>
        <NGi span="12 m:4">
          <NCard size="small" title="产物文件树" style="height: 100%">
            <NTree
              block-line
              default-expand-all
              :data="treeOptions"
              :selected-keys="selectedPath ? [selectedPath] : []"
              @update:selected-keys="handleSelectKeys"
            />
          </NCard>
        </NGi>
        <NGi span="12 m:8">
          <NCard size="small" title="产物预览">
            <template v-if="selectedNode">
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
            </template>
            <NEmpty v-else description="请从左侧文件树选择一个产物文件" />
          </NCard>
        </NGi>
      </NGrid>
    </NSpin>
  </NSpace>
</template>
