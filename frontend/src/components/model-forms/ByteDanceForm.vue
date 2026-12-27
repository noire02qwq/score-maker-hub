<script setup lang="ts">
import { NForm, NFormItem, NInputNumber, NRadioButton, NRadioGroup, NSlider } from 'naive-ui'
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
  <NForm label-placement="left" :label-width="160" :disabled="disabled">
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
        <FormLabelTip label="音头阈值 (Onset)" tip="判定一个新音符起音（按键）的置信度门槛（默认 0.3）。调高可减少杂音误检，调低可减少漏音。" />
      </template>
      <NSlider :value="Number(config.onset_threshold ?? 0.3)" :min="0.05" :max="0.9" :step="0.05" @update:value="(v) => patch('onset_threshold', v)" />
    </NFormItem>
    <NFormItem>
      <template #label>
        <FormLabelTip label="音尾阈值 (Offset)" tip="判定音符释放结束的置信度门槛（默认 0.3）。" />
      </template>
      <NSlider :value="Number(config.offset_threshold ?? 0.3)" :min="0.05" :max="0.9" :step="0.05" @update:value="(v) => patch('offset_threshold', v)" />
    </NFormItem>
    <NFormItem>
      <template #label>
        <FormLabelTip label="帧激活阈值 (Frame)" tip="判定音符在每帧持续存在的门槛（默认 0.1）。" />
      </template>
      <NSlider :value="Number(config.frame_threshold ?? 0.1)" :min="0.05" :max="0.8" :step="0.05" @update:value="(v) => patch('frame_threshold', v)" />
    </NFormItem>
    <NFormItem>
      <template #label>
        <FormLabelTip label="踏板阈值 (Pedal)" tip="判定延音踏板（CC64）抬起的阈值（默认 0.2）。调低会让踏板更灵敏。" />
      </template>
      <NSlider :value="Number(config.pedal_offset_threshold ?? 0.2)" :min="0.05" :max="0.9" :step="0.05" @update:value="(v) => patch('pedal_offset_threshold', v)" />
    </NFormItem>
    <NFormItem>
      <template #label>
        <FormLabelTip label="分段长度 (秒)" tip="推理时的音频切片长度（默认 10 秒）。显存紧张时可调小。" />
      </template>
      <NInputNumber :value="Number(config.segment_seconds ?? 10)" :min="5" :max="30" @update:value="(v) => patch('segment_seconds', v)" />
    </NFormItem>
  </NForm>
</template>
