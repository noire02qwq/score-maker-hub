<script setup lang="ts">
import { NAlert, NForm, NFormItem, NInputNumber, NSwitch } from 'naive-ui'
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
</script>

<template>
  <NForm label-placement="left" :label-width="160" :disabled="disabled">
    <NAlert v-if="!cudaAvailable" type="error" :bordered="false" style="margin-bottom: 12px">
      Aria-AMT 刚需 CUDA GPU 推理环境，请在设置页完成 CUDA 联合校验后再运行。
    </NAlert>
    <NFormItem>
      <template #label>
        <FormLabelTip label="模型变体" tip="当前预置 EleutherAI Aria-AMT v1.0 medium-double 权重，对真实/带环境噪钢琴录音抗干扰能力较强。" />
      </template>
      <span class="smh-mono">{{ String(config.variant || 'medium-double') }}</span>
    </NFormItem>
    <NFormItem>
      <template #label>
        <FormLabelTip label="批大小 (Batch Size)" tip="同时并行的音频片段数（默认 1）。调大可提升长曲吞吐速度，但会明显增加显存占用。" />
      </template>
      <NInputNumber :value="Number(config.batch_size ?? 1)" :min="1" :max="8" @update:value="(v) => patch('batch_size', v)" />
    </NFormItem>
    <NFormItem>
      <template #label>
        <FormLabelTip label="torch.compile 加速" tip="开启后会预编译算子，长曲推理更快，但首次启动编译会增加 30–60 秒等待时间。" />
      </template>
      <NSwitch :value="Boolean(config.compile ?? false)" @update:value="(v) => patch('compile', v)" />
    </NFormItem>
    <NFormItem>
      <template #label>
        <FormLabelTip label="Int8 量化 (BF16 GPU)" tip="降低显存占用并可能加速推理，但仅建议在支持 BF16 的 NVIDIA Ampere 及以上显卡使用。" />
      </template>
      <NSwitch :value="Boolean(config.q8 ?? false)" @update:value="(v) => patch('q8', v)" />
    </NFormItem>
  </NForm>
</template>
