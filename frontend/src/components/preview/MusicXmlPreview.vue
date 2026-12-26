<script setup lang="ts">
import { AddOutline, RemoveOutline } from '@vicons/ionicons5'
import { NAlert, NButton, NIcon, NSpace, NSpin } from 'naive-ui'
import { OpenSheetMusicDisplay } from 'opensheetmusicdisplay'
import { onMounted, ref, watch } from 'vue'

const props = defineProps<{
  url: string
  filename: string
}>()

const containerRef = ref<HTMLDivElement | null>(null)
const loading = ref(false)
const error = ref('')
const zoom = ref(0.85)

async function renderScore() {
  if (!containerRef.value) return
  loading.value = true
  error.value = ''
  containerRef.value.innerHTML = ''
  try {
    const resp = await fetch(props.url)
    if (!resp.ok) throw new Error(`HTTP ${resp.status}`)
    const xml = await resp.text()
    const osmd = new OpenSheetMusicDisplay(containerRef.value, {
      autoResize: false,
      backend: 'svg',
      drawTitle: true,
      drawSubtitle: true,
      drawComposer: false,
      drawCredits: false,
    })
    osmd.Zoom = zoom.value
    await osmd.load(xml)
    osmd.render()
  } catch (e) {
    error.value = e instanceof Error ? e.message : 'MusicXML 渲染失败'
  } finally {
    loading.value = false
  }
}

watch([() => props.url, zoom], renderScore)
onMounted(renderScore)
</script>

<template>
  <NSpace vertical :size="10">
    <NSpace justify="space-between" align="center">
      <span class="smh-mono" style="font-size: 13px; font-weight: 600">{{ filename }}</span>
      <NSpace :size="6" align="center">
        <NButton size="small" secondary @click="zoom = Math.max(0.4, Number((zoom - 0.15).toFixed(2)))">
          <template #icon><NIcon><RemoveOutline /></NIcon></template>
        </NButton>
        <span class="smh-mono" style="min-width: 44px; text-align: center; font-size: 12px">
          {{ Math.round(zoom * 100) }}%
        </span>
        <NButton size="small" secondary @click="zoom = Math.min(2, Number((zoom + 0.15).toFixed(2)))">
          <template #icon><NIcon><AddOutline /></NIcon></template>
        </NButton>
      </NSpace>
    </NSpace>

    <NAlert v-if="error" type="error" :bordered="false">{{ error }}</NAlert>

    <NSpin :show="loading">
      <div class="smh-osmd-paper">
        <div ref="containerRef" />
      </div>
    </NSpin>
  </NSpace>
</template>

<style scoped>
.smh-osmd-paper {
  min-height: 280px;
  padding: 16px;
  border-radius: 8px;
  border: 1px solid var(--smh-border);
  background: #ffffff;
  color: #18181b;
  overflow: auto;
}
</style>
