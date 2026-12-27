<script setup lang="ts">
import { darkTheme, NConfigProvider, NDialogProvider, NGlobalStyle, NLoadingBarProvider, NMessageProvider } from 'naive-ui'
import { computed, onMounted } from 'vue'
import MainLayout from './layouts/MainLayout.vue'
import { useThemeStore } from './stores/theme'

const themeStore = useThemeStore()

const activeTheme = computed(() => (themeStore.isDark ? darkTheme : null))

onMounted(() => {
  themeStore.init()
})
</script>

<template>
  <NConfigProvider :theme="activeTheme" :theme-overrides="themeStore.themeOverrides">
    <NGlobalStyle />
    <NLoadingBarProvider>
      <NMessageProvider>
        <NDialogProvider>
          <MainLayout />
        </NDialogProvider>
      </NMessageProvider>
    </NLoadingBarProvider>
  </NConfigProvider>
</template>
