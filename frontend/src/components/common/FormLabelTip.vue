<script setup lang="ts">
import { HelpCircleOutline } from '@vicons/ionicons5'
import { NIcon, NTooltip } from 'naive-ui'

defineProps<{
  label: string
  tip: string
}>()
</script>

<template>
  <span class="smh-label-tip">
    <span>{{ label }}</span>
    <NTooltip trigger="hover" :style="{ maxWidth: '300px' }">
      <template #trigger>
        <NIcon size="15" class="smh-tip-icon" :aria-label="`${label}说明`">
          <HelpCircleOutline />
        </NIcon>
      </template>
      {{ tip }}
    </NTooltip>
  </span>
</template>

<style scoped>
.smh-label-tip {
  display: inline-flex;
  align-items: center;
  gap: 4px;
}

.smh-tip-icon {
  color: var(--smh-text-muted);
  cursor: help;
  vertical-align: middle;
  transition: color 0.15s ease;
}

.smh-tip-icon:hover {
  color: var(--smh-primary);
}
</style>
