<script setup lang="ts">
import { NCard, NEmpty, NTabPane, NTabs } from 'naive-ui'
import { ref, watch } from 'vue'
import { useRoute } from 'vue-router'

const route = useRoute()
const activeTab = ref(String(route.query.tab || 'all'))

watch(
  () => route.query.tab,
  (val) => {
    if (val) activeTab.value = String(val)
  },
)
</script>

<template>
  <NCard title="任务管理">
    <NTabs v-model:value="activeTab" type="line" animated>
      <NTabPane name="all" tab="全部 (0)">
        <NEmpty description="暂无任务（M2 接入 MySQL 队列与管理）" />
      </NTabPane>
      <NTabPane name="draft" tab="配置中 (0)">
        <NEmpty description="暂无配置中任务" />
      </NTabPane>
      <NTabPane name="queue" tab="排队运行中 (0)">
        <NEmpty description="暂无排队或运行中任务（支持拖拽排序与停止回退）" />
      </NTabPane>
      <NTabPane name="completed" tab="已完成 (0)">
        <NEmpty description="暂无已完成任务（支持双次确认删除）" />
      </NTabPane>
    </NTabs>
  </NCard>
</template>
