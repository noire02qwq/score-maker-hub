<script setup lang="ts">
import { NForm, NFormItem, NInputNumber, NRadioButton, NRadioGroup, NSpace, NSwitch } from 'naive-ui'
import { computed } from 'vue'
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

const device = computed(() => String(props.config.device || 'auto'))
const inputType = computed(() => String(props.config.input_type || 'auto'))
</script>

<template>
  <NForm label-placement="left" :label-width="130" :disabled="disabled">
    <NFormItem>
      <template #label>
        <FormLabelTip label="计算设备" tip="自动模式下优先使用可用 GPU（CUDA），否则回退 CPU。" />
      </template>
      <NRadioGroup :value="device" @update:value="(v) => patch('device', v)">
        <NRadioButton value="auto">自动</NRadioButton>
        <NRadioButton value="cpu">CPU</NRadioButton>
        <NRadioButton value="gpu" :disabled="!cudaAvailable">GPU</NRadioButton>
      </NRadioGroup>
    </NFormItem>
    <NFormItem>
      <template #label>
        <FormLabelTip label="输入类型" tip="自动识别会按文件扩展名判断：.mid/.midi 直接转谱，音频会先经 Transkun v2 转写为演奏 MIDI。" />
      </template>
      <NRadioGroup :value="inputType" @update:value="(v) => patch('input_type', v)">
        <NRadioButton value="auto">自动识别</NRadioButton>
        <NRadioButton value="audio">钢琴音频</NRadioButton>
        <NRadioButton value="midi">演奏 MIDI</NRadioButton>
      </NRadioGroup>
    </NFormItem>
    <NFormItem label="可读制谱选项">
      <NSpace :size="16" wrap>
        <span class="smh-switch-item">
          <FormLabelTip label="自动调号" tip="根据全曲与分段和声自动识别主调及局部转调，减少临时升降号。" />
          <NSwitch :value="Boolean(config.auto_keys ?? true)" @update:value="(v) => patch('auto_keys', v)" />
        </span>
        <span class="smh-switch-item">
          <FormLabelTip label="智能等音拼写" tip="根据调性与和弦走向选择更易读的升降号拼写（如 C# 与 Db）。" />
          <NSwitch :value="Boolean(config.auto_spelling ?? true)" @update:value="(v) => patch('auto_spelling', v)" />
        </span>
        <span class="smh-switch-item">
          <FormLabelTip label="快速音群优化" tip="将华彩或快速跑动音符整理为连音/小音符等可读记谱形式。" />
          <NSwitch :value="Boolean(config.auto_runs ?? true)" @update:value="(v) => patch('auto_runs', v)" />
        </span>
        <span class="smh-switch-item">
          <FormLabelTip label="滑音记号" tip="将连续半音/音阶刮奏识别并标注为滑音（glissando）记号。" />
          <NSwitch :value="Boolean(config.auto_gliss ?? true)" @update:value="(v) => patch('auto_gliss', v)" />
        </span>
      </NSpace>
    </NFormItem>
    <NFormItem>
      <template #label>
        <FormLabelTip label="转调惩罚" tip="控制中途更换调号的门槛（默认 6）。数值越高越倾向保持原调号、减少频繁转调；数值越低越敏感，适合频繁转调的爵士或复杂曲目。" />
      </template>
      <NInputNumber :value="Number(config.key_switch ?? 6)" :min="0" :max="50" @update:value="(v) => patch('key_switch', v)" />
    </NFormItem>
    <NFormItem>
      <template #label>
        <FormLabelTip label="附加渲染 PDF" tip="在生成 MusicXML 后尝试调用 MuseScore 4 渲染排版后的 PDF 乐谱。" />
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
