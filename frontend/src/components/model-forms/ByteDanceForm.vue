<script setup lang="ts">
import { NForm, NFormItem, NInputNumber, NRadioButton, NRadioGroup, NSlider } from 'naive-ui'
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
  <NForm label-placement="left" :label-width="150" :disabled="disabled">
    <NFormItem label="计算设备">
      <NRadioGroup :value="device" @update:value="(v) => patch('device', v)">
        <NRadioButton value="auto">自动</NRadioButton>
        <NRadioButton value="cpu">CPU</NRadioButton>
        <NRadioButton value="gpu" :disabled="!cudaAvailable">GPU</NRadioButton>
      </NRadioGroup>
    </NFormItem>
    <NFormItem label="音头阈值 (Onset)">
      <NSlider :value="Number(config.onset_threshold ?? 0.3)" :min="0.05" :max="0.9" :step="0.05" @update:value="(v) => patch('onset_threshold', v)" />
    </NFormItem>
    <NFormItem label="音尾阈值 (Offset)">
      <NSlider :value="Number(config.offset_threshold ?? 0.3)" :min="0.05" :max="0.9" :step="0.05" @update:value="(v) => patch('offset_threshold', v)" />
    </NFormItem>
    <NFormItem label="帧激活阈值 (Frame)">
      <NSlider :value="Number(config.frame_threshold ?? 0.1)" :min="0.05" :max="0.8" :step="0.05" @update:value="(v) => patch('frame_threshold', v)" />
    </NFormItem>
    <NFormItem label="踏板阈值 (Pedal)">
      <NSlider :value="Number(config.pedal_offset_threshold ?? 0.2)" :min="0.05" :max="0.9" :step="0.05" @update:value="(v) => patch('pedal_offset_threshold', v)" />
    </NFormItem>
    <NFormItem label="分段长度 (秒)">
      <NInputNumber :value="Number(config.segment_seconds ?? 10)" :min="5" :max="30" @update:value="(v) => patch('segment_seconds', v)" />
    </NFormItem>
  </NForm>
</template>
