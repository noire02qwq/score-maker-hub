<script setup lang="ts">
import { DownloadOutline } from '@vicons/ionicons5'
import { NAlert, NButton, NDataTable, NIcon, NSpace, NSpin } from 'naive-ui'
import { computed, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { ArtifactKind } from '../../api/client'

const { t } = useI18n()

const props = defineProps<{
  url: string
  downloadUrl: string
  filename: string
  kind: ArtifactKind
}>()

const loading = ref(false)
const error = ref('')
const textContent = ref('')

const isBinary = computed(() => props.kind === 'binary')

const csvData = computed(() => {
  if (props.kind !== 'csv' || !textContent.value) return { columns: [], rows: [] }
  const lines = textContent.value.split(/\r?\n/).filter((l) => l.trim() !== '')
  if (lines.length === 0) return { columns: [], rows: [] }
  const headers = lines[0].split(',')
  const columns = headers.map((h, i) => ({ title: h, key: `c${i}`, ellipsis: { tooltip: true } }))
  const rows = lines.slice(1, 201).map((line, ri) => {
    const parts = line.split(',')
    const row: Record<string, string | number> = { key: ri }
    headers.forEach((_, i) => {
      row[`c${i}`] = parts[i] ?? ''
    })
    return row
  })
  return { columns, rows }
})

async function load() {
  if (isBinary.value) {
    textContent.value = ''
    return
  }
  loading.value = true
  error.value = ''
  try {
    const resp = await fetch(props.url)
    if (!resp.ok) throw new Error(`HTTP ${resp.status}`)
    const raw = await resp.text()
    if (props.kind === 'json') {
      try {
        textContent.value = JSON.stringify(JSON.parse(raw), null, 2)
      } catch {
        textContent.value = raw
      }
    } else {
      textContent.value = raw.slice(0, 200_000)
    }
  } catch (e) {
    error.value = e instanceof Error ? e.message : t('preview.readFileFailed')
  } finally {
    loading.value = false
  }
}

watch(() => props.url, load)
onMounted(load)
</script>

<template>
  <div class="smh-data-fit">
    <NSpace justify="space-between" align="center" style="flex: 0 0 auto">
      <span class="smh-mono" style="font-size: 13px; font-weight: 600">{{ filename }}</span>
      <NButton tag="a" :href="downloadUrl" size="small" type="primary" secondary>
        <template #icon><NIcon><DownloadOutline /></NIcon></template>
        {{ t('preview.downloadFile') }}
      </NButton>
    </NSpace>

    <NAlert v-if="isBinary" type="info" :bordered="false" style="flex: 0 0 auto">
      {{ t('preview.binaryNotice') }}
    </NAlert>

    <NAlert v-else-if="error" type="error" :bordered="false" style="flex: 0 0 auto">{{ error }}</NAlert>

    <NSpin v-else :show="loading" class="smh-data-spin">
      <NDataTable
        v-if="kind === 'csv' && csvData.columns.length > 0"
        :columns="csvData.columns"
        :data="csvData.rows"
        size="small"
        flex-height
        style="flex: 1 1 0; min-height: 0; height: 100%"
      />
      <pre v-else class="smh-code-view smh-mono">{{ textContent }}</pre>
    </NSpin>
  </div>
</template>

<style scoped>
.smh-data-fit {
  flex: 1 1 0;
  height: 100%;
  min-height: 0;
  display: flex;
  flex-direction: column;
  gap: 10px;
  overflow: hidden;
}

.smh-data-spin {
  flex: 1 1 0;
  min-height: 0;
  height: 100%;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.smh-data-spin :deep(.n-spin-container),
.smh-data-spin :deep(.n-spin-content) {
  flex: 1 1 0;
  min-height: 0;
  height: 100%;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.smh-code-view {
  margin: 0;
  padding: 14px;
  flex: 1 1 0;
  min-height: 0;
  height: 100%;
  overflow: auto;
  border-radius: 8px;
  border: 1px solid var(--smh-border);
  background: var(--smh-surface-muted);
  color: var(--smh-text);
  font-size: 12px;
  line-height: 1.55;
  white-space: pre-wrap;
  word-break: break-word;
}
</style>
