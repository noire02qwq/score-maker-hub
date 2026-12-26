<script setup lang="ts">
import { NCard, NDataTable, NRadioButton, NRadioGroup, NSpace, NTag, type DataTableColumns } from 'naive-ui'
import { h, onMounted, ref } from 'vue'
import { fetchModelWeights, type WeightStatus } from '../api/client'
import { useThemeStore, type ThemeMode } from '../stores/theme'

const themeStore = useThemeStore()
const weights = ref<WeightStatus[]>([])

const columns: DataTableColumns<WeightStatus> = [
  { title: '权重名称', key: 'display_name' },
  {
    title: '状态',
    key: 'status',
    width: 110,
    render: (row) => {
      const type = row.status === 'ready' ? 'success' : row.status === 'builtin' ? 'info' : 'warning'
      const label = row.status === 'ready' ? '已就绪' : row.status === 'builtin' ? '随包内置' : '未下载'
      return h(NTag, { type, size: 'small' }, { default: () => label })
    },
  },
  {
    title: '预估体积',
    key: 'estimated_mb',
    width: 110,
    render: (row) => h('span', { class: 'smh-mono' }, `${row.estimated_mb} MB`),
  },
  { title: '许可', key: 'license', width: 140 },
  {
    title: '本地路径',
    key: 'local_path',
    ellipsis: { tooltip: true },
    render: (row) => h('span', { class: 'smh-mono' }, row.local_path),
  },
]

onMounted(async () => {
  try {
    const resp = await fetchModelWeights()
    weights.value = resp.weights
  } catch {
    weights.value = []
  }
})
</script>

<template>
  <NSpace vertical :size="16">
    <NCard title="外观主题">
      <NSpace vertical :size="12">
        <NRadioGroup
          :value="themeStore.mode"
          @update:value="(v: ThemeMode) => themeStore.setMode(v)"
        >
          <NRadioButton value="nord-stage">Nord Stage 4（浅色 · 红白灰）</NRadioButton>
          <NRadioButton value="yamaha-montage">Yamaha Montage M8x（深色 · 黑蓝白）</NRadioButton>
          <NRadioButton value="system">跟随系统</NRadioButton>
        </NRadioGroup>
        <NSpace :size="16" align="center">
          <span class="smh-swatch-group">
            <span class="smh-swatch" style="background: #c8102e" />
            <span class="smh-swatch" style="background: #ffffff; border: 1px solid #d8d8dc" />
            <span class="smh-swatch" style="background: #52525b" />
            <span style="font-size: 12px; color: var(--smh-text-muted)">nord-stage</span>
          </span>
          <span class="smh-swatch-group">
            <span class="smh-swatch" style="background: #0b0d11; border: 1px solid #263042" />
            <span class="smh-swatch" style="background: #2998ff" />
            <span class="smh-swatch" style="background: #f4f7fb; border: 1px solid #d8d8dc" />
            <span style="font-size: 12px; color: var(--smh-text-muted)">yamaha-montage</span>
          </span>
        </NSpace>
      </NSpace>
    </NCard>

    <NCard title="模型权重下载管理（M1 接入在线下载与进度）">
      <div class="heti smh-prose" style="margin-bottom: 12px">
        <p>
          模型本体统一存放在 <code>data/models/</code>（已忽略出 Git 仓库）。本机开发时也可运行
          <code>scripts\services.ps1 weights all</code> 一键拉齐。
        </p>
      </div>
      <NDataTable :columns="columns" :data="weights" :bordered="false" size="small" />
    </NCard>

    <NCard title="Hugging Face Token 与本机 CUDA 检测">
      <div class="heti smh-prose">
        <p>
          M1 阶段将接入 <code>HF_TOKEN</code> 密文保存、默认输出路径配置、以及
          <code>nvidia-smi</code> + PyTorch 联合 CUDA 检测与官方下载链接。
        </p>
      </div>
    </NCard>
  </NSpace>
</template>

<style scoped>
.smh-swatch-group {
  display: inline-flex;
  align-items: center;
  gap: 6px;
}

.smh-swatch {
  width: 14px;
  height: 14px;
  border-radius: 50%;
  display: inline-block;
}
</style>
