<script setup lang="ts">
export interface HeaderTabItem {
  key: string
  label: string
  badge?: number | string
}

defineProps<{
  title: string
  tabs?: HeaderTabItem[]
  activeTab?: string
}>()

const emit = defineEmits<{
  (e: 'update:activeTab', key: string): void
}>()
</script>

<template>
  <header class="smh-page-header">
    <div class="smh-hdr-left">
      <slot name="left">
        <div v-if="tabs && tabs.length" class="smh-hdr-tabs" role="tablist">
          <button
            v-for="tab in tabs"
            :key="tab.key"
            type="button"
            role="tab"
            :aria-selected="activeTab === tab.key"
            class="smh-hdr-tab"
            :class="{ 'is-active': activeTab === tab.key }"
            @click="emit('update:activeTab', tab.key)"
          >
            <span>{{ tab.label }}</span>
            <span v-if="tab.badge !== undefined" class="smh-hdr-badge smh-mono">{{ tab.badge }}</span>
          </button>
        </div>
      </slot>
    </div>

    <h1 class="smh-hdr-title">{{ title }}</h1>

    <div class="smh-hdr-right">
      <slot name="right" />
    </div>
  </header>
</template>

<style scoped>
.smh-page-header {
  display: grid;
  grid-template-columns: 1fr auto 1fr;
  align-items: center;
  height: 54px;
  flex: 0 0 auto;
  padding: 0 18px;
  gap: 12px;
  background: var(--smh-header-bg);
  color: var(--smh-header-text);
  border-bottom: 1px solid var(--smh-header-border);
}

.smh-hdr-left {
  justify-self: start;
  display: flex;
  align-items: center;
  gap: 6px;
  min-width: 0;
}

.smh-hdr-title {
  justify-self: center;
  margin: 0;
  font-size: 17px;
  font-weight: 700;
  white-space: nowrap;
  letter-spacing: 0.4px;
  color: inherit;
}

.smh-hdr-right {
  justify-self: end;
  display: flex;
  align-items: center;
  gap: 8px;
  min-width: 0;
}

.smh-hdr-tabs {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  padding: 3px;
  border-radius: 10px;
  background: var(--smh-header-tab-bg);
}

.smh-hdr-tab {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  border: none;
  background: transparent;
  color: rgba(255, 255, 255, 0.9);
  border-radius: 7px;
  padding: 5px 12px;
  font-size: 13px;
  font-weight: 600;
  font-family: inherit;
  cursor: pointer;
  white-space: nowrap;
  transition: background 0.15s ease, color 0.15s ease;
}

.smh-hdr-tab:hover {
  background: rgba(255, 255, 255, 0.16);
  color: #ffffff;
}

.smh-hdr-tab.is-active {
  background: var(--smh-header-tab-active-bg);
  color: var(--smh-header-tab-active-text);
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.16);
}

.smh-hdr-badge {
  font-size: 11px;
  line-height: 1;
  padding: 2px 6px;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.22);
  color: inherit;
}

.smh-hdr-tab.is-active .smh-hdr-badge {
  background: var(--smh-header-tab-active-badge-bg);
  color: var(--smh-header-tab-active-text);
}

.smh-hdr-right :deep(.smh-hdr-btn) {
  background: var(--smh-header-btn-bg);
  color: var(--smh-header-text);
  border: 1px solid var(--smh-header-btn-border);
}

.smh-hdr-right :deep(.smh-hdr-btn:hover) {
  background: var(--smh-header-btn-hover-bg);
  color: #ffffff;
  border-color: var(--smh-header-btn-hover-border);
}

.smh-hdr-right :deep(.smh-hdr-pill) {
  display: inline-flex;
  align-items: center;
  padding: 3px 9px;
  border-radius: 999px;
  font-size: 12px;
  background: rgba(0, 0, 0, 0.2);
  color: var(--smh-header-text);
  white-space: nowrap;
}
</style>
