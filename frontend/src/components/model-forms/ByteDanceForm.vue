<script setup lang="ts">
import { NForm, NFormItem, NInputNumber, NRadioButton, NRadioGroup, NSlider } from 'naive-ui'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import FormLabelTip from '../common/FormLabelTip.vue'

const { t } = useI18n()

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
        <FormLabelTip :label="t('forms.common.device')" :tip="t('forms.common.deviceTip')" />
      </template>
      <NRadioGroup :value="device" @update:value="(v) => patch('device', v)">
        <NRadioButton value="auto">{{ t('common.auto') }}</NRadioButton>
        <NRadioButton value="cpu">{{ t('common.cpu') }}</NRadioButton>
        <NRadioButton value="gpu" :disabled="!cudaAvailable">{{ t('common.gpu') }}</NRadioButton>
      </NRadioGroup>
    </NFormItem>
    <NFormItem>
      <template #label>
        <FormLabelTip :label="t('forms.bytedance.onsetThreshold')" :tip="t('forms.bytedance.onsetThresholdTip')" />
      </template>
      <NSlider :value="Number(config.onset_threshold ?? 0.3)" :min="0.05" :max="0.9" :step="0.05" @update:value="(v) => patch('onset_threshold', v)" />
    </NFormItem>
    <NFormItem>
      <template #label>
        <FormLabelTip :label="t('forms.bytedance.offsetThreshold')" :tip="t('forms.bytedance.offsetThresholdTip')" />
      </template>
      <NSlider :value="Number(config.offset_threshold ?? 0.3)" :min="0.05" :max="0.9" :step="0.05" @update:value="(v) => patch('offset_threshold', v)" />
    </NFormItem>
    <NFormItem>
      <template #label>
        <FormLabelTip :label="t('forms.bytedance.frameThreshold')" :tip="t('forms.bytedance.frameThresholdTip')" />
      </template>
      <NSlider :value="Number(config.frame_threshold ?? 0.1)" :min="0.05" :max="0.8" :step="0.05" @update:value="(v) => patch('frame_threshold', v)" />
    </NFormItem>
    <NFormItem>
      <template #label>
        <FormLabelTip :label="t('forms.bytedance.pedalThreshold')" :tip="t('forms.bytedance.pedalThresholdTip')" />
      </template>
      <NSlider :value="Number(config.pedal_offset_threshold ?? 0.2)" :min="0.05" :max="0.9" :step="0.05" @update:value="(v) => patch('pedal_offset_threshold', v)" />
    </NFormItem>
    <NFormItem>
      <template #label>
        <FormLabelTip :label="t('forms.bytedance.segmentSeconds')" :tip="t('forms.bytedance.segmentSecondsTip')" />
      </template>
      <NInputNumber :value="Number(config.segment_seconds ?? 10)" :min="5" :max="30" @update:value="(v) => patch('segment_seconds', v)" />
    </NFormItem>
  </NForm>
</template>
