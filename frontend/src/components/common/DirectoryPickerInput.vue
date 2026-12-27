<script setup lang="ts">
import { FolderOpenOutline } from '@vicons/ionicons5'
import { NButton, NIcon, NInput } from 'naive-ui'
import { ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { selectNativeDirectory } from '../../api/client'
import DirectoryPickerModal from './DirectoryPickerModal.vue'

const { t } = useI18n()

const props = withDefaults(
  defineProps<{
    modelValue: string
    placeholder?: string
    disabled?: boolean
  }>(),
  {
    placeholder: '/data/outputs',
    disabled: false,
  },
)

const emit = defineEmits<{
  (e: 'update:modelValue', value: string): void
  (e: 'picked', value: string): void
}>()

const modalOpen = ref(false)

async function handleBrowse() {
  if (props.disabled) return
  const nativePath = await selectNativeDirectory(props.modelValue || undefined)
  if (nativePath) {
    emit('update:modelValue', nativePath)
    emit('picked', nativePath)
    return
  }
  modalOpen.value = true
}

function handleModalSelect(path: string) {
  emit('update:modelValue', path)
  emit('picked', path)
}
</script>

<template>
  <div class="smh-dir-picker">
    <NInput
      :value="modelValue"
      :placeholder="placeholder"
      :disabled="disabled"
      class="smh-mono"
      @update:value="(v) => emit('update:modelValue', v)"
    />
    <NButton secondary type="primary" :disabled="disabled" @click="handleBrowse">
      <template #icon><NIcon><FolderOpenOutline /></NIcon></template>
      {{ t('dirPicker.browse') }}
    </NButton>
    <DirectoryPickerModal
      v-model:show="modalOpen"
      :initial-path="modelValue"
      @select="handleModalSelect"
    />
  </div>
</template>

<style scoped>
.smh-dir-picker {
  display: flex;
  align-items: center;
  gap: 8px;
  width: 100%;
}
</style>
