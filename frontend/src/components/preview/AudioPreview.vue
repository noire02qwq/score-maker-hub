<script setup lang="ts">
import { DownloadOutline } from '@vicons/ionicons5'
import { NButton, NIcon, NSpace } from 'naive-ui'

defineProps<{
  url: string
  downloadUrl: string
  filename: string
}>()
</script>

<template>
  <NSpace vertical :size="12">
    <NSpace justify="space-between" align="center">
      <span class="smh-mono" style="font-size: 13px; font-weight: 600">{{ filename }}</span>
      <NButton tag="a" :href="downloadUrl" size="small" type="primary" secondary>
        <template #icon><NIcon><DownloadOutline /></NIcon></template>
        下载音频
      </NButton>
    </NSpace>
    <audio :src="url" controls style="width: 100%" />
  </NSpace>
</template>
