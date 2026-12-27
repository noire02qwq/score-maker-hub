<script setup lang="ts">
import { NSpace, NTag } from 'naive-ui'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import type { BeatGrid, TaskLiveNote } from '../../api/client'
import { useThemeStore } from '../../stores/theme'

const { t, locale } = useI18n()

const props = defineProps<{
  notes: TaskLiveNote[]
  beatGrid?: BeatGrid | null
}>()

const themeStore = useThemeStore()
const wrapRef = ref<HTMLDivElement | null>(null)
const canvasRef = ref<HTMLCanvasElement | null>(null)

let resizeObserver: ResizeObserver | null = null

const INST_COLORS: Record<string, string> = {
  acoustic_grand_piano: '#C8102E',
  electric_piano: '#E11D48',
  electric_bass: '#2998FF',
  acoustic_bass: '#0EA5E9',
  clean_electric_guitar: '#10B981',
  distorted_electric_guitar: '#F59E0B',
  drums: '#A855F7',
  vocals: '#F97316',
}

function colorFor(inst: string): string {
  if (INST_COLORS[inst]) return INST_COLORS[inst]
  return themeStore.isDark ? '#38BDF8' : '#C8102E'
}

const legendItems = computed(() => {
  const seen = new Set<string>()
  for (const n of props.notes) seen.add(n.instrument)
  return Array.from(seen).map((inst) => ({ inst, color: colorFor(inst) }))
})

function draw() {
  const canvas = canvasRef.value
  const wrap = wrapRef.value
  if (!canvas || !wrap) return
  const ctx = canvas.getContext('2d')
  if (!ctx) return

  const rect = wrap.getBoundingClientRect()
  const W = Math.max(120, Math.floor(rect.width))
  const H = Math.max(120, Math.floor(rect.height))
  const dpr = Math.min(2, window.devicePixelRatio || 1)

  if (canvas.width !== Math.floor(W * dpr) || canvas.height !== Math.floor(H * dpr)) {
    canvas.width = Math.floor(W * dpr)
    canvas.height = Math.floor(H * dpr)
  }

  ctx.setTransform(dpr, 0, 0, dpr, 0, 0)
  const isDark = themeStore.isDark

  ctx.clearRect(0, 0, W, H)
  ctx.fillStyle = isDark ? '#0B0D11' : '#DCE0E8'
  ctx.fillRect(0, 0, W, H)

  const minPitch = 28
  const maxPitch = 96
  const rows = maxPitch - minPitch + 1
  const rowH = H / rows

  // 黑白键底纹与 C 键参考线
  for (let p = minPitch; p <= maxPitch; p++) {
    const y = (maxPitch - p) * rowH
    const isBlack = [1, 3, 6, 8, 10].includes(p % 12)
    ctx.fillStyle = isDark ? (isBlack ? '#0F131B' : '#131720') : isBlack ? '#DCE0E8' : '#EAECEF'
    ctx.fillRect(0, y, W, rowH)
    if (p % 12 === 0) {
      ctx.strokeStyle = isDark ? 'rgba(41,152,255,0.22)' : 'rgba(200,16,46,0.16)'
      ctx.beginPath()
      ctx.moveTo(0, y)
      ctx.lineTo(W, y)
      ctx.stroke()
    }
  }

  if (props.notes.length === 0) {
    ctx.fillStyle = isDark ? '#94A3B8' : '#52525B'
    ctx.font = '14px "LXGW WenKai", sans-serif'
    ctx.textAlign = 'center'
    ctx.textBaseline = 'middle'
    ctx.fillText(t('live.waiting'), W / 2, H / 2)
    return
  }

  const maxEnd = Math.max(4, ...props.notes.map((n) => n.end))
  for (const n of props.notes) {
    const x = (n.start / maxEnd) * (W - 12) + 6
    const w = Math.max(4, ((n.end - n.start) / maxEnd) * (W - 12))
    const clampedPitch = Math.max(minPitch, Math.min(maxPitch, n.pitch))
    const y = (maxPitch - clampedPitch) * rowH
    ctx.fillStyle = colorFor(n.instrument)
    ctx.globalAlpha = 0.88
    ctx.fillRect(x, y, w, Math.max(3, rowH - 0.8))
    ctx.globalAlpha = 1
  }
}

watch([() => props.notes, () => themeStore.isDark, locale], draw, { deep: true })

onMounted(() => {
  draw()
  if (wrapRef.value && typeof ResizeObserver !== 'undefined') {
    resizeObserver = new ResizeObserver(() => draw())
    resizeObserver.observe(wrapRef.value)
  }
})

onBeforeUnmount(() => {
  resizeObserver?.disconnect()
  resizeObserver = null
})
</script>

<template>
  <div class="smh-live-roll">
    <NSpace justify="space-between" align="center" class="smh-live-header" wrap>
      <NSpace :size="8" align="center">
        <span style="font-weight: 700; font-size: 13px">{{ t('live.title') }}</span>
        <NTag size="tiny" :bordered="false" class="smh-mono">{{ t('live.notesCount', { count: notes.length }) }}</NTag>
        <NTag v-if="beatGrid?.bpm" size="tiny" type="info" class="smh-mono">
          BPM {{ beatGrid.bpm }} · {{ beatGrid.beats_per_bar || 4 }}/4
        </NTag>
      </NSpace>
      <NSpace :size="8" wrap>
        <span v-for="item in legendItems" :key="item.inst" class="smh-legend">
          <span class="smh-dot" :style="{ background: item.color }" />
          <span class="smh-mono">{{ item.inst }}</span>
        </span>
      </NSpace>
    </NSpace>
    <div ref="wrapRef" class="smh-canvas-wrap">
      <canvas ref="canvasRef" class="smh-canvas" />
    </div>
  </div>
</template>

<style scoped>
.smh-live-roll {
  height: 100%;
  min-height: 0;
  display: flex;
  flex-direction: column;
  padding: 12px;
  border-radius: 10px;
  border: 1px solid var(--smh-border);
  background: var(--smh-surface);
  overflow: hidden;
}

.smh-live-header {
  flex: 0 0 auto;
  margin-bottom: 8px;
}

.smh-canvas-wrap {
  flex: 1 1 0;
  min-height: 140px;
  position: relative;
  overflow: hidden;
  border-radius: 6px;
}

.smh-canvas {
  width: 100%;
  height: 100%;
  display: block;
}

.smh-legend {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  font-size: 11px;
  color: var(--smh-text-muted);
}

.smh-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
}
</style>
