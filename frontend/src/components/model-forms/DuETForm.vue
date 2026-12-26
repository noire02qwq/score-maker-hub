<script setup lang="ts">
import { NForm, NFormItem, NInputNumber, NRadioButton, NRadioGroup, NSpace, NSwitch } from 'naive-ui'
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
const inputType = computed(() => String(props.config.input_type || 'auto'))
</script>

<template>
  <NForm label-placement="left" :label-width="120" :disabled="disabled">
    <NFormItem label="计算设备">
      <NRadioGroup :value="device" @update:value="(v) => patch('device', v)">
        <NRadioButton value="auto">自动</NRadioButton>
        <NRadioButton value="cpu">CPU</NRadioButton>
        <NRadioButton value="gpu" :disabled="!cudaAvailable">GPU</NRadioButton>
      </NRadioGroup>
    </NFormItem>
    <NFormItem label="输入类型">
      <NRadioGroup :value="inputType" @update:value="(v) => patch('input_type', v)">
        <NRadioButton value="auto">自动识别</NRadioButton>
        <NRadioButton value="audio">钢琴音频</NRadioButton>
        <NRadioButton value="midi">演奏 MIDI</NRadioButton>
      </NRadioGroup>
    </NFormItem>
    <NFormItem label="可读制谱选项">
      <NSpace :size="16" wrap>
        <span>自动调号 <NSwitch :value="Boolean(config.auto_keys ?? true)" @update:value="(v) => patch('auto_keys', v)" /></span>
        <span>智能等音拼写 <NSwitch :value="Boolean(config.auto_spelling ?? true)" @update:value="(v) => patch('auto_spelling', v)" /></span>
        <span>快速音群优化 <NSwitch :value="Boolean(config.auto_runs ?? true)" @update:value="(v) => patch('auto_runs', v)" /></span>
        <span>滑音记号 <NSwitch :value="Boolean(config.auto_gliss ?? true)" @update:value="(v) => patch('auto_gliss', v)" /></span>
      </NSpace>
    </NFormItem>
    <NFormItem label="转调惩罚">
      <NInputNumber :value="Number(config.key_switch ?? 6)" :min="0" :max="50" @update:value="(v) => patch('key_switch', v)" />
    </NFormItem>
    <NFormItem label="附加渲染 PDF">
      <NSwitch :value="Boolean(config.render_pdf ?? true)" @update:value="(v) => patch('render_pdf', v)" />
    </NFormItem>
  </NForm>
</template>
