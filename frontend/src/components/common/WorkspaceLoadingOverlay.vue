<script setup lang="ts">
import { NSpin } from 'naive-ui'
import { computed, onBeforeUnmount, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import loadingAnimationGif from '../../assets/loading-animation.gif'

const { t } = useI18n()

const props = defineProps<{
  show: boolean
  text?: string
}>()

const displayText = computed(() => props.text || t('studio.overlayLoading'))
const chars = computed(() => Array.from(displayText.value))
const visibleCount = ref(0)

let timer: number | null = null

function clearTimer() {
  if (timer !== null) {
    window.clearTimeout(timer)
    timer = null
  }
}

function scheduleNext(delayMs: number, fn: () => void) {
  clearTimer()
  timer = window.setTimeout(fn, delayMs)
}

function stepForward() {
  if (!props.show) return
  if (visibleCount.value < chars.value.length) {
    visibleCount.value += 1
    scheduleNext(130, stepForward)
    return
  }
  scheduleNext(650, () => {
    if (!props.show) return
    visibleCount.value = 0
    scheduleNext(280, stepForward)
  })
}

function startLoop() {
  clearTimer()
  visibleCount.value = 0
  if (typeof window === 'undefined') return
  scheduleNext(120, stepForward)
}

watch(
  () => [props.show, props.text] as const,
  ([show]) => {
    if (show) {
      startLoop()
    } else {
      clearTimer()
      visibleCount.value = 0
    }
  },
  { immediate: true },
)

onBeforeUnmount(() => {
  clearTimer()
})
</script>

<template>
  <Transition name="smh-overlay-fade">
    <div v-if="show" class="smh-loading-overlay" role="status" aria-live="polite">
      <div class="smh-loading-card">
        <img :src="loadingAnimationGif" :alt="t('common.loading')" class="smh-loading-gif" />
        <div class="smh-loading-text-row" :aria-label="displayText">
          <span class="smh-loading-text">
            <span
              v-for="(ch, idx) in chars"
              :key="`${idx}-${ch}`"
              class="smh-type-char"
              :class="{ 'is-visible': idx < visibleCount }"
            >
              {{ ch === ' ' ? '\u00A0' : ch }}
            </span>
          </span>
          <NSpin :size="15" />
        </div>
      </div>
    </div>
  </Transition>
</template>

<style scoped>
.smh-loading-overlay {
  position: absolute;
  inset: 0;
  z-index: 30;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--smh-overlay-bg);
  backdrop-filter: blur(6px);
  -webkit-backdrop-filter: blur(6px);
}

.smh-loading-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  padding: 20px 28px;
  border-radius: 16px;
  border: 1px solid var(--smh-border);
  background: var(--smh-overlay-card-bg);
  box-shadow: 0 18px 48px rgba(0, 0, 0, 0.16);
}

.smh-loading-gif {
  width: 68px;
  height: auto;
  max-height: 68px;
  object-fit: contain;
  border-radius: 10px;
  display: block;
}

.smh-loading-text-row {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  min-height: 1.5em;
}

.smh-loading-text {
  font-size: 14px;
  font-weight: 600;
  letter-spacing: 0.5px;
  color: var(--smh-text);
  display: inline-flex;
  align-items: center;
  white-space: nowrap;
}

.smh-type-char {
  display: inline-block;
  opacity: 0;
  transform: translateY(4px);
  transition: opacity 0.16s ease, transform 0.16s ease;
}

.smh-type-char.is-visible {
  opacity: 1;
  transform: translateY(0);
}

.smh-overlay-fade-enter-active,
.smh-overlay-fade-leave-active {
  transition: opacity 0.22s ease;
}

.smh-overlay-fade-enter-from,
.smh-overlay-fade-leave-to {
  opacity: 0;
}

@media (prefers-reduced-motion: reduce) {
  .smh-type-char {
    opacity: 1;
    transform: none;
    transition: none;
  }
}
</style>
