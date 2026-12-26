import type { ArtifactKind, ArtifactNode } from '../../api/client'

export function flattenArtifactFiles(nodes: ArtifactNode[]): ArtifactNode[] {
  const out: ArtifactNode[] = []
  for (const node of nodes) {
    if (node.is_dir) {
      if (node.children) {
        out.push(...flattenArtifactFiles(node.children))
      }
    } else {
      out.push(node)
    }
  }
  return out
}

const PREVIEW_PRIORITY: ArtifactKind[] = ['midi', 'pdf', 'musicxml', 'audio', 'json', 'csv', 'text', 'binary']

export function pickDefaultPreviewFile(nodes: ArtifactNode[]): ArtifactNode | null {
  const files = flattenArtifactFiles(nodes)
  if (files.length === 0) return null
  for (const kind of PREVIEW_PRIORITY) {
    const hit = files.find((f) => f.kind === kind)
    if (hit) return hit
  }
  return files[0]
}

export function formatFileSize(bytes: number): string {
  if (!bytes || bytes <= 0) return '0 B'
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  if (bytes < 1024 * 1024 * 1024) return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
  return `${(bytes / (1024 * 1024 * 1024)).toFixed(2)} GB`
}

const NOTE_NAMES = ['C', 'C#', 'D', 'D#', 'E', 'F', 'F#', 'G', 'G#', 'A', 'A#', 'B']

export function midiToNoteName(midi: number): string {
  const octave = Math.floor(midi / 12) - 1
  return `${NOTE_NAMES[((midi % 12) + 12) % 12]}${octave}`
}

export function midiToFreq(midi: number): number {
  return 440 * Math.pow(2, (midi - 69) / 12)
}
