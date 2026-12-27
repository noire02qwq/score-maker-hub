<script setup lang="ts">
import { NAlert, NForm, NFormItem, NInputNumber, NSwitch } from 'naive-ui'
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
</script>

<template>
  <NForm label-placement="left" :label-width="160" :disabled="disabled">
    <NAlert v-if="!cudaAvailable" type="error" :bordered="false" style="margin-bottom: 12px">
      {{ t('forms.aria.cudaAlert') }}
    </NAlert>
    <NFormItem>
      <template #label>
        <FormLabelTip :label="t('forms.aria.variant')" :tip="t('forms.aria.variantTip')" />
      </template>
      <span class="smh-mono">{{ String(config.variant || 'medium-double') }}</span>
    </NFormItem>
    <NFormItem>
      <template #label>
        <FormLabelTip :label="t('forms.aria.batchSize')" :tip="t('forms.aria.batchSizeTip')" />
      </template>
      <NInputNumber :value="Number(config.batch_size ?? 1)" :min="1" :max="8" @update:value="(v) => patch('batch_size', v)" />
    </NFormItem>
    <NFormItem>
      <template #label>
        <FormLabelTip :label="t('forms.aria.compile')" :tip="t('forms.aria.compileTip')" />
      </template>
      <NSwitch :value="Boolean(config.compile ?? false)" @update:value="(v) => patch('compile', v)" />
    </NFormItem>
    <NFormItem>
      <template #label>
        <FormLabelTip :label="t('forms.aria.q8')" :tip="t('forms.aria.q8Tip')" />
      </template>
      <NSwitch :value="Boolean(config.q8 ?? false)" @update:value="(v) => patch('q8', v)" />
    </NFormItem>
  </NForm>
</template>
