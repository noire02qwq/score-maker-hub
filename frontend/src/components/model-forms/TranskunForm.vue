<script setup lang="ts">
import { NForm, NFormItem, NInputNumber, NRadioButton, NRadioGroup } from 'naive-ui'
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
  <NForm label-placement="left" :label-width="150" :disabled="disabled">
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
        <FormLabelTip :label="t('forms.transkun.segmentSize')" :tip="t('forms.transkun.segmentSizeTip')" />
      </template>
      <NInputNumber :value="Number(config.segment_size ?? 20)" :min="5" :max="60" @update:value="(v) => patch('segment_size', v)" />
    </NFormItem>
    <NFormItem>
      <template #label>
        <FormLabelTip :label="t('forms.transkun.segmentHop')" :tip="t('forms.transkun.segmentHopTip')" />
      </template>
      <NInputNumber :value="Number(config.segment_hop_size ?? 10)" :min="2" :max="30" @update:value="(v) => patch('segment_hop_size', v)" />
    </NFormItem>
  </NForm>
</template>
