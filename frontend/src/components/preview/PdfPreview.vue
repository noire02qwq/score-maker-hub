<script setup lang="ts">
import { DownloadOutline, OpenOutline } from '@vicons/ionicons5'
import { NButton, NIcon, NSpace } from 'naive-ui'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()

defineProps<{
  url: string
  downloadUrl: string
  filename: string
}>()
</script>

<template>
  <div class="smh-pdf-fit">
    <NSpace justify="space-between" align="center" style="flex: 0 0 auto">
      <span class="smh-mono" style="font-size: 13px; font-weight: 600">{{ filename }}</span>
      <NSpace :size="8">
        <NButton tag="a" :href="url" target="_blank" size="small" secondary>
          <template #icon><NIcon><OpenOutline /></NIcon></template>
          {{ t('preview.openNewTab') }}
        </NButton>
        <NButton tag="a" :href="downloadUrl" size="small" type="primary" secondary>
          <template #icon><NIcon><DownloadOutline /></NIcon></template>
          {{ t('preview.downloadPdf') }}
        </NButton>
      </NSpace>
    </NSpace>
    <iframe :src="url" class="smh-pdf-frame" :title="t('preview.pdfFrameTitle')" />
  </div>
</template>

<style scoped>
.smh-pdf-fit {
  flex: 1 1 0;
  height: 100%;
  min-height: 0;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.smh-pdf-frame {
  flex: 1 1 0;
  width: 100%;
  height: 100%;
  min-height: 0;
  border: 1px solid var(--smh-border);
  border-radius: 8px;
  background: #ffffff;
}
</style>
