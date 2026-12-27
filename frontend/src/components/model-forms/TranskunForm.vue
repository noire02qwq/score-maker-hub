<script setup lang="ts">
import { NForm, NFormItem, NInputNumber, NRadioButton, NRadioGroup } from 'naive-ui'
import { computed } from 'vue'
import FormLabelTip from '../common/FormLabelTip.vue'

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
    <NFormItem>
      <template #label>
        <FormLabelTip label="计算设备" tip="自动模式下优先使用 CUDA GPU，否则回退 CPU。" />
      </template>
      <NRadioGroup :value="device" @update:value="(v) => patch('device', v)">
        <NRadioButton value="auto">自动</NRadioButton>
        <NRadioButton value="cpu">CPU</NRadioButton>
        <NRadioButton value="gpu" :disabled="!cudaAvailable">GPU</NRadioButton>
      </NRadioGroup>
    </NFormItem>
    <NFormItem>
      <template #label>
        <FormLabelTip label="分段长度 (秒)" tip="单次滑动推理窗口时长。窗口越长上下文越完整但显存/内存占用越高（默认 20 秒）。" />
      </template>
      <NInputNumber :value="Number(config.segment_size ?? 20)" :min="5" :max="60" @update:value="(v) => patch('segment_size', v)" />
    </NFormItem>
    <NFormItem>
      <template #label>
        <FormLabelTip label="分段步长 (秒)" tip="相邻推理窗口的移动间隔（应小于分段长度）。重叠越多边界音符越平滑，但耗时更长（默认 10 秒）。" />
      </template>
      <NInputNumber :value="Number(config.segment_hop_size ?? 10)" :min="2" :max="30" @update:value="(v) => patch('segment_hop_size', v)" />
    </NFormItem>
  </NForm>
</template>
