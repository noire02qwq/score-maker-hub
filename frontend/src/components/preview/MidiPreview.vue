<script setup lang="ts">
import { PauseOutline, PlayOutline, StopOutline } from '@vicons/ionicons5'
import { Midi } from '@tonejs/midi'
import {
  NAlert,
  NButton,
  NCheckbox,
  NIcon,
  NSelect,
  NSlider,
  NSpace,
  NSpin,
  NTag,
} from 'naive-ui'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useThemeStore } from '../../stores/theme'
import { midiToFreq, midiToNoteName } from './previewUtils'

const { t } = useI18n()

interface RollNote {
  midi: number
  time: number
  duration: number
  velocity: number
  trackIndex: number
}

interface TrackInfo {
  index: number
  name: string
  noteCount: number
  muted: boolean
}

const props = defineProps<{
  url: string
  filename: string
}>()

const themeStore = useThemeStore()
const canvasWrapRef = ref<HTMLDivElement | null>(null)
const canvasRef = ref<HTMLCanvasElement | null>(null)
let resizeObserver: ResizeObserver | null = null
const loading = ref(false)
const error = ref('')
const duration = ref(0)
const currentTime = ref(0)
const playing = ref(false)
const speed = ref(1)
const notes = ref<RollNote[]>([])
const tracks = ref<TrackInfo[]>([])
const hovered = ref<RollNote | null>(null)

const TRACK_COLORS = ['#C8102E', '#2998FF', '#10B981', '#D97706', '#A855F7', '#F97316']
const speedOptions = [
  { label: '0.5x', value: 0.5 },
  { label: '0.75x', value: 0.75 },
  { label: '1.0x', value: 1 },
  { label: '1.25x', value: 1.25 },
  { label: '1.5x', value: 1.5 },
]

let audioCtx: AudioContext | null = null
let activeNodes: OscillatorNode[] = []
let rafId: number | null = null
let startWallMs = 0
let startOffsetSec = 0

function getAudioCtx(): AudioContext {
  if (!audioCtx) {
    const Ctx = window.AudioContext || (window as unknown as { webkitAudioContext: typeof AudioContext }).webkitAudioContext
    audioCtx = new Ctx()
  }
  if (audioCtx.state === 'suspended') {
    void audioCtx.resume()
  }
  return audioCtx
}

function triggerTone(ctx: AudioContext, freq: number, when: number, dur: number, vel: number) {
  const osc1 = ctx.createOscillator()
  const osc2 = ctx.createOscillator()
  const gain = ctx.createGain()
  osc1.type = 'triangle'
  osc2.type = 'sine'
  osc1.frequency.setValueAtTime(freq, when)
  osc2.frequency.setValueAtTime(freq * 2, when)
  const peak = Math.max(0.03, Math.min(0.2, vel * 0.16))
  gain.gain.setValueAtTime(0.0001, when)
  gain.gain.exponentialRampToValueAtTime(peak, when + 0.01)
  gain.gain.exponentialRampToValueAtTime(0.0001, when + Math.max(0.12, dur))
  osc1.connect(gain)
  osc2.connect(gain)
  gain.connect(ctx.destination)
  osc1.start(when)
  osc2.start(when)
  osc1.stop(when + Math.max(0.15, dur + 0.05))
  osc2.stop(when + Math.max(0.15, dur + 0.05))
  activeNodes.push(osc1, osc2)
}

function stopAudioNodes() {
  for (const osc of activeNodes) {
    try {
      osc.stop()
    } catch {
      // already stopped
    }
  }
  activeNodes = []
  if (rafId !== null) {
    cancelAnimationFrame(rafId)
    rafId = null
  }
  playing.value = false
}

function auditionSingle(midi: number) {
  const ctx = getAudioCtx()
  triggerTone(ctx, midiToFreq(midi), ctx.currentTime, 0.65, 0.85)
}

function startPlayback(fromSec = currentTime.value) {
  if (notes.value.length === 0) return
  stopAudioNodes()
  const ctx = getAudioCtx()
  const mutedSet = new Set(tracks.value.filter((t) => t.muted).map((t) => t.index))
  const rate = speed.value
  const now = ctx.currentTime

  for (const n of notes.value) {
    if (mutedSet.has(n.trackIndex)) continue
    if (n.time + n.duration < fromSec) continue
    const relStart = Math.max(0, (n.time - fromSec) / rate)
    const relDur = Math.max(0.08, n.duration / rate)
    triggerTone(ctx, midiToFreq(n.midi), now + relStart, relDur, n.velocity)
  }

  startWallMs = performance.now()
  startOffsetSec = fromSec
  playing.value = true

  const tick = () => {
    if (!playing.value) return
    const elapsed = ((performance.now() - startWallMs) / 1000) * rate
    const pos = startOffsetSec + elapsed
    if (pos >= duration.value) {
      currentTime.value = duration.value
      stopAudioNodes()
      draw()
      return
    }
    currentTime.value = pos
    draw()
    rafId = requestAnimationFrame(tick)
  }
  rafId = requestAnimationFrame(tick)
}

