<script setup lang="ts">
import { HomeOutline } from '@vicons/ionicons5'
import { NButton, NCard, NGrid, NGi, NIcon, NSpace, NTabPane, NTabs, NTag } from 'naive-ui'
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { fetchCapabilities, type ModelSpec } from '../api/client'

const router = useRouter()
const activeTab = ref('config')
const models = ref<ModelSpec[]>([])

onMounted(async () => {
  try {
    const caps = await fetchCapabilities()
    models.value = caps.models
  } catch {
    models.value = []
  }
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
            <NGi v-for="m in models" :key="m.id" span="2 m:1">
              <NCard size="small" :title="m.display_name">
                <template #header-extra>
                  <NTag :type="m.available ? 'success' : 'warning'" size="small">
                    {{ m.available ? (m.category === 'band' ? '乐队多乐器' : '钢琴谱') : '受限' }}
                  </NTag>
                </template>
                <div class="heti smh-prose">
                  <p>{{ m.description }}</p>
                </div>
                <NTag v-if="!m.available" type="error" size="small">
                  {{ m.disabled_reason }}
                </NTag>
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
