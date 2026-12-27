<script setup lang="ts">
import {
  AddOutline,
  ArrowUpOutline,
  DesktopOutline,
  FolderOpenOutline,
  FolderOutline,
  RefreshOutline,
} from '@vicons/ionicons5'
import {
  NAlert,
  NBreadcrumb,
  NBreadcrumbItem,
  NButton,
  NEmpty,
  NIcon,
  NInput,
  NModal,
  NSpace,
  NSpin,
  NTooltip,
  useMessage,
} from 'naive-ui'
import { computed, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { createDir, isWailsDesktop, listDirs, selectNativeDirectory, type DirEntry } from '../../api/client'

const props = defineProps<{
  show: boolean
  initialPath?: string
}>()

const emit = defineEmits<{
  (e: 'update:show', value: boolean): void
  (e: 'select', path: string): void
}>()

const { t } = useI18n()
const message = useMessage()
const loading = ref(false)
const creating = ref(false)
const error = ref('')
const root = ref('/data/outputs')
const hostRoot = ref('./data/outputs')
const current = ref('/data/outputs')
const parent = ref('')
const entries = ref<DirEntry[]>([])
const selectedPath = ref('')
const newFolderName = ref('')
const webkitInputRef = ref<HTMLInputElement | null>(null)
const wailsDesktop = isWailsDesktop()

const breadcrumbs = computed(() => {
  const base = root.value.replace(/\/+$/, '')
  const cur = current.value.replace(/\/+$/, '')
  const items: Array<{ label: string; path: string }> = [{ label: base || '/', path: root.value }]
  if (!cur.startsWith(base) || cur === base) return items
  const rest = cur.slice(base.length).replace(/^\/+/, '')
  let acc = base
  for (const part of rest.split('/').filter(Boolean)) {
    acc = `${acc}/${part}`
    items.push({ label: part, path: acc })
  }
  return items
})

async function load(target?: string) {
  loading.value = true
  error.value = ''
  try {
    const res = await listDirs(target)
    root.value = res.root
    hostRoot.value = res.host_root || './data/outputs'
    current.value = res.current
    parent.value = res.parent
    entries.value = res.entries ?? []
    selectedPath.value = res.current
  } catch (e) {
    error.value = e instanceof Error ? e.message : t('dirPicker.toastReadFailed')
  } finally {
    loading.value = false
  }
}

async function handleCreateFolder() {
  const name = newFolderName.value.trim()
  if (!name) return
  creating.value = true
  try {
    const created = await createDir(current.value, name)
    newFolderName.value = ''
    message.success(t('dirPicker.toastCreated', { name: created.name }))
    await load(created.path)
  } catch (e) {
    message.error(e instanceof Error ? e.message : t('dirPicker.toastCreateFailed'))
  } finally {
    creating.value = false
  }
}

async function ensureAndSelectFolderName(name: string) {
  const clean = name.trim()
  if (!clean) return
  try {
    const created = await createDir(current.value, clean)
    message.success(t('dirPicker.toastMapped', { path: created.path }))
    emit('select', created.path)
    emit('update:show', false)
  } catch (e) {
    message.error(e instanceof Error ? e.message : t('dirPicker.toastMapFailed'))
  }
}

async function openSystemExplorer() {
  if (wailsDesktop) {
    const picked = await selectNativeDirectory(current.value || undefined)
    if (picked) {
      emit('select', picked)
      emit('update:show', false)
    }
    return
  }
  const w = window as unknown as {
    showDirectoryPicker?: (opts?: { mode?: string }) => Promise<{ name?: string }>
  }
  if (typeof w.showDirectoryPicker === 'function') {
    try {
      const handle = await w.showDirectoryPicker({ mode: 'readwrite' })
      if (handle?.name) {
        await ensureAndSelectFolderName(handle.name)
      }
    } catch (e) {
      // 用户主动取消选择时忽略报错
      if (e instanceof DOMException && e.name === 'AbortError') return
      message.warning(t('dirPicker.toastExplorerFallback'))
    }
    return
  }
  webkitInputRef.value?.click()
}

async function handleWebkitDirChange(ev: Event) {
  const input = ev.target as HTMLInputElement
  const first = input.files?.[0] as (File & { webkitRelativePath?: string }) | undefined
  if (first?.webkitRelativePath) {
    const folder = first.webkitRelativePath.split('/')[0]
    if (folder) await ensureAndSelectFolderName(folder)
  }
  input.value = ''
}

function handleConfirm() {
  emit('select', selectedPath.value || current.value)
  emit('update:show', false)
}

watch(
  () => props.show,
  (open) => {
    if (open) void load(props.initialPath || undefined)
  },
)
</script>

<template>
  <NModal
    :show="show"
    preset="card"
    :title="t('dirPicker.modalTitle')"
    style="width: 580px; max-width: 94vw"
    @update:show="(v) => emit('update:show', v)"
  >
    <NSpace vertical :size="10">
      <div class="smh-picker-meta">
        <span class="smh-mono">{{ t('dirPicker.hostMount', { root: hostRoot }) }}</span>
        <NTooltip trigger="hover" :style="{ maxWidth: '300px' }">
          <template #trigger>
            <span>
              <NButton
                size="tiny"
                secondary
                type="primary"
                :disabled="!wailsDesktop"
                @click="openSystemExplorer"
              >
                <template #icon><NIcon><DesktopOutline /></NIcon></template>
                {{ t('dirPicker.openExplorer') }}
              </NButton>
            </span>
          </template>
          {{ wailsDesktop ? t('dirPicker.explorerTipDesktop') : t('dirPicker.explorerTipWeb') }}
        </NTooltip>
        <input
          ref="webkitInputRef"
          type="file"
          webkitdirectory
          directory
          style="display: none"
          @change="handleWebkitDirChange"
        />
      </div>

      <div class="smh-picker-bar">
        <NButton size="small" :disabled="!parent" :title="t('dirPicker.parentDir')" @click="load(parent)">
          <template #icon><NIcon><ArrowUpOutline /></NIcon></template>
        </NButton>
        <NBreadcrumb style="flex: 1; min-width: 0; overflow: hidden">
          <NBreadcrumbItem
            v-for="item in breadcrumbs"
            :key="item.path"
            @click="load(item.path)"
          >
            <span class="smh-mono">{{ item.label }}</span>
          </NBreadcrumbItem>
        </NBreadcrumb>
        <NButton size="small" :title="t('dirPicker.refresh')" @click="load(current)">
          <template #icon><NIcon><RefreshOutline /></NIcon></template>
        </NButton>
      </div>

      <NAlert v-if="error" type="error" :bordered="false">{{ error }}</NAlert>

      <NSpin :show="loading">
        <div class="smh-picker-list">
          <NEmpty
            v-if="!loading && entries.length === 0"
            :description="t('dirPicker.empty')"
            size="small"
            style="padding: 36px 0"
          />
          <div
            v-for="entry in entries"
            :key="entry.path"
            class="smh-picker-item"
            :class="{ 'is-selected': selectedPath === entry.path }"
            @click="selectedPath = entry.path"
            @dblclick="load(entry.path)"
          >
            <NIcon size="18" style="color: var(--smh-primary)">
              <FolderOpenOutline v-if="selectedPath === entry.path" />
              <FolderOutline v-else />
            </NIcon>
            <span class="smh-mono" style="font-size: 13px">{{ entry.name }}</span>
          </div>
        </div>
      </NSpin>

      <div class="smh-picker-create">
        <NInput
          v-model:value="newFolderName"
          size="small"
          :placeholder="t('dirPicker.newFolderPlaceholder')"
          @keyup.enter="handleCreateFolder"
        />
        <NButton
          size="small"
          secondary
          type="primary"
          :loading="creating"
          :disabled="!newFolderName.trim()"
          @click="handleCreateFolder"
        >
          <template #icon><NIcon><AddOutline /></NIcon></template>
          {{ t('dirPicker.newFolderBtn') }}
        </NButton>
      </div>

      <NSpace justify="space-between" align="center" style="margin-top: 4px">
        <span class="smh-mono" style="font-size: 12px; color: var(--smh-text-muted); max-width: 340px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap">
          {{ t('dirPicker.selectedPrefix', { path: selectedPath || current }) }}
        </span>
        <NSpace :size="8">
          <NButton @click="emit('update:show', false)">{{ t('common.cancel') }}</NButton>
          <NButton type="primary" @click="handleConfirm">{{ t('dirPicker.confirm') }}</NButton>
        </NSpace>
      </NSpace>
    </NSpace>
  </NModal>
</template>

<style scoped>
.smh-picker-meta {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  font-size: 12px;
  color: var(--smh-text-muted);
}

.smh-picker-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 8px;
  border-radius: 8px;
  background: var(--smh-surface-muted);
  border: 1px solid var(--smh-border);
}

.smh-picker-list {
  height: 250px;
  overflow-y: auto;
  border-radius: 8px;
  border: 1px solid var(--smh-border);
  background: var(--smh-surface);
  padding: 6px;
}

.smh-picker-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 10px;
  border-radius: 6px;
  cursor: pointer;
}

.smh-picker-item:hover {
  background: var(--smh-surface-muted);
}

.smh-picker-item.is-selected {
  background: var(--smh-surface-muted);
  outline: 1px solid var(--smh-primary);
}

.smh-picker-create {
  display: flex;
  align-items: center;
  gap: 8px;
}
</style>
