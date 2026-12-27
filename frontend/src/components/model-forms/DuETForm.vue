<script setup lang="ts">
import { NForm, NFormItem, NInputNumber, NRadioButton, NRadioGroup, NSpace, NSwitch } from 'naive-ui'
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
const inputType = computed(() => String(props.config.input_type || 'auto'))
</script>

<template>
  <NForm label-placement="left" :label-width="130" :disabled="disabled">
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
        <FormLabelTip :label="t('forms.duet.inputType')" :tip="t('forms.duet.inputTypeTip')" />
      </template>
      <NRadioGroup :value="inputType" @update:value="(v) => patch('input_type', v)">
        <NRadioButton value="auto">{{ t('forms.duet.inputAuto') }}</NRadioButton>
        <NRadioButton value="audio">{{ t('forms.duet.inputAudio') }}</NRadioButton>
        <NRadioButton value="midi">{{ t('forms.duet.inputMidi') }}</NRadioButton>
      </NRadioGroup>
    </NFormItem>
    <NFormItem :label="t('forms.duet.readableOptions')">
      <NSpace :size="16" wrap>
        <span class="smh-switch-item">
          <FormLabelTip :label="t('forms.duet.autoKeys')" :tip="t('forms.duet.autoKeysTip')" />
          <NSwitch :value="Boolean(config.auto_keys ?? true)" @update:value="(v) => patch('auto_keys', v)" />
        </span>
        <span class="smh-switch-item">
          <FormLabelTip :label="t('forms.duet.autoSpelling')" :tip="t('forms.duet.autoSpellingTip')" />
          <NSwitch :value="Boolean(config.auto_spelling ?? true)" @update:value="(v) => patch('auto_spelling', v)" />
        </span>
        <span class="smh-switch-item">
          <FormLabelTip :label="t('forms.duet.autoRuns')" :tip="t('forms.duet.autoRunsTip')" />
          <NSwitch :value="Boolean(config.auto_runs ?? true)" @update:value="(v) => patch('auto_runs', v)" />
        </span>
        <span class="smh-switch-item">
          <FormLabelTip :label="t('forms.duet.autoGliss')" :tip="t('forms.duet.autoGlissTip')" />
          <NSwitch :value="Boolean(config.auto_gliss ?? true)" @update:value="(v) => patch('auto_gliss', v)" />
        </span>
      </NSpace>
    </NFormItem>
    <NFormItem>
      <template #label>
        <FormLabelTip :label="t('forms.duet.keySwitch')" :tip="t('forms.duet.keySwitchTip')" />
      </template>
      <NInputNumber :value="Number(config.key_switch ?? 6)" :min="0" :max="50" @update:value="(v) => patch('key_switch', v)" />
    </NFormItem>
    <NFormItem>
      <template #label>
        <FormLabelTip :label="t('forms.duet.renderPdf')" :tip="t('forms.duet.renderPdfTip')" />
      </template>
      <NSwitch :value="Boolean(config.render_pdf ?? true)" @update:value="(v) => patch('render_pdf', v)" />
    </NFormItem>
  </NForm>
</template>

<style scoped>
.smh-switch-item {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}
</style>
