<script setup lang="ts">
import { NCheckbox, NCheckboxGroup, NForm, NFormItem, NRadioButton, NRadioGroup, NSpace, NSwitch, NTag } from 'naive-ui'
import { computed } from 'vue'
import type { InstrumentGroup } from '../../api/client'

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
  <NForm label-placement="left" :label-width="120" :disabled="disabled">
    <NFormItem label="模型规格">
      <NRadioGroup :value="modelSize" @update:value="(v) => patch('model_size', v)">
        <NRadioButton value="small">Small (~100M)</NRadioButton>
        <NRadioButton value="medium">Medium (~300M)</NRadioButton>
        <NRadioButton value="large" :disabled="!cudaAvailable">
          Large (~1.3B · GPU)
        </NRadioButton>
      </NRadioGroup>
    </NFormItem>

    <NFormItem label="计算设备">
      <NSpace align="center">
        <NRadioGroup :value="device" @update:value="(v) => patch('device', v)">
          <NRadioButton value="auto">自动</NRadioButton>
          <NRadioButton value="cpu">CPU</NRadioButton>
          <NRadioButton value="gpu" :disabled="!cudaAvailable">GPU (CUDA)</NRadioButton>
        </NRadioGroup>
        <NTag v-if="!cudaAvailable" size="small" type="warning">
          CUDA 未就绪，large 与 GPU 已锁定
        </NTag>
      </NSpace>
    </NFormItem>

    <NFormItem label="节拍检测">
      <NRadioGroup :value="detectTempo" @update:value="(v) => patch('detect_tempo', v)">
        <NRadioButton value="best-effort">自动（失败降级）</NRadioButton>
        <NRadioButton value="true">强制检测</NRadioButton>
        <NRadioButton value="false">关闭</NRadioButton>
      </NRadioGroup>
    </NFormItem>

    <NFormItem label="渲染乐谱 PDF">
      <NSwitch :value="renderPdf" @update:value="(v) => patch('render_pdf', v)" />
    </NFormItem>

    <NFormItem label="乐器约束">
      <NSpace vertical :size="8" style="width: 100%">
        <div style="font-size: 12px; color: var(--smh-text-muted)">
          留空则全自动识别所有乐器；勾选特定乐器可提高分轨稳定性。
        </div>
        <NCheckboxGroup :value="instruments" @update:value="(v) => patch('instruments', v)">
          <NSpace vertical :size="6">
            <div v-for="g in instrumentGroups" :key="g.name">
              <span style="font-size: 12px; font-weight: 600; margin-right: 10px">{{ g.name }}：</span>
              <NCheckbox
                v-for="item in g.items"
                :key="item.id"
                :value="item.id"
                :label="item.label"
                style="margin-right: 10px"
              />
            </div>
          </NSpace>
        </NCheckboxGroup>
      </NSpace>
    </NFormItem>
  </NForm>
</template>
