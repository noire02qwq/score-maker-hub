<script setup lang="ts">
import { MusicalNotesOutline } from '@vicons/ionicons5'
import { NButton, NCard, NGrid, NGi, NIcon, NStatistic, NTag, NSpace } from 'naive-ui'
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { fetchCapabilities, type CapabilitiesResponse } from '../api/client'

const router = useRouter()
const caps = ref<CapabilitiesResponse | null>(null)

onMounted(async () => {
  try {
    caps.value = await fetchCapabilities()
  } catch {
    caps.value = null
  }
})
</script>

<template>
  <NSpace vertical :size="20">
    <NCard class="smh-hero">
      <div class="smh-hero-inner">
        <div>
          <h1 style="margin: 0 0 8px; font-size: 28px">数字乐谱手稿工坊</h1>
          <div class="heti smh-prose">
            <p>
              聚合 DuET、MuScriptor、Transkun、ByteDance Piano 与 Aria-AMT
              五大开源扒谱模型，提供统一配置、串行排队、实时音符块轨与多格式乐谱预览。
            </p>
          </div>
        </div>
        <NButton
          type="primary"
          size="large"
          class="smh-cta"
          @click="router.push({ name: 'studio' })"
        >
          <template #icon>
            <NIcon><MusicalNotesOutline /></NIcon>
          </template>
          开始制谱
        </NButton>
      </div>
    </NCard>

    <NGrid :cols="3" :x-gap="16" :y-gap="16" responsive="screen" item-responsive>
      <NGi span="3 m:1">
        <NCard hoverable @click="router.push({ name: 'manage', query: { tab: 'draft' } })">
          <NStatistic label="配置中" :value="0" />
        </NCard>
      </NGi>
      <NGi span="3 m:1">
        <NCard hoverable @click="router.push({ name: 'manage', query: { tab: 'queue' } })">
          <NStatistic label="排队运行中" :value="0" />
        </NCard>
      </NGi>
      <NGi span="3 m:1">
        <NCard hoverable @click="router.push({ name: 'manage', query: { tab: 'completed' } })">
          <NStatistic label="已完成" :value="0" />
        </NCard>
      </NGi>
    </NGrid>

    <NCard title="环境与模型就绪状态">
      <NSpace :size="10" wrap>
        <NTag :type="caps?.cuda.available ? 'success' : 'warning'">
          CUDA：{{ caps?.cuda.available ? '可用' : '未就绪（可在设置页检测）' }}
        </NTag>
        <NTag :type="caps?.hf_token_configured ? 'success' : 'warning'">
          HF Token：{{ caps?.hf_token_configured ? '已配置' : '未配置（MuScriptor 受限）' }}
        </NTag>
        <NTag type="info"> 默认端口：<span class="smh-mono">947</span> </NTag>
      </NSpace>
    </NCard>
  </NSpace>
</template>

<style scoped>
.smh-hero-inner {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 24px;
  flex-wrap: wrap;
}

.smh-cta {
  min-width: 180px;
  height: 52px;
  font-size: 16px;
  font-weight: 700;
}
</style>
