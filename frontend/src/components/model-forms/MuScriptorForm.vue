<script setup lang="ts">
import { NCheckbox, NCheckboxGroup, NForm, NFormItem, NRadioButton, NRadioGroup, NSpace, NSwitch, NTag } from 'naive-ui'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import type { InstrumentGroup } from '../../api/client'
import FormLabelTip from '../common/FormLabelTip.vue'

const { t } = useI18n()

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
        <FormLabelTip :label="t('forms.muscriptor.modelSize')" :tip="t('forms.muscriptor.modelSizeTip')" />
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
        <FormLabelTip :label="t('forms.common.device')" :tip="t('forms.muscriptor.deviceTip')" />
      </template>
      <NSpace align="center" :size="8" wrap>
        <NRadioGroup :value="device" @update:value="(v) => patch('device', v)">
          <NRadioButton value="auto">{{ t('common.auto') }}</NRadioButton>
          <NRadioButton value="cpu">{{ t('common.cpu') }}</NRadioButton>
          <NRadioButton value="gpu" :disabled="!cudaAvailable">{{ t('forms.common.gpuCuda') }}</NRadioButton>
        </NRadioGroup>
        <NTag v-if="!cudaAvailable" size="tiny" type="warning">
          {{ t('forms.muscriptor.cudaLockedTag') }}
        </NTag>
      </NSpace>
    </NFormItem>

    <NFormItem>
      <template #label>
        <FormLabelTip :label="t('forms.muscriptor.detectTempo')" :tip="t('forms.muscriptor.detectTempoTip')" />
      </template>
      <NRadioGroup :value="detectTempo" @update:value="(v) => patch('detect_tempo', v)">
        <NRadioButton value="best-effort">{{ t('forms.muscriptor.tempoBestEffort') }}</NRadioButton>
        <NRadioButton value="true">{{ t('forms.muscriptor.tempoForce') }}</NRadioButton>
        <NRadioButton value="false">{{ t('forms.muscriptor.tempoOff') }}</NRadioButton>
      </NRadioGroup>
    </NFormItem>

    <NFormItem>
      <template #label>
        <FormLabelTip :label="t('forms.muscriptor.renderPdf')" :tip="t('forms.muscriptor.renderPdfTip')" />
      </template>
      <NSwitch :value="renderPdf" @update:value="(v) => patch('render_pdf', v)" />
    </NFormItem>

    <NFormItem>
      <template #label>
        <FormLabelTip :label="t('forms.muscriptor.instruments')" :tip="t('forms.muscriptor.instrumentsTip')" />
      </template>
      <div class="smh-inst-box">
        <div class="smh-inst-hint">{{ t('forms.muscriptor.instrumentsHint') }}</div>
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
