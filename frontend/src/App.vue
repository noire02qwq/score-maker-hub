<script setup lang="ts">
import { darkTheme, NConfigProvider, NDialogProvider, NGlobalStyle, NMessageProvider } from 'naive-ui'
import { computed, onMounted } from 'vue'
import MainLayout from './layouts/MainLayout.vue'
import { useThemeStore } from './stores/theme'

const themeStore = useThemeStore()

const activeTheme = computed(() => (themeStore.resolved === 'dark' ? darkTheme : null))

onMounted(() => {
  themeStore.init()
})
</script>

<template>
  <NConfigProvider :theme="activeTheme" :theme-overrides="themeStore.themeOverrides">
    <NGlobalStyle />
    <NMessageProvider>
      <NDialogProvider>
        <MainLayout />
      </NDialogProvider>
    </NMessageProvider>
  </NConfigProvider>
</template>
