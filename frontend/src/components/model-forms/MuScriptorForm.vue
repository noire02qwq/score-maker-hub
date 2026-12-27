<script setup lang="ts">
import { NCheckbox, NCheckboxGroup, NForm, NFormItem, NRadioButton, NRadioGroup, NSpace, NSwitch, NTag } from 'naive-ui'
import { computed } from 'vue'
import type { InstrumentGroup } from '../../api/client'
import FormLabelTip from '../common/FormLabelTip.vue'

const props = defineProps<{
  config: Record<string, unknown>
  cudaAvailable: boolean
  instrumentGroups: InstrumentGroup[]
  disabled?: boolean
}>()

const emit = defineEmits<{
  (e: 'update:config', val: Record<string, unknown>): void
}>()

function patch(key: string, value: unknown) {
  emit('update:config', { ...props.config, [key]: value })
}

const modelSize = computed(() => String(props.config.model_size || 'small'))
const device = computed(() => String(props.config.device || 'auto'))
const detectTempo = computed(() => String(props.config.detect_tempo || 'best-effort'))
const renderPdf = computed(() => Boolean(props.config.render_pdf ?? true))
const instruments = computed(() => (Array.isArray(props.config.instruments) ? (props.config.instruments as string[]) : []))
</script>

<template>
  <NForm size="small" label-placement="left" :label-width="112" :disabled="disabled" class="smh-compact-form">
    <NFormItem>
      <template #label>
        <FormLabelTip label="模型规格" tip="Small 速度最快且支持 CPU；Medium 兼顾精度与速度；Large 精度最高，启用自动半精度显存适配后 8GB GPU 也可运行（刚需 GPU）。" />
      </template>
      <NRadioGroup :value="modelSize" @update:value="(v) => patch('model_size', v)">
        <NRadioButton value="small">Small (~100M)</NRadioButton>
        <NRadioButton value="medium">Medium (~300M)</NRadioButton>
        <NRadioButton value="large" :disabled="!cudaAvailable">
          Large (~1.3B · GPU)
        </NRadioButton>
      </NRadioGroup>
    </NFormItem>

    <NFormItem>
      <template #label>
        <FormLabelTip label="计算设备" tip="自动模式下优先使用 CUDA GPU 并按可用显存自动选择精度；显存不足时自动降档或退回 CPU。" />
      </template>
      <NSpace align="center" :size="8" wrap>
        <NRadioGroup :value="device" @update:value="(v) => patch('device', v)">
          <NRadioButton value="auto">自动</NRadioButton>
          <NRadioButton value="cpu">CPU</NRadioButton>
          <NRadioButton value="gpu" :disabled="!cudaAvailable">GPU (CUDA)</NRadioButton>
        </NRadioGroup>
        <NTag v-if="!cudaAvailable" size="tiny" type="warning">
          CUDA 未就绪，large 与 GPU 已锁定
        </NTag>
      </NSpace>
    </NFormItem>

    <NFormItem>
      <template #label>
        <FormLabelTip label="节拍检测" tip="自动估计音频速度与小节拍号网格，用于对齐五线谱。「自动（失败降级）」在节拍模型不可用时仍会正常输出 MIDI。" />
      </template>
      <NRadioGroup :value="detectTempo" @update:value="(v) => patch('detect_tempo', v)">
        <NRadioButton value="best-effort">自动（失败降级）</NRadioButton>
        <NRadioButton value="true">强制检测</NRadioButton>
        <NRadioButton value="false">关闭</NRadioButton>
      </NRadioGroup>
    </NFormItem>

    <NFormItem>
      <template #label>
        <FormLabelTip label="渲染乐谱 PDF" tip="转写完成后调用 MuseScore 4 将乐谱渲染为可打印预览的 PDF。" />
      </template>
      <NSwitch :value="renderPdf" @update:value="(v) => patch('render_pdf', v)" />
    </NFormItem>

    <NFormItem>
      <template #label>
        <FormLabelTip label="乐器约束" tip="留空则全自动识别所有乐器；若已知音频仅包含特定乐器，勾选后可显著减少串轨与误识别。" />
      </template>
      <div class="smh-inst-box">
        <div class="smh-inst-hint">留空则全自动识别所有乐器；勾选特定乐器可提高分轨稳定性。</div>
        <NCheckboxGroup :value="instruments" @update:value="(v) => patch('instruments', v)">
          <div class="smh-inst-groups">
            <div v-for="g in instrumentGroups" :key="g.name" class="smh-inst-row">
              <span class="smh-inst-group-label">{{ g.name }}：</span>
              <NCheckbox
                v-for="item in g.items"
                :key="item.id"
                :value="item.id"
                :label="item.label"
                size="small"
              />
            </div>
          </div>
        </NCheckboxGroup>
      </div>
    </NFormItem>
  </NForm>
</template>

<style scoped>
.smh-compact-form :deep(.n-form-item) {
  margin-bottom: 6px;
}

.smh-compact-form :deep(.n-form-item-feedback-wrapper) {
  min-height: 4px;
}

.smh-inst-box {
  width: 100%;
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.smh-inst-hint {
  font-size: 12px;
  color: var(--smh-text-muted);
}

.smh-inst-groups {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.smh-inst-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 4px 10px;
}

.smh-inst-group-label {
  font-size: 12px;
  font-weight: 600;
  color: var(--smh-text);
}
</style>
