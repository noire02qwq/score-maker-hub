<script setup lang="ts">
import {
  CloudDownloadOutline,
  OpenOutline,
  RefreshOutline,
  SaveOutline,
  TrashOutline,
} from '@vicons/ionicons5'
import {
  NAlert,
  NButton,
  NCard,
  NDataTable,
  NGrid,
  NGi,
  NIcon,
  NInput,
  NProgress,
  NRadioButton,
  NRadioGroup,
  NSelect,
  NSpace,
  NTag,
  useMessage,
  type DataTableColumns,
} from 'naive-ui'
import { h, onBeforeUnmount, onMounted, ref } from 'vue'
import type { WeightStatus } from '../api/client'
import DirectoryPickerInput from '../components/common/DirectoryPickerInput.vue'
import AppPageHeader from '../components/layout/AppPageHeader.vue'
import { useSettingsStore } from '../stores/settings'
import { useThemeStore, type ThemeMode } from '../stores/theme'

const message = useMessage()
const themeStore = useThemeStore()
const settingsStore = useSettingsStore()

const tokenInput = ref('')
const endpointInput = ref('https://hf-mirror.com')
const outputDirInput = ref('/data/outputs')
const downloadSource = ref<'hf-mirror' | 'hf'>('hf-mirror')
const savingHf = ref(false)
const savingPath = ref(false)
const batchDownloading = ref(false)

const endpointOptions = [
  { label: '国内镜像 (https://hf-mirror.com)', value: 'https://hf-mirror.com' },
  { label: 'Hugging Face 官方 (https://huggingface.co)', value: 'https://huggingface.co' },
]

