<script setup lang="ts">
import { HomeOutline, SettingsOutline } from '@vicons/ionicons5'
import { NButton, NCard, NGrid, NGi, NIcon, NSpace, NTabPane, NTabs, NTag } from 'naive-ui'
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useSettingsStore } from '../stores/settings'

const router = useRouter()
const settingsStore = useSettingsStore()
const activeTab = ref('config')

function goToGate(action?: string) {
  if (action === 'settings_hf') {
    void router.push({ name: 'settings', hash: '#hf-token' })
  } else if (action === 'settings_cuda') {
    void router.push({ name: 'settings', hash: '#cuda' })
  } else {
    void router.push({ name: 'settings', hash: '#weights' })
  }
}

function modelWeightsReady(modelId: string): boolean {
  const list = settingsStore.weights.filter((w) => w.model_id === modelId)
  if (list.length === 0) return false
  return list.some((w) => w.status === 'ready' || w.status === 'builtin')
}

onMounted(() => {
  void settingsStore.loadAll()
})
</script>

<template>
  <NCard>
    <template #header>
      <NSpace align="center" justify="space-between" style="width: 100%">
        <span>制作工作台</span>
        <NButton secondary size="small" @click="router.push({ name: 'dashboard' })">
          <template #icon>
            <NIcon><HomeOutline /></NIcon>
          </template>
          回主页
        </NButton>
      </NSpace>
    </template>

    <NTabs v-model:value="activeTab" type="line" animated>
      <NTabPane name="config" tab="配置">
        <NSpace vertical :size="16">
          <div class="heti smh-prose">
            <p>
              第一步选择扒谱模型，上传音频（DuET 额外支持演奏 MIDI），并设置输出目录父路径。
              任务名称将自动取上传文件去掉扩展名后的名称。
            </p>
          </div>
          <NGrid :cols="2" :x-gap="12" :y-gap="12" responsive="screen" item-responsive>
            <NGi v-for="m in settingsStore.models" :key="m.id" span="2 m:1">
              <NCard
                size="small"
                :title="m.display_name"
                :style="!m.available ? 'opacity: 0.78' : undefined"
              >
                <template #header-extra>
                  <NSpace :size="6">
                    <NTag
                      v-if="m.available"
                      :type="modelWeightsReady(m.id) ? 'success' : 'warning'"
                      size="small"
                    >
                      {{ modelWeightsReady(m.id) ? '权重就绪' : '待下载权重' }}
                    </NTag>
                    <NTag :type="m.available ? 'info' : 'error'" size="small">
                      {{ m.available ? (m.category === 'band' ? '乐队多乐器' : '钢琴谱') : '已锁定' }}
                    </NTag>
                  </NSpace>
                </template>
                <div class="heti smh-prose">
                  <p>{{ m.description }}</p>
                </div>
                <NSpace v-if="!m.available" align="center" justify="space-between" style="margin-top: 8px">
                  <NTag type="error" size="small">
                    {{ m.disabled_reason }}
                  </NTag>
                  <NButton size="small" type="primary" quaternary @click="goToGate(m.disabled_action)">
                    <template #icon><NIcon><SettingsOutline /></NIcon></template>
                    前往设置配置
                  </NButton>
                </NSpace>
                <NSpace v-else-if="!modelWeightsReady(m.id)" justify="end" style="margin-top: 8px">
                  <NButton size="small" quaternary type="primary" @click="goToGate('settings_weights')">
                    前往设置下载模型
                  </NButton>
                </NSpace>
              </NCard>
            </NGi>
          </NGrid>
        </NSpace>
      </NTabPane>

      <NTabPane name="compose" tab="编写">
        <div class="heti smh-prose">
          <p>
            本阶段（M3）将接入各模型专属参数表单、MuScriptor 大小版与乐器约束、SSE 实时音符块轨以及「开始运行」串行入队按钮。
          </p>
        </div>
      </NTabPane>

      <NTabPane name="preview" tab="预览">
        <div class="heti smh-prose">
          <p>
            本阶段（M4）将接入左侧产物文件树、MIDI 音频播放与同步钢琴卷帘、PDF 与 OSMD 五线谱预览，以及一键导出 ZIP。
          </p>
        </div>
      </NTabPane>
    </NTabs>
  </NCard>
</template>
