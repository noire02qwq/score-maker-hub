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
  NSpin,
  NTag,
  useMessage,
  type DataTableColumns,
} from 'naive-ui'
import { computed, h, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRoute } from 'vue-router'
import {
  isWailsDesktop,
  openInFileManager,
  runDesktopDiagnostics,
  runDesktopRepair,
  type DiagnosticsReport,
  type WeightStatus,
} from '../api/client'
import DirectoryPickerInput from '../components/common/DirectoryPickerInput.vue'
import AppPageHeader from '../components/layout/AppPageHeader.vue'
import { setAppLocale, type LocaleCode } from '../i18n'
import { useSettingsStore } from '../stores/settings'
import { useThemeStore, type ThemeMode } from '../stores/theme'

const { t, tm, locale } = useI18n()
const isZh = computed(() => locale.value === 'zh-CN')
const message = useMessage()
const route = useRoute()
const themeStore = useThemeStore()
const settingsStore = useSettingsStore()

const tokenInput = ref('')
const endpointInput = ref('https://hf-mirror.com')
const outputDirInput = ref('/data/outputs')
const downloadSource = ref<'hf-mirror' | 'hf'>('hf-mirror')
const savingHf = ref(false)
const savingPath = ref(false)
const batchDownloading = ref(false)
const wailsDesktop = isWailsDesktop()
const diagnostics = ref<DiagnosticsReport | null>(null)
const repairingDesktop = ref(false)
const torchBackendChoice = ref<'auto' | 'cpu' | 'cu126'>('auto')
const repairMirrorChoice = ref<'cn' | 'global'>('cn')

async function handleRunDiagnostics() {
  if (!wailsDesktop) return
  diagnostics.value = await runDesktopDiagnostics()
}

async function handleRunRepair() {
  repairingDesktop.value = true
  try {
    const res = await runDesktopRepair(torchBackendChoice.value, repairMirrorChoice.value)
    if (res?.ok) {
      message.success(t('settings.desktopRepairOk'))
    } else {
      message.error(res?.error || t('settings.desktopRepairFail'))
    }
    await handleRunDiagnostics()
  } catch (e) {
    message.error(e instanceof Error ? e.message : t('settings.desktopRepairFail'))
  } finally {
    repairingDesktop.value = false
  }
}

async function handleOpenDataDir() {
  const dir = diagnostics.value?.data_root || settingsStore.settings?.default_output_dir || ''
  if (dir) await openInFileManager(dir)
}

const endpointOptions = computed(() => [
  { label: t('settings.endpointMirror'), value: 'https://hf-mirror.com' },
  { label: t('settings.endpointOfficial'), value: 'https://huggingface.co' },
])

const guideS1Items = computed(() => tm('guide.s1Items') as string[])
const guideS3Items = computed(() => tm('guide.s3Items') as string[])
const guideS4Items = computed(() => tm('guide.s4Items') as string[])
const guideTableHeaders = computed(() => tm('guide.tableHeaders') as string[])
const guideTableRows = computed(() => tm('guide.tableRows') as string[][])

