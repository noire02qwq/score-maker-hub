<script setup lang="ts">
import { DownloadOutline, OpenOutline } from '@vicons/ionicons5'
import { NButton, NIcon, NSpace } from 'naive-ui'

defineProps<{
  url: string
  downloadUrl: string
  filename: string
}>()
</script>

<template>
  <NSpace vertical :size="10">
    <NSpace justify="space-between" align="center">
      <span class="smh-mono" style="font-size: 13px; font-weight: 600">{{ filename }}</span>
      <NSpace :size="8">
        <NButton tag="a" :href="url" target="_blank" size="small" secondary>
          <template #icon><NIcon><OpenOutline /></NIcon></template>
          新标签打开
        </NButton>
        <NButton tag="a" :href="downloadUrl" size="small" type="primary" secondary>
          <template #icon><NIcon><DownloadOutline /></NIcon></template>
          下载 PDF
        </NButton>
      </NSpace>
    </NSpace>
    <iframe :src="url" class="smh-pdf-frame" title="PDF 乐谱预览" />
  </NSpace>
</template>

<style scoped>
.smh-pdf-frame {
  width: 100%;
  height: 540px;
  border: 1px solid var(--smh-border);
  border-radius: 8px;
  background: #ffffff;
}
</style>