function formatBytes(bytes: number): string {
  if (!bytes) return '0 MB'
  if (bytes >= 1024 * 1024 * 1024) return `${(bytes / 1024 / 1024 / 1024).toFixed(2)} GB`
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`
}

async function handleThemeChange(next: ThemeMode) {
  themeStore.setMode(next)
  try {
    await settingsStore.saveSettings({ theme: next })
  } catch {
    // 本地主题已切换，后端离线时忽略持久化报错
  }
}

async function handleSaveHf() {
  savingHf.value = true
  try {
    await settingsStore.saveSettings({
      hf_token: tokenInput.value.trim() || undefined,
      hf_endpoint: endpointInput.value,
    })
    tokenInput.value = ''
    message.success('Hugging Face 设置已保存')
  } catch (e) {
    message.error(e instanceof Error ? e.message : '保存失败')
  } finally {
    savingHf.value = false
  }
}

async function handleClearHf() {
  savingHf.value = true
  try {
    await settingsStore.clearHfToken()
    message.success('已清除 HF Token')
  } catch (e) {
    message.error(e instanceof Error ? e.message : '清除失败')
  } finally {
    savingHf.value = false
  }
}

async function handleSaveOutputDir() {
  savingPath.value = true
  try {
    await settingsStore.saveSettings({ default_output_dir: outputDirInput.value.trim() })
    message.success('默认输出路径已保存')
  } catch (e) {
    message.error(e instanceof Error ? e.message : '保存失败')
  } finally {
    savingPath.value = false
  }
}

async function handleProbeCuda() {
  try {
    const res = await settingsStore.probeCuda()
    if (res.available) {
      message.success('CUDA 联合校验通过，GPU 模型已解锁')
    } else {
      message.warning(res.reason || '当前环境未通过 CUDA 联合校验')
    }
  } catch (e) {
    message.error(e instanceof Error ? e.message : 'CUDA 检测失败')
  }
}

async function handleDownloadOne(row: WeightStatus) {
  try {
    await settingsStore.downloadWeight(row.id, downloadSource.value)
    message.info(`已开始下载 ${row.display_name}`)
  } catch (e) {
    message.error(e instanceof Error ? e.message : '启动下载失败')
  }
}

async function handleCancelOne(row: WeightStatus) {
  try {
    await settingsStore.cancelWeight(row.id)
    message.info(`已取消下载 ${row.display_name}`)
  } catch (e) {
    message.error(e instanceof Error ? e.message : '取消失败')
  }
}

async function handleDownloadAll() {
  batchDownloading.value = true
  try {
    const res = await settingsStore.downloadAllWeights(downloadSource.value)
    if (res.started.length > 0) {
      message.success(`已启动 ${res.started.length} 个模型权重下载`)
    } else {
      message.info('没有需要新启动的权重下载任务')
    }
  } catch (e) {
    message.error(e instanceof Error ? e.message : '批量下载失败')
  } finally {
    batchDownloading.value = false
  }
}

function jumpTo(id: string) {
  document.getElementById(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

const columns: DataTableColumns<WeightStatus> = [
  {
    title: '权重名称',
    key: 'display_name',
    minWidth: 210,
    render: (row) =>
      h('div', [
        h('div', { style: 'font-weight: 600' }, row.display_name),
        h('div', { class: 'smh-mono', style: 'font-size: 11px; color: var(--smh-text-muted)' }, row.license),
      ]),
  },
  {
    title: '状态与进度',
    key: 'status',
    minWidth: 200,
    render: (row) => {
      if (row.status === 'downloading') {
        const expected = row.expected_bytes || row.estimated_mb * 1024 * 1024
        const downloaded = row.downloaded_bytes ?? 0
        const pct =
          row.percent && row.percent > 0
            ? row.percent
            : expected > 0 && downloaded > 0
              ? Math.min(99, Math.max(1, Math.round((downloaded / expected) * 100)))
              : 0
        return h('div', { style: 'width: 100%' }, [
          h(NProgress, {
            type: 'line',
            percentage: pct,
            processing: true,
            height: 10,
          }),
          h(
            'div',
            { class: 'smh-mono', style: 'font-size: 11px; color: var(--smh-text-muted); margin-top: 2px' },
            `${formatBytes(downloaded)} / ${formatBytes(expected)}`,
          ),
        ])
      }
      if (row.status === 'ready') {
        return h(NSpace, { size: 6, align: 'center' }, () => [
          h(NTag, { type: 'success', size: 'small' }, { default: () => '已就绪' }),
          h('span', { class: 'smh-mono', style: 'font-size: 12px' }, formatBytes(row.total_bytes)),
        ])
      }
      if (row.status === 'builtin') {
        return h(NTag, { type: 'info', size: 'small' }, { default: () => '随包内置' })
      }
      if (row.status === 'error') {
        return h(NSpace, { size: 4, vertical: true }, () => [
          h(NTag, { type: 'error', size: 'small' }, { default: () => '下载失败' }),
          h(
            'span',
            { style: 'font-size: 11px; color: var(--smh-text-muted); white-space: normal; word-break: break-word' },
            row.download_error || '请重试',
          ),
          row.gate_page_url
            ? h(
                NButton,
                {
                  tag: 'a',
                  href: row.gate_page_url,
                  target: '_blank',
                  size: 'tiny',
                  quaternary: true,
                  type: 'primary',
                  style: 'align-self: flex-start; padding: 0',
                },
                { default: () => '前往同意许可' },
              )
            : null,
        ])
      }
      return h(NSpace, { size: 6, align: 'center' }, () => [
        h(NTag, { type: 'warning', size: 'small' }, { default: () => '未下载' }),
        h('span', { class: 'smh-mono', style: 'font-size: 12px' }, `约 ${row.estimated_mb} MB`),
      ])
    },
  },
  {
    title: '本地路径',
    key: 'local_path',
    ellipsis: { tooltip: true },
    render: (row) => h('span', { class: 'smh-mono', style: 'font-size: 12px' }, row.local_path),
  },
  {
    title: '操作',
    key: 'actions',
    width: 150,
    render: (row) => {
      if (row.status === 'builtin' || row.status === 'ready') {
        return h('span', { style: 'font-size: 12px; color: var(--smh-text-muted)' }, '—')
      }
      if (row.status === 'downloading') {
        return h(
          NButton,
          { size: 'small', type: 'warning', secondary: true, onClick: () => handleCancelOne(row) },
          { default: () => '取消' },
        )
      }
      if (row.requires_hf_token && !settingsStore.hfTokenConfigured) {
        return h(
          NButton,
          { size: 'small', quaternary: true, type: 'primary', onClick: () => jumpTo('hf-token') },
          { default: () => '先配 HF Token' },
        )
      }
      return h(
        NButton,
        { size: 'small', type: 'primary', secondary: true, onClick: () => handleDownloadOne(row) },
        { default: () => (row.status === 'error' ? '重试下载' : '下载') },
      )
    },
  },
]

onMounted(async () => {
  await settingsStore.loadAll()
  if (settingsStore.settings) {
    endpointInput.value = settingsStore.settings.hf_endpoint || 'https://hf-mirror.com'
    outputDirInput.value = settingsStore.settings.default_output_dir || '/data/outputs'
  }
})

onBeforeUnmount(() => {
  settingsStore.stopWeightPolling()
})
</script>

<template>
  <div class="smh-page-shell">
    <AppPageHeader title="系统设置" />
    <div class="smh-settings-scroll">
      <NSpace vertical :size="16">
    <NCard id="theme" title="外观主题">
      <NSpace vertical :size="12">
        <NRadioGroup :value="themeStore.mode" @update:value="handleThemeChange">
          <NRadioButton value="nord-stage">Nord Stage 4（浅色 · 红白灰）</NRadioButton>
          <NRadioButton value="yamaha-montage">Yamaha Montage M8x（深色 · 黑蓝白）</NRadioButton>
          <NRadioButton value="system">跟随系统</NRadioButton>
        </NRadioGroup>
        <NSpace :size="16" align="center">
          <span class="smh-swatch-group">
            <span class="smh-swatch" style="background: #c8102e" />
            <span class="smh-swatch" style="background: #d9dce2; border: 1px solid #9ea4b0" />
            <span class="smh-swatch" style="background: #4b505c" />
            <span class="smh-mono" style="font-size: 12px; color: var(--smh-text-muted)">nord-stage</span>
          </span>
          <span class="smh-swatch-group">
            <span class="smh-swatch" style="background: #0b0d11; border: 1px solid #263042" />
            <span class="smh-swatch" style="background: #2998ff" />
            <span class="smh-swatch" style="background: #f4f7fb; border: 1px solid #d8d8dc" />
            <span class="smh-mono" style="font-size: 12px; color: var(--smh-text-muted)">yamaha-montage</span>
          </span>
        </NSpace>
      </NSpace>
    </NCard>

    <NCard id="hf-token" title="Hugging Face Token 与镜像源">
      <template #header-extra>
        <NTag :type="settingsStore.hfTokenConfigured ? 'success' : 'warning'" size="small">
          {{
            settingsStore.hfTokenConfigured
              ? `已配置 (${settingsStore.settings?.hf_token_masked})`
              : '未配置 · MuScriptor 已锁定'
          }}
        </NTag>
      </template>
      <NSpace vertical :size="12">
        <div class="heti smh-prose">
          <p>
            MuScriptor 权重为 Gated CC BY-NC 4.0，必须先在 Hugging Face 同意许可并配置只读 Token 才能选中与下载。
          </p>
        </div>
        <NGrid :cols="2" :x-gap="12" :y-gap="12" responsive="screen" item-responsive>
          <NGi span="2 m:1">
            <NInput
              v-model:value="tokenInput"
              type="password"
              show-password-on="click"
              placeholder="输入新的 hf_... Token（留空则保留现有）"
            />
          </NGi>
          <NGi span="2 m:1">
            <NSelect v-model:value="endpointInput" :options="endpointOptions" />
          </NGi>
        </NGrid>
        <NSpace :size="10" wrap>
          <NButton type="primary" :loading="savingHf" @click="handleSaveHf">
            <template #icon><NIcon><SaveOutline /></NIcon></template>
            保存 Token 与镜像源
          </NButton>
          <NButton
            v-if="settingsStore.hfTokenConfigured"
            type="error"
            secondary
            :loading="savingHf"
            @click="handleClearHf"
          >
            <template #icon><NIcon><TrashOutline /></NIcon></template>
            清除 Token
          </NButton>
          <NButton
            tag="a"
            href="https://huggingface.co/settings/tokens"
            target="_blank"
            quaternary
            type="primary"
          >
            <template #icon><NIcon><OpenOutline /></NIcon></template>
            前往获取 HF Token
          </NButton>
          <NButton
            tag="a"
            href="https://huggingface.co/MuScriptor/muscriptor-small"
            target="_blank"
            quaternary
            type="primary"
          >
            <template #icon><NIcon><OpenOutline /></NIcon></template>
            同意 Small 许可
          </NButton>
          <NButton
            tag="a"
            href="https://huggingface.co/MuScriptor/muscriptor-medium"
            target="_blank"
            quaternary
            type="primary"
          >
            <template #icon><NIcon><OpenOutline /></NIcon></template>
            同意 Medium 许可
          </NButton>
          <NButton
            tag="a"
            href="https://huggingface.co/MuScriptor/muscriptor-large"
            target="_blank"
            quaternary
            type="primary"
          >
            <template #icon><NIcon><OpenOutline /></NIcon></template>
            同意 Large 许可
          </NButton>
        </NSpace>
      </NSpace>
    </NCard>

    <NCard id="output-path" title="默认输出路径">
      <template #header-extra>
        <NTag :type="settingsStore.settings?.output_dir_writable ? 'success' : 'warning'" size="small">
          {{ settingsStore.settings?.output_dir_writable ? '目录可写' : '待检测 / 不可写' }}
        </NTag>
      </template>
      <NSpace vertical :size="10">
        <NSpace :size="10" style="width: 100%" :wrap="false" align="center">
          <div style="flex: 1; max-width: 560px">
            <DirectoryPickerInput
              v-model="outputDirInput"
              placeholder="/data/outputs"
            />
          </div>
          <NButton type="primary" :loading="savingPath" @click="handleSaveOutputDir">
            <template #icon><NIcon><SaveOutline /></NIcon></template>
            保存路径
          </NButton>
        </NSpace>
        <div class="heti smh-prose" style="font-size: 13px">
          <p>
            Docker 宿主机挂载根：<code>{{ settingsStore.settings?.host_output_root || './data/outputs' }}</code>
            （如需更换磁盘位置，请修改 <code>.env</code> 中的 <code>HOST_OUTPUT_ROOT</code> 并重启容器）。
          </p>
        </div>
      </NSpace>
    </NCard>

    <NCard id="cuda" title="本机 CUDA 联合检测">
      <template #header-extra>
        <NSpace :size="8" align="center">
          <NTag :type="settingsStore.cudaAvailable ? 'success' : 'warning'" size="small">
            {{ settingsStore.cudaAvailable ? 'CUDA 可用' : 'CUDA 未就绪' }}
          </NTag>
          <NButton size="small" :loading="settingsStore.probingCuda" @click="handleProbeCuda">
            <template #icon><NIcon><RefreshOutline /></NIcon></template>
            立即检测 CUDA
          </NButton>
        </NSpace>
      </template>
      <NSpace vertical :size="12">
        <NGrid :cols="2" :x-gap="12" :y-gap="12" responsive="screen" item-responsive>
          <NGi span="2 m:1">
            <NCard size="small" title="宿主机 GPU（nvidia-smi）">
              <template v-if="settingsStore.cuda?.host?.available">
                <div class="smh-mono" style="font-size: 13px">
                  {{ settingsStore.cuda.host.name }}
                </div>
                <div class="smh-mono" style="font-size: 12px; color: var(--smh-text-muted); margin-top: 4px">
                  显存 {{ settingsStore.cuda.host.memory_mib }} MiB · 驱动 {{ settingsStore.cuda.host.driver }} · CUDA
                  {{ settingsStore.cuda.host.cuda || '—' }}
                </div>
              </template>
              <template v-else>
                <span style="font-size: 13px; color: var(--smh-text-muted)">
                  {{ settingsStore.cuda?.host?.reason || '未检测到 NVIDIA 驱动' }}
                </span>
              </template>
            </NCard>
          </NGi>
          <NGi span="2 m:1">
            <NCard size="small" title="运行时 PyTorch CUDA">
              <template v-if="settingsStore.cuda?.torch?.available">
                <div class="smh-mono" style="font-size: 13px">
                  PyTorch CUDA {{ settingsStore.cuda.torch.version }}
                </div>
                <div class="smh-mono" style="font-size: 12px; color: var(--smh-text-muted); margin-top: 4px">
                  构建版本 {{ settingsStore.cuda.torch.build || '—' }}
                </div>
              </template>
              <template v-else>
                <span style="font-size: 13px; color: var(--smh-text-muted)">
                  {{ settingsStore.cuda?.torch?.reason || 'Python 运行时尚未连接' }}
                </span>
              </template>
            </NCard>
          </NGi>
        </NGrid>

        <NAlert v-if="!settingsStore.cudaAvailable && settingsStore.cuda?.reason" type="warning" :bordered="false">
          {{ settingsStore.cuda.reason }}（受限模型：<code>muscriptor-large</code>、<code>aria-amt</code> GPU 模式）
        </NAlert>

        <NSpace :size="10" wrap>
          <NButton
            tag="a"
            :href="settingsStore.downloadLinks.nvidia_driver || 'https://www.nvidia.cn/drivers/lookup/'"
            target="_blank"
            quaternary
            type="primary"
          >
            <template #icon><NIcon><OpenOutline /></NIcon></template>
            下载 NVIDIA 驱动
          </NButton>
          <NButton
            tag="a"
            :href="settingsStore.downloadLinks.cuda_toolkit || 'https://developer.nvidia.com/cuda-downloads'"
            target="_blank"
            quaternary
            type="primary"
          >
            <template #icon><NIcon><OpenOutline /></NIcon></template>
            下载 CUDA Toolkit
          </NButton>
          <NButton
            tag="a"
            :href="
              settingsStore.downloadLinks.container_toolkit ||
              'https://docs.nvidia.com/datacenter/cloud-native/container-toolkit/latest/install-guide.html'
            "
            target="_blank"
            quaternary
            type="primary"
          >
            <template #icon><NIcon><OpenOutline /></NIcon></template>
            NVIDIA Container Toolkit 指南
          </NButton>
        </NSpace>
      </NSpace>
    </NCard>

    <NCard id="weights" title="模型权重下载管理">
      <template #header-extra>
        <NSpace :size="8" align="center">
          <NRadioGroup v-model:value="downloadSource" size="small">
            <NRadioButton value="hf-mirror">国内镜像 (ModelScope / hf-mirror)</NRadioButton>
            <NRadioButton value="hf">官方源</NRadioButton>
          </NRadioGroup>
          <NButton size="small" @click="settingsStore.refreshWeights()">
            <template #icon><NIcon><RefreshOutline /></NIcon></template>
            刷新
          </NButton>
          <NButton
            size="small"
            type="primary"
            :loading="batchDownloading"
            @click="handleDownloadAll"
          >
            <template #icon><NIcon><CloudDownloadOutline /></NIcon></template>
            一键下载全部可用权重
          </NButton>
        </NSpace>
      </template>
      <div class="heti smh-prose" style="margin-bottom: 12px">
        <p>
          模型本体统一存放在 <code>{{ settingsStore.modelsDir || 'data/models' }}</code>（已忽略出 Git 仓库）。本机开发时也可运行
          <code>scripts\services.ps1 weights all</code> 一键拉齐。
        </p>
      </div>
      <NDataTable :columns="columns" :data="settingsStore.weights" :bordered="false" size="small" />
    </NCard>
      </NSpace>
    </div>
  </div>
</template>

<style scoped>
.smh-page-shell {
  height: 100%;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.smh-settings-scroll {
  flex: 1 1 0;
  min-height: 0;
  overflow-y: auto;
  padding: 18px 22px;
}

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