function formatBytes(bytes: number): string {
  if (!bytes) return '0 MB'
  if (bytes >= 1024 * 1024 * 1024) return `${(bytes / 1024 / 1024 / 1024).toFixed(2)} GB`
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`
}

async function handleLocaleChange(next: string) {
  const code = setAppLocale(next) as LocaleCode
  message.success(t('settings.toastLocaleSaved'))
  try {
    await settingsStore.saveSettings({ locale: code })
  } catch {
    // 本地语言已切换，后端离线时忽略持久化报错
  }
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
    message.success(t('settings.toastHfSaved'))
  } catch (e) {
    message.error(e instanceof Error ? e.message : t('settings.toastSaveFailed'))
  } finally {
    savingHf.value = false
  }
}

async function handleClearHf() {
  savingHf.value = true
  try {
    await settingsStore.clearHfToken()
    message.success(t('settings.toastHfCleared'))
  } catch (e) {
    message.error(e instanceof Error ? e.message : t('settings.toastClearFailed'))
  } finally {
    savingHf.value = false
  }
}

async function handleSaveOutputDir() {
  savingPath.value = true
  try {
    await settingsStore.saveSettings({ default_output_dir: outputDirInput.value.trim() })
    message.success(t('settings.toastPathSaved'))
  } catch (e) {
    message.error(e instanceof Error ? e.message : t('settings.toastSaveFailed'))
  } finally {
    savingPath.value = false
  }
}

async function handleProbeCuda() {
  try {
    const res = await settingsStore.probeCuda()
    if (res.available) {
      message.success(t('settings.toastCudaOk'))
    } else {
      message.warning(res.reason || t('settings.toastCudaFail'))
    }
  } catch (e) {
    message.error(e instanceof Error ? e.message : t('settings.toastCudaError'))
  }
}

async function handleDownloadOne(row: WeightStatus) {
  try {
    await settingsStore.downloadWeight(row.id, downloadSource.value)
    message.info(t('settings.toastDlStarted', { name: row.display_name }))
  } catch (e) {
    message.error(e instanceof Error ? e.message : t('settings.toastDlStartFailed'))
  }
}

async function handleCancelOne(row: WeightStatus) {
  try {
    await settingsStore.cancelWeight(row.id)
    message.info(t('settings.toastDlCancelled', { name: row.display_name }))
  } catch (e) {
    message.error(e instanceof Error ? e.message : t('settings.toastDlCancelFailed'))
  }
}

async function handleDownloadAll() {
  batchDownloading.value = true
  try {
    const res = await settingsStore.downloadAllWeights(downloadSource.value)
    if (res.started.length > 0) {
      message.success(t('settings.toastDlAllStarted', { count: res.started.length }))
    } else {
      message.info(t('settings.toastDlAllNone'))
    }
  } catch (e) {
    message.error(e instanceof Error ? e.message : t('settings.toastDlAllFailed'))
  } finally {
    batchDownloading.value = false
  }
}

function jumpTo(id: string) {
  document.getElementById(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

async function scrollToHash(hash: string) {
  const id = (hash || '').replace(/^#/, '')
  if (!id) return
  await nextTick()
  document.getElementById(id)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
}

const columns = computed<DataTableColumns<WeightStatus>>(() => [
  {
    title: t('settings.colWeightName'),
    key: 'display_name',
    minWidth: 210,
    render: (row) =>
      h('div', [
        h('div', { style: 'font-weight: 600' }, row.display_name),
        h('div', { class: 'smh-mono', style: 'font-size: 11px; color: var(--smh-text-muted)' }, row.license),
      ]),
  },
  {
    title: t('settings.colStatus'),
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
          h(NTag, { type: 'success', size: 'small' }, { default: () => t('settings.weightReady') }),
          h('span', { class: 'smh-mono', style: 'font-size: 12px' }, formatBytes(row.total_bytes)),
        ])
      }
      if (row.status === 'builtin') {
        return h(NTag, { type: 'info', size: 'small' }, { default: () => t('settings.weightBuiltin') })
      }
      if (row.status === 'error') {
        return h(NSpace, { size: 4, vertical: true }, () => [
          h(NTag, { type: 'error', size: 'small' }, { default: () => t('settings.weightError') }),
          h(
            'span',
            { style: 'font-size: 11px; color: var(--smh-text-muted); white-space: normal; word-break: break-word' },
            row.download_error || t('settings.weightRetryHint'),
          ),
          row.requires_hf_token && row.gate_page_url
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
                { default: () => t('settings.weightAgreeLicense') },
              )
            : null,
        ])
      }
      return h(NSpace, { size: 6, align: 'center' }, () => [
        h(NTag, { type: 'warning', size: 'small' }, { default: () => t('settings.weightMissing') }),
        h('span', { class: 'smh-mono', style: 'font-size: 12px' }, t('settings.weightEstSize', { mb: row.estimated_mb })),
      ])
    },
  },
  {
    title: t('settings.colLocalPath'),
    key: 'local_path',
    ellipsis: { tooltip: true },
    render: (row) => h('span', { class: 'smh-mono', style: 'font-size: 12px' }, row.local_path),
  },
  {
    title: t('settings.colActions'),
    key: 'actions',
    width: 150,
    render: (row) => {
      if (row.status === 'builtin' || row.status === 'ready') {
        return h('span', { style: 'font-size: 12px; color: var(--smh-text-muted)' }, t('common.none'))
      }
      if (row.status === 'downloading') {
        return h(
          NButton,
          { size: 'small', type: 'warning', secondary: true, onClick: () => handleCancelOne(row) },
          { default: () => t('settings.weightCancel') },
        )
      }
      if (row.requires_hf_token && !settingsStore.hfTokenConfigured) {
        return h(
          NButton,
          { size: 'small', quaternary: true, type: 'primary', onClick: () => jumpTo('hf-token') },
          { default: () => t('settings.weightConfigTokenFirst') },
        )
      }
      return h(
        NButton,
        { size: 'small', type: 'primary', secondary: true, onClick: () => handleDownloadOne(row) },
        { default: () => (row.status === 'error' ? t('settings.weightRetry') : t('settings.weightDownload')) },
      )
    },
  },
])

watch(
  () => route.hash,
  (h) => {
    void scrollToHash(h)
  },
)

onMounted(async () => {
  await settingsStore.loadAll()
  if (settingsStore.settings) {
    endpointInput.value = settingsStore.settings.hf_endpoint || 'https://hf-mirror.com'
    outputDirInput.value = settingsStore.settings.default_output_dir || '/data/outputs'
  }
  if (wailsDesktop) {
    void handleRunDiagnostics()
  }
  await scrollToHash(route.hash)
})

onBeforeUnmount(() => {
  settingsStore.stopWeightPolling()
})
</script>

<template>
  <div class="smh-page-shell">
    <AppPageHeader :title="t('settings.headerTitle')" />
    <div class="smh-settings-scroll">
      <NSpin :show="settingsStore.loading && !settingsStore.settings">
      <NSpace vertical :size="16">
    <NCard id="language" :title="t('settings.languageTitle')">
      <NSpace vertical :size="10">
        <NRadioGroup :value="locale" @update:value="handleLocaleChange">
          <NRadioButton value="zh-CN">简体中文</NRadioButton>
          <NRadioButton value="en-US">English</NRadioButton>
        </NRadioGroup>
        <div :class="isZh ? 'heti smh-prose' : 'smh-prose'" style="font-size: 13px">
          <p style="margin: 0">{{ t('settings.languageDesc') }}</p>
        </div>
      </NSpace>
    </NCard>

    <NCard id="theme" :title="t('settings.themeTitle')">
      <NSpace vertical :size="12">
        <NRadioGroup :value="themeStore.mode" @update:value="handleThemeChange">
          <NRadioButton value="nord-stage">{{ t('settings.themeNord') }}</NRadioButton>
          <NRadioButton value="yamaha-montage">{{ t('settings.themeMontage') }}</NRadioButton>
          <NRadioButton value="system">{{ t('settings.themeSystem') }}</NRadioButton>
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

    <NCard id="hf-token" :title="t('settings.hfTitle')">
      <template #header-extra>
        <NTag :type="settingsStore.hfTokenConfigured ? 'success' : 'warning'" size="small">
          {{
            settingsStore.hfTokenConfigured
              ? t('settings.hfConfigured', { masked: settingsStore.settings?.hf_token_masked || '' })
              : t('settings.hfMissing')
          }}
        </NTag>
      </template>
      <NSpace vertical :size="12">
        <div :class="isZh ? 'heti smh-prose' : 'smh-prose'">
          <p>{{ t('settings.hfDesc') }}</p>
        </div>
        <NGrid :cols="2" :x-gap="12" :y-gap="12" responsive="screen" item-responsive>
          <NGi span="2 m:1">
            <NInput
              v-model:value="tokenInput"
              type="password"
              show-password-on="click"
              :placeholder="t('settings.hfTokenPlaceholder')"
            />
          </NGi>
          <NGi span="2 m:1">
            <NSelect v-model:value="endpointInput" :options="endpointOptions" />
          </NGi>
        </NGrid>
        <NSpace :size="10" wrap>
          <NButton type="primary" :loading="savingHf" @click="handleSaveHf">
            <template #icon><NIcon><SaveOutline /></NIcon></template>
            {{ t('settings.saveHf') }}
          </NButton>
          <NButton
            v-if="settingsStore.hfTokenConfigured"
            type="error"
            secondary
            :loading="savingHf"
            @click="handleClearHf"
          >
            <template #icon><NIcon><TrashOutline /></NIcon></template>
            {{ t('settings.clearHf') }}
          </NButton>
          <NButton
            tag="a"
            href="https://huggingface.co/settings/tokens"
            target="_blank"
            quaternary
            type="primary"
          >
            <template #icon><NIcon><OpenOutline /></NIcon></template>
            {{ t('settings.getTokenLink') }}
          </NButton>
          <NButton
            tag="a"
            href="https://huggingface.co/MuScriptor/muscriptor-small"
            target="_blank"
            quaternary
            type="primary"
          >
            <template #icon><NIcon><OpenOutline /></NIcon></template>
            {{ t('settings.agreeSmall') }}
          </NButton>
          <NButton
            tag="a"
            href="https://huggingface.co/MuScriptor/muscriptor-medium"
            target="_blank"
            quaternary
            type="primary"
          >
            <template #icon><NIcon><OpenOutline /></NIcon></template>
            {{ t('settings.agreeMedium') }}
          </NButton>
          <NButton
            tag="a"
            href="https://huggingface.co/MuScriptor/muscriptor-large"
            target="_blank"
            quaternary
            type="primary"
          >
            <template #icon><NIcon><OpenOutline /></NIcon></template>
            {{ t('settings.agreeLarge') }}
          </NButton>
        </NSpace>
      </NSpace>
    </NCard>

    <NCard id="output-path" :title="t('settings.outputPathTitle')">
      <template #header-extra>
        <NTag :type="settingsStore.settings?.output_dir_writable ? 'success' : 'warning'" size="small">
          {{ settingsStore.settings?.output_dir_writable ? t('settings.outputWritable') : t('settings.outputNotWritable') }}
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
            {{ t('settings.savePath') }}
          </NButton>
        </NSpace>
        <div :class="isZh ? 'heti smh-prose' : 'smh-prose'" style="font-size: 13px">
          <p>
            {{ t('settings.outputPathNotePrefix') }}<code>{{ settingsStore.settings?.host_output_root || './data/outputs' }}</code>{{ t('settings.outputPathNoteSuffix') }}
          </p>
        </div>
      </NSpace>
    </NCard>

    <NCard id="cuda" :title="t('settings.cudaTitle')">
      <template #header-extra>
        <NSpace :size="8" align="center">
          <NTag :type="settingsStore.cudaAvailable ? 'success' : 'warning'" size="small">
            {{ settingsStore.cudaAvailable ? t('settings.cudaOk') : t('settings.cudaMissing') }}
          </NTag>
          <NButton size="small" :loading="settingsStore.probingCuda" @click="handleProbeCuda">
            <template #icon><NIcon><RefreshOutline /></NIcon></template>
            {{ t('settings.probeCuda') }}
          </NButton>
        </NSpace>
      </template>
      <NSpace vertical :size="12">
        <NGrid :cols="2" :x-gap="12" :y-gap="12" responsive="screen" item-responsive>
          <NGi span="2 m:1">
            <NCard size="small" :title="t('settings.hostGpuTitle')">
              <template v-if="settingsStore.cuda?.host?.available">
                <div class="smh-mono" style="font-size: 13px">
                  {{ settingsStore.cuda.host.name }}
                </div>
                <div class="smh-mono" style="font-size: 12px; color: var(--smh-text-muted); margin-top: 4px">
                  {{ t('settings.hostGpuSpec', { mem: settingsStore.cuda.host.memory_mib, driver: settingsStore.cuda.host.driver, cuda: settingsStore.cuda.host.cuda || '—' }) }}
                </div>
              </template>
              <template v-else>
                <span style="font-size: 13px; color: var(--smh-text-muted)">
                  {{ settingsStore.cuda?.host?.reason || t('settings.hostGpuMissing') }}
                </span>
              </template>
            </NCard>
          </NGi>
          <NGi span="2 m:1">
            <NCard size="small" :title="t('settings.torchCudaTitle')">
              <template v-if="settingsStore.cuda?.torch?.available">
                <div class="smh-mono" style="font-size: 13px">
                  PyTorch CUDA {{ settingsStore.cuda.torch.version }}
                </div>
                <div class="smh-mono" style="font-size: 12px; color: var(--smh-text-muted); margin-top: 4px">
                  {{ t('settings.torchCudaBuild', { build: settingsStore.cuda.torch.build || '—' }) }}
                </div>
              </template>
              <template v-else>
                <span style="font-size: 13px; color: var(--smh-text-muted)">
                  {{ settingsStore.cuda?.torch?.reason || t('settings.torchCudaMissing') }}
                </span>
              </template>
            </NCard>
          </NGi>
        </NGrid>

        <NAlert v-if="!settingsStore.cudaAvailable && settingsStore.cuda?.reason" type="warning" :bordered="false">
          {{ settingsStore.cuda.reason }}{{ t('settings.cudaRestrictedNote') }}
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
            {{ t('settings.dlDriver') }}
          </NButton>
          <NButton
            tag="a"
            :href="settingsStore.downloadLinks.cuda_toolkit || 'https://developer.nvidia.com/cuda-downloads'"
            target="_blank"
            quaternary
            type="primary"
          >
            <template #icon><NIcon><OpenOutline /></NIcon></template>
            {{ t('settings.dlToolkit') }}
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
            {{ t('settings.dlContainerToolkit') }}
          </NButton>
        </NSpace>
      </NSpace>
    </NCard>

    <NCard v-if="wailsDesktop" id="desktop-diagnostics" :title="t('settings.desktopTitle')">
      <template #header-extra>
        <NSpace :size="8" align="center">
          <NTag :type="diagnostics?.all_required_ok ? 'success' : 'warning'" size="small">
            {{ diagnostics?.all_required_ok ? t('settings.desktopStatusOk') : t('settings.desktopStatusMissing') }}
          </NTag>
          <NButton size="small" @click="handleOpenDataDir">
            <template #icon><NIcon><OpenOutline /></NIcon></template>
            {{ t('settings.desktopOpenDataDir') }}
          </NButton>
          <NButton size="small" @click="handleRunDiagnostics">
            <template #icon><NIcon><RefreshOutline /></NIcon></template>
            {{ t('settings.desktopRecheck') }}
          </NButton>
        </NSpace>
      </template>
      <NSpace vertical :size="10">
        <div v-if="diagnostics" class="smh-mono" style="font-size: 12px; color: var(--smh-text-muted)">
          <div>{{ t('settings.desktopInstallDir', { dir: diagnostics.install_dir }) }}</div>
          <div>{{ t('settings.desktopDataRoot', { dir: diagnostics.data_root }) }}</div>
        </div>
        <NSpace :size="12" align="center" wrap>
          <NRadioGroup v-model:value="torchBackendChoice" size="small">
            <NRadioButton value="auto">{{ t('settings.desktopTorchAuto') }}</NRadioButton>
            <NRadioButton value="cpu">{{ t('settings.desktopTorchCpu') }}</NRadioButton>
            <NRadioButton value="cu126">{{ t('settings.desktopTorchCuda') }}</NRadioButton>
          </NRadioGroup>
          <NRadioGroup v-model:value="repairMirrorChoice" size="small">
            <NRadioButton value="cn">{{ t('settings.desktopMirrorCn') }}</NRadioButton>
            <NRadioButton value="global">{{ t('settings.desktopMirrorGlobal') }}</NRadioButton>
          </NRadioGroup>
          <NButton type="primary" size="small" :loading="repairingDesktop" @click="handleRunRepair">
            {{ t('settings.desktopRepair') }}
          </NButton>
        </NSpace>
        <div v-if="diagnostics?.items?.length" style="display: grid; grid-template-columns: repeat(auto-fill, minmax(260px, 1fr)); gap: 8px">
          <div
            v-for="item in diagnostics.items"
            :key="item.id"
            style="padding: 8px 10px; border: 1px solid var(--smh-border); border-radius: 6px; background: var(--smh-surface-muted)"
          >
            <NSpace justify="space-between" align="center">
              <span style="font-weight: 600; font-size: 12.5px">{{ item.label }}</span>
              <NTag
                size="tiny"
                :type="item.status === 'ok' ? 'success' : item.status === 'optional' ? 'info' : 'warning'"
              >
                {{
                  item.status === 'ok'
                    ? t('settings.desktopStatusTagOk')
                    : item.status === 'optional'
                      ? t('settings.desktopStatusTagOptional')
                      : t('settings.desktopStatusTagMissing')
                }}
              </NTag>
            </NSpace>
            <div class="smh-mono" style="font-size: 11px; color: var(--smh-text-muted); margin-top: 3px; word-break: break-all">
              {{ item.detail }}
            </div>
          </div>
        </div>
      </NSpace>
    </NCard>

    <NCard id="weights" :title="t('settings.weightsTitle')">
      <template #header-extra>
        <NSpace :size="8" align="center">
          <NRadioGroup v-model:value="downloadSource" size="small">
            <NRadioButton value="hf-mirror">{{ t('settings.sourceMirror') }}</NRadioButton>
            <NRadioButton value="hf">{{ t('settings.sourceOfficial') }}</NRadioButton>
          </NRadioGroup>
          <NButton size="small" @click="settingsStore.refreshWeights()">
            <template #icon><NIcon><RefreshOutline /></NIcon></template>
            {{ t('common.refresh') }}
          </NButton>
          <NButton
            size="small"
            type="primary"
            :loading="batchDownloading"
            @click="handleDownloadAll"
          >
            <template #icon><NIcon><CloudDownloadOutline /></NIcon></template>
            {{ t('settings.downloadAll') }}
          </NButton>
        </NSpace>
      </template>
      <div :class="isZh ? 'heti smh-prose' : 'smh-prose'" style="margin-bottom: 12px">
        <p>
          {{ t('settings.weightsNotePrefix') }}<code>{{ settingsStore.modelsDir || 'data/models' }}</code>{{ t('settings.weightsNoteMid') }}<code>scripts/services.ps1 weights all</code>{{ t('settings.weightsNoteSuffix') }}
        </p>
      </div>
      <NDataTable :columns="columns" :data="settingsStore.weights" :bordered="false" size="small" />
    </NCard>

    <NCard id="user-guide" :title="t('guide.title')">
      <div :class="isZh ? 'heti smh-prose smh-guide-content' : 'smh-prose smh-guide-content'">
        <h3>{{ t('guide.s1Title') }}</h3>
        <ol>
          <li v-for="(item, i) in guideS1Items" :key="`s1-${i}`">{{ item }}</li>
        </ol>

        <h3>{{ t('guide.s2Title') }}</h3>
        <div class="smh-guide-table-wrap">
          <table class="smh-guide-table">
            <thead>
              <tr>
                <th v-for="(hdr, i) in guideTableHeaders" :key="`th-${i}`">{{ hdr }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(row, ri) in guideTableRows" :key="`tr-${ri}`">
                <td v-for="(cell, ci) in row" :key="`td-${ri}-${ci}`">
                  <strong v-if="ci === 0">{{ cell }}</strong>
                  <template v-else>{{ cell }}</template>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <p style="font-size: 12.5px; color: var(--smh-text-muted); margin-top: 4px">
          {{ t('guide.xmlGuarantee') }}
        </p>

        <h3>{{ t('guide.s3Title') }}</h3>
        <ul>
          <li v-for="(item, i) in guideS3Items" :key="`s3-${i}`">{{ item }}</li>
        </ul>

        <h3>{{ t('guide.s4Title') }}</h3>
        <ul>
          <li v-for="(item, i) in guideS4Items" :key="`s4-${i}`">{{ item }}</li>
        </ul>
      </div>
    </NCard>
      </NSpace>
      </NSpin>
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

.smh-guide-content h3 {
  margin: 14px 0 6px;
  font-size: 15px;
  color: var(--smh-text);
}

.smh-guide-content h3:first-child {
  margin-top: 0;
}

.smh-guide-content ol,
.smh-guide-content ul {
  margin: 4px 0 10px;
  padding-left: 20px;
  color: var(--smh-text-muted);
  font-size: 13px;
}

.smh-guide-content li {
  margin-bottom: 5px;
}

.smh-guide-table-wrap {
  width: 100%;
  overflow-x: auto;
  margin: 8px 0 12px;
}

.smh-guide-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 12.5px;
}

.smh-guide-table th,
.smh-guide-table td {
  padding: 7px 10px;
  border: 1px solid var(--smh-border);
  text-align: left;
  vertical-align: top;
}

.smh-guide-table th {
  background: var(--smh-surface-muted);
  color: var(--smh-text);
  font-weight: 700;
  white-space: nowrap;
}

.smh-guide-table td {
  color: var(--smh-text-muted);
}
</style>
