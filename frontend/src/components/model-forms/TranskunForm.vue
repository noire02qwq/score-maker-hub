<script setup lang="ts">
import { NForm, NFormItem, NInputNumber, NRadioButton, NRadioGroup } from 'naive-ui'
import { computed } from 'vue'

const props = defineProps<{
  config: Record<string, unknown>
  cudaAvailable: boolean
  disabled?: boolean
}>()

const emit = defineEmits<{
  (e: 'update:config', val: Record<string, unknown>): void
}>()

function patch(key: string, value: unknown) {
  emit('update:config', { ...props.config, [key]: value })
}

const device = computed(() => String(props.config.device || 'auto'))
</script>

<template>
  <NForm label-placement="left" :label-width="140" :disabled="disabled">
    <NFormItem label="计算设备">
      <NRadioGroup :value="device" @update:value="(v) => patch('device', v)">
        <NRadioButton value="auto">自动</NRadioButton>
        <NRadioButton value="cpu">CPU</NRadioButton>
        <NRadioButton value="gpu" :disabled="!cudaAvailable">GPU</NRadioButton>
      </NRadioGroup>
    </NFormItem>
    <NFormItem label="分段长度 (秒)">
      <NInputNumber :value="Number(config.segment_size ?? 20)" :min="5" :max="60" @update:value="(v) => patch('segment_size', v)" />
    </NFormItem>
    <NFormItem label="分段步长 (秒)">
      <NInputNumber :value="Number(config.segment_hop_size ?? 10)" :min="2" :max="30" @update:value="(v) => patch('segment_hop_size', v)" />
    </NFormItem>
  </NForm>
</template>
