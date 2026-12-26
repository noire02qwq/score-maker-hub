import { describe, expect, it } from 'vitest'
import type { ArtifactNode } from '../../api/client'
import {
  flattenArtifactFiles,
  formatFileSize,
  midiToFreq,
  midiToNoteName,
  pickDefaultPreviewFile,
} from './previewUtils'

const sampleTree: ArtifactNode[] = [
  {
    name: 'parts',
    path: 'parts',
    is_dir: true,
    size: 2048,
    kind: 'dir',
    children: [
      { name: 'piano.pdf', path: 'parts/piano.pdf', is_dir: false, size: 2048, kind: 'pdf' },
    ],
  },
  { name: 'report.json', path: 'report.json', is_dir: false, size: 256, kind: 'json' },
  { name: 'transcription.mid', path: 'transcription.mid', is_dir: false, size: 1024, kind: 'midi' },
]

describe('previewUtils', () => {
  it('flattens nested artifact tree to leaf files', () => {
    const files = flattenArtifactFiles(sampleTree)
    expect(files.map((f) => f.path)).toEqual(['parts/piano.pdf', 'report.json', 'transcription.mid'])
  })

  it('picks default preview file by priority (midi > pdf > musicxml > audio > json)', () => {
    expect(pickDefaultPreviewFile(sampleTree)?.path).toBe('transcription.mid')
    expect(pickDefaultPreviewFile([sampleTree[0], sampleTree[1]])?.path).toBe('parts/piano.pdf')
    expect(pickDefaultPreviewFile([sampleTree[1]])?.path).toBe('report.json')
    expect(pickDefaultPreviewFile([])).toBeNull()
  })

  it('formats file sizes cleanly', () => {
    expect(formatFileSize(0)).toBe('0 B')
    expect(formatFileSize(512)).toBe('512 B')
    expect(formatFileSize(1536)).toBe('1.5 KB')
    expect(formatFileSize(2 * 1024 * 1024)).toBe('2.0 MB')
  })

  it('converts midi pitch to note name and frequency', () => {
    expect(midiToNoteName(60)).toBe('C4')
    expect(midiToNoteName(69)).toBe('A4')
    expect(midiToFreq(69)).toBeCloseTo(440, 4)
  })
})
