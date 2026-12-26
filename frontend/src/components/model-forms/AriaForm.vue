<script setup lang="ts">
import { NAlert, NForm, NFormItem, NInputNumber, NSwitch } from 'naive-ui'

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
</script>

<template>
  <NForm label-placement="left" :label-width="140" :disabled="disabled">
    <NAlert v-if="!cudaAvailable" type="error" :bordered="false" style="margin-bottom: 12px">
      Aria-AMT 刚需 CUDA GPU 推理环境，请在设置页完成 CUDA 联合校验后再运行。
    </NAlert>
    <NFormItem label="模型变体">
      <span class="smh-mono">{{ String(config.variant || 'medium-double') }}</span>
    </NFormItem>
    <NFormItem label="批大小 (Batch Size)">
      <NInputNumber :value="Number(config.batch_size ?? 1)" :min="1" :max="8" @update:value="(v) => patch('batch_size', v)" />
    </NFormItem>
    <NFormItem label="torch.compile 加速">
      <NSwitch :value="Boolean(config.compile ?? false)" @update:value="(v) => patch('compile', v)" />
    </NFormItem>
    <NFormItem label="Int8 量化 (BF16 GPU)">
      <NSwitch :value="Boolean(config.q8 ?? false)" @update:value="(v) => patch('q8', v)" />
    </NFormItem>
  </NForm>
</template>