function togglePlay() {
  if (playing.value) {
    const pos = currentTime.value
    stopAudioNodes()
    currentTime.value = pos
    draw()
  } else {
    const from = currentTime.value >= duration.value ? 0 : currentTime.value
    startPlayback(from)
  }
}

function stopPlayback() {
  stopAudioNodes()
  currentTime.value = 0
  draw()
}

function handleSeek(val: number) {
  const wasPlaying = playing.value
  stopAudioNodes()
  currentTime.value = val
  draw()
  if (wasPlaying) startPlayback(val)
}

function formatTime(sec: number): string {
  const m = Math.floor(sec / 60)
  const s = Math.floor(sec % 60)
  return `${m}:${String(s).padStart(2, '0')}`
}

const range = computed(() => {
  if (notes.value.length === 0) return { minPitch: 48, maxPitch: 84, end: 1 }
  return {
    minPitch: Math.min(...notes.value.map((n) => n.midi)) - 2,
    maxPitch: Math.max(...notes.value.map((n) => n.midi)) + 2,
    end: Math.max(duration.value, 0.5),
  }
})

function draw() {
  const canvas = canvasRef.value
  const wrap = canvasWrapRef.value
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
  ctx.fillStyle = isDark ? '#0B0D11' : '#F5F5F4'
  ctx.fillRect(0, 0, W, H)

  const { minPitch, maxPitch, end } = range.value
  const rows = Math.max(1, maxPitch - minPitch + 1)
  const rowH = H / rows

  for (let p = minPitch; p <= maxPitch; p++) {
    const y = (maxPitch - p) * rowH
    const black = [1, 3, 6, 8, 10].includes(p % 12)
    ctx.fillStyle = isDark ? (black ? '#0F131B' : '#131720') : black ? '#EBEBEB' : '#FFFFFF'
    ctx.fillRect(0, y, W, rowH)
    if (p % 12 === 0) {
      ctx.strokeStyle = isDark ? 'rgba(41,152,255,0.2)' : 'rgba(200,16,46,0.16)'
      ctx.beginPath()
      ctx.moveTo(0, y)
      ctx.lineTo(W, y)
      ctx.stroke()
    }
  }

  const mutedSet = new Set(tracks.value.filter((t) => t.muted).map((t) => t.index))
  for (const n of notes.value) {
    const x = (n.time / end) * W
    const w = Math.max(3, (n.duration / end) * W - 1)
    const y = (maxPitch - n.midi) * rowH
    ctx.fillStyle = TRACK_COLORS[n.trackIndex % TRACK_COLORS.length]
    ctx.globalAlpha = mutedSet.has(n.trackIndex) ? 0.2 : 0.88
    ctx.fillRect(x, y, w, Math.max(2.6, rowH * 0.8))
    ctx.globalAlpha = 1
  }

  // Playhead cursor
  const px = (currentTime.value / end) * W
  ctx.strokeStyle = isDark ? '#2998FF' : '#C8102E'
  ctx.lineWidth = 2
  ctx.beginPath()
  ctx.moveTo(px, 0)
  ctx.lineTo(px, H)
  ctx.stroke()
  ctx.lineWidth = 1
}

function handleCanvasMove(ev: MouseEvent) {
  const canvas = canvasRef.value
  if (!canvas || notes.value.length === 0) return
  const rect = canvas.getBoundingClientRect()
  const x = ev.clientX - rect.left
  const y = ev.clientY - rect.top
  const { minPitch, maxPitch, end } = range.value
  const rowH = rect.height / Math.max(1, maxPitch - minPitch + 1)
  const pitch = Math.round(maxPitch - y / rowH)
  const t = (x / rect.width) * end
  hovered.value = notes.value.find((n) => n.midi === pitch && t >= n.time && t <= n.time + n.duration) ?? null
  canvas.style.cursor = hovered.value ? 'pointer' : 'default'
}

function handleCanvasClick() {
  if (hovered.value) auditionSingle(hovered.value.midi)
}

async function loadMidi() {
  stopPlayback()
  loading.value = true
  error.value = ''
  notes.value = []
  tracks.value = []
  try {
    const resp = await fetch(props.url)
    if (!resp.ok) throw new Error(`HTTP ${resp.status}`)
    const buf = await resp.arrayBuffer()
    const midi = new Midi(buf)
    const parsedNotes: RollNote[] = []
    const parsedTracks: TrackInfo[] = []
    midi.tracks.forEach((tr, ti) => {
      if (tr.notes.length === 0) return
      parsedTracks.push({
        index: ti,
        name: tr.name || `Track ${ti + 1}`,
        noteCount: tr.notes.length,
        muted: false,
      })
      for (const n of tr.notes) {
        parsedNotes.push({
          midi: n.midi,
          time: n.time,
          duration: Math.max(0.05, n.duration),
          velocity: n.velocity,
          trackIndex: ti,
        })
      }
    })
    notes.value = parsedNotes
    tracks.value = parsedTracks
    duration.value = Math.max(
      midi.duration || 0,
      ...parsedNotes.map((n) => n.time + n.duration),
      0.5,
    )
    draw()
  } catch (e) {
    error.value = e instanceof Error ? e.message : t('preview.midiParseFailed')
  } finally {
    loading.value = false
  }
}

watch(() => props.url, loadMidi)
watch(() => themeStore.isDark, draw)
onMounted(() => {
  void loadMidi()
  if (canvasWrapRef.value && typeof ResizeObserver !== 'undefined') {
    resizeObserver = new ResizeObserver(() => draw())
    resizeObserver.observe(canvasWrapRef.value)
  }
})
onBeforeUnmount(() => {
  resizeObserver?.disconnect()
  resizeObserver = null
  stopAudioNodes()
  if (audioCtx) {
    void audioCtx.close()
    audioCtx = null
  }
})
</script>

<template>
  <div class="smh-midi-fit">
    <NSpace align="center" justify="space-between" wrap style="flex: 0 0 auto">
      <NSpace align="center" :size="8">
        <NButton type="primary" size="small" :disabled="notes.length === 0" @click="togglePlay">
          <template #icon>
            <NIcon><PauseOutline v-if="playing" /><PlayOutline v-else /></NIcon>
          </template>
          {{ playing ? t('preview.midiPause') : t('preview.midiPlay') }}
        </NButton>
        <NButton size="small" secondary :disabled="currentTime === 0 && !playing" @click="stopPlayback">
          <template #icon><NIcon><StopOutline /></NIcon></template>
          {{ t('preview.midiStop') }}
        </NButton>
        <NSelect v-model:value="speed" :options="speedOptions" size="small" style="width: 84px" />
        <span class="smh-mono" style="font-size: 12px; color: var(--smh-text-muted)">
          {{ formatTime(currentTime) }} / {{ formatTime(duration) }}
        </span>
      </NSpace>
      <NSpace align="center" :size="8">
        <NTag size="small" :bordered="false" class="smh-mono">{{ filename }}</NTag>
        <NTag v-if="hovered" size="small" type="info" class="smh-mono">
          {{ midiToNoteName(hovered.midi) }} · {{ hovered.duration.toFixed(2) }}s
        </NTag>
      </NSpace>
    </NSpace>

    <NSlider
      :value="currentTime"
      :min="0"
      :max="Math.max(duration, 0.5)"
      :step="0.05"
      :tooltip="false"
      style="flex: 0 0 auto"
      @update:value="handleSeek"
    />

    <NAlert v-if="error" type="error" :bordered="false" style="flex: 0 0 auto">{{ error }}</NAlert>

    <NSpin :show="loading" class="smh-roll-spin">
      <div ref="canvasWrapRef" class="smh-roll-wrap">
        <canvas
          ref="canvasRef"
          class="smh-roll-canvas"
          @mousemove="handleCanvasMove"
          @mouseleave="hovered = null"
          @click="handleCanvasClick"
        />
      </div>
    </NSpin>

    <NSpace v-if="tracks.length > 0" :size="12" wrap align="center" style="flex: 0 0 auto">
      <span style="font-size: 12px; color: var(--smh-text-muted)">{{ t('preview.midiTracksLabel') }}</span>
      <NCheckbox
        v-for="tr in tracks"
        :key="tr.index"
        :checked="!tr.muted"
        @update:checked="
          (v) => {
            tr.muted = !v
            draw()
          }
        "
      >
        <span class="smh-track-dot" :style="{ background: TRACK_COLORS[tr.index % TRACK_COLORS.length] }" />
        {{ tr.name }} ({{ tr.noteCount }})
      </NCheckbox>
    </NSpace>
  </div>
</template>

<style scoped>
.smh-midi-fit {
  flex: 1 1 0;
  height: 100%;
  min-height: 0;
  display: flex;
  flex-direction: column;
  gap: 10px;
  overflow: hidden;
}

.smh-roll-spin {
  flex: 1 1 0;
  min-height: 140px;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.smh-roll-spin :deep(.n-spin-container),
.smh-roll-spin :deep(.n-spin-content) {
  flex: 1 1 0;
  min-height: 0;
  height: 100%;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.smh-roll-wrap {
  flex: 1 1 0;
  min-height: 140px;
  width: 100%;
  overflow: hidden;
  border-radius: 8px;
  border: 1px solid var(--smh-border);
}

.smh-roll-canvas {
  width: 100%;
  height: 100%;
  display: block;
}

.smh-track-dot {
  display: inline-block;
  width: 8px;
  height: 8px;
  border-radius: 50%;
  margin-right: 4px;
}
</style>
