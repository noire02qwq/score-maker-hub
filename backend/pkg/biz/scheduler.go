package biz

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

var (
	ErrCannotReorderRunning = errors.New("cannot reorder currently running task")
	ErrTaskRunning          = errors.New("cannot delete running task; stop it first")
	ErrInvalidTaskState     = errors.New("invalid task state for this action")
	ErrUnsafeOutputPath     = errors.New("output path is outside allowed root")
)

type TaskStore interface {
	List(ctx context.Context, statusFilter string) ([]Task, error)
	Get(ctx context.Context, id string) (*Task, error)
	Create(ctx context.Context, t *Task) error
	Update(ctx context.Context, t *Task) error
	Delete(ctx context.Context, id string) error
	MaxQueueOrder(ctx context.Context) (int, error)
	ReorderQueue(ctx context.Context, queuedIDs []string) error
	NextQueued(ctx context.Context) (*Task, error)
	RecoverInterrupted(ctx context.Context) (int, error)
}

type TaskExecutor interface {
	Execute(ctx context.Context, task *Task, onProgress func(progress int, stage string)) error
}

// StreamingExecutor 支持向 EventHub 推送实时音符/节拍事件。
type StreamingExecutor interface {
	ExecuteStream(ctx context.Context, task *Task, onProgress func(progress int, stage string), onEvent func(ev TaskEvent)) error
}

// MockExecutor 用于联调的可取消模拟执行器（MuScriptor 会推送示例实时音符块）。
type MockExecutor struct {
	StepDelay time.Duration
}

func (m *MockExecutor) Execute(ctx context.Context, task *Task, onProgress func(progress int, stage string)) error {
	return m.ExecuteStream(ctx, task, onProgress, nil)
}

func (m *MockExecutor) ExecuteStream(ctx context.Context, task *Task, onProgress func(progress int, stage string), onEvent func(ev TaskEvent)) error {
	delay := m.StepDelay
	if delay <= 0 {
		delay = 350 * time.Millisecond
	}
	steps := []struct {
		p     int
		stage string
	}{
		{15, "准备模型环境"},
		{45, "模拟音频分析与推理"},
		{80, "整理音符事件与元数据"},
		{100, "写入产物报告"},
	}

	// 若为 MuScriptor，先推送模拟实时音符块与节拍网格
	if task.ModelID == ModelMuScriptor && onEvent != nil {
		onEvent(TaskEvent{
			Type: "beat_grid",
			BeatGrid: map[string]any{
				"bpm":           120,
				"beats_per_bar": 4,
				"steady":        true,
			},
		})
	}

	sampleNotes := []struct {
		pitch int
		start float64
		end   float64
		inst  string
	}{
		{60, 0.0, 0.5, "acoustic_grand_piano"},
		{64, 0.25, 0.75, "acoustic_grand_piano"},
		{67, 0.5, 1.0, "acoustic_grand_piano"},
		{48, 0.0, 1.0, "electric_bass"},
		{72, 1.0, 1.5, "acoustic_grand_piano"},
		{67, 1.25, 1.75, "clean_electric_guitar"},
		{36, 0.0, 0.25, "drums"},
		{38, 0.5, 0.75, "drums"},
	}

	noteIdx := 0
	for si, s := range steps {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
			onProgress(s.p, s.stage)
			if task.ModelID == ModelMuScriptor && onEvent != nil && si < 3 {
				for k := 0; k < 2 && noteIdx < len(sampleNotes); k++ {
					n := sampleNotes[noteIdx]
					onEvent(TaskEvent{
						Type:       "note_start",
						Index:      noteIdx,
						Pitch:      n.pitch,
						StartTime:  n.start + float64(si)*1.2,
						Instrument: n.inst,
					})
					onEvent(TaskEvent{
						Type:            "note_end",
						StartEventIndex: noteIdx,
						EndTime:         n.end + float64(si)*1.2,
					})
					noteIdx++
				}
			}
		}
	}

	if task.OutputDir != "" {
		if err := os.MkdirAll(task.OutputDir, 0o755); err == nil {
			report := map[string]any{
				"task_id":   task.ID,
				"name":      task.Name,
				"model_id":  task.ModelID,
				"mock":      true,
				"timestamp": time.Now().Format(time.RFC3339),
			}
			if raw, err := json.MarshalIndent(report, "", "  "); err == nil {
				_ = os.WriteFile(filepath.Join(task.OutputDir, "report.json"), raw, 0o644)
			}
			exportNotes := make([]map[string]any, 0, len(sampleNotes))
			for i, n := range sampleNotes {
				exportNotes = append(exportNotes, map[string]any{
					"index":      i,
					"pitch":      n.pitch,
					"start":      n.start,
					"end":        n.end,
					"instrument": n.inst,
				})
			}
			if raw, err := json.MarshalIndent(exportNotes, "", "  "); err == nil {
				_ = os.WriteFile(filepath.Join(task.OutputDir, "notes.json"), raw, 0o644)
			}
			_ = os.WriteFile(filepath.Join(task.OutputDir, "transcription.mid"), sampleDemoMIDI(), 0o644)
		}
	}
	return nil
}

// sampleDemoMIDI 生成一段合法的最小标准 MIDI 文件（C4-E4-G4-C5 琶音），供 Mock 模式直接播放与卷帘预览。
func sampleDemoMIDI() []byte {
	// Format 0, 1 track, 480 ticks per quarter note
	track := []byte{
		0x00, 0xFF, 0x51, 0x03, 0x07, 0xA1, 0x20, // Tempo: 120 BPM
		0x00, 0x90, 60, 96, // C4 on
		0x83, 0x60, 0x80, 60, 0, // wait 480, C4 off
		0x00, 0x90, 64, 96, // E4 on
		0x83, 0x60, 0x80, 64, 0, // E4 off
		0x00, 0x90, 67, 96, // G4 on
		0x83, 0x60, 0x80, 67, 0, // G4 off
		0x00, 0x90, 72, 108, // C5 on
		0x87, 0x40, 0x80, 72, 0, // wait 960, C5 off
		0x00, 0xFF, 0x2F, 0x00, // End of track
	}
	header := []byte{
		'M', 'T', 'h', 'd', 0, 0, 0, 6, 0, 0, 0, 1, 0x01, 0xE0,
		'M', 'T', 'r', 'k', 0, 0, 0, byte(len(track)),
	}
	return append(header, track...)
}

type Scheduler struct {
	store       TaskStore
	exec        TaskExecutor
	events      *EventHub
	outputsRoot string

	mu            sync.Mutex
	runningID     string
	runningCancel context.CancelFunc
	closed        bool
	wg            sync.WaitGroup
}

func NewScheduler(store TaskStore, exec TaskExecutor, outputsRoot string) *Scheduler {
	if exec == nil {
		exec = &MockExecutor{}
	}
	return &Scheduler{
		store:       store,
		exec:        exec,
		events:      NewEventHub(),
		outputsRoot: outputsRoot,
	}
}

func (s *Scheduler) SetEventHub(hub *EventHub) {
	if hub != nil {
		s.events = hub
	}
}

func (s *Scheduler) Events() *EventHub {
	return s.events
}

func (s *Scheduler) Recover(ctx context.Context) (int, error) {
	return s.store.RecoverInterrupted(ctx)
}

func (s *Scheduler) Enqueue(ctx context.Context, id string) error {
	t, err := s.store.Get(ctx, id)
	if err != nil {
		return err
	}
	if t.Status == TaskStatusRunning || t.Status == TaskStatusQueued {
		return ErrInvalidTaskState
	}
	maxOrder, err := s.store.MaxQueueOrder(ctx)
	if err != nil {
		return err
	}
	nextOrder := maxOrder + 1
	t.Status = TaskStatusQueued
	t.QueueOrder = &nextOrder
	t.Progress = 0
	t.StageText = "排队等待执行"
	t.ErrorMessage = ""
	if err := s.store.Update(ctx, t); err != nil {
		return err
	}
	s.events.Clear(id)
	s.events.Publish(id, TaskEvent{Type: "status", Status: TaskStatusQueued, Progress: 0, Stage: t.StageText})
	s.triggerNext()
	return nil
}

func (s *Scheduler) Reorder(ctx context.Context, queuedIDs []string) error {
	return s.store.ReorderQueue(ctx, queuedIDs)
}

func (s *Scheduler) Stop(ctx context.Context, id string) error {
	t, err := s.store.Get(ctx, id)
	if err != nil {
		return err
	}
	switch t.Status {
	case TaskStatusQueued:
		t.Status = TaskStatusDraft
		t.QueueOrder = nil
		t.Progress = 0
		t.StageText = "已停止并退回配置中"
		if err := s.store.Update(ctx, t); err != nil {
			return err
		}
		s.events.Publish(id, TaskEvent{Type: "status", Status: TaskStatusDraft, Progress: 0, Stage: t.StageText})
		return nil

	case TaskStatusRunning:
		s.mu.Lock()
		isCurrent := s.runningID == id
		cancel := s.runningCancel
		s.mu.Unlock()
		if isCurrent && cancel != nil {
			cancel()
			return nil
		}
		t.Status = TaskStatusDraft
		t.QueueOrder = nil
		t.Progress = 0
		t.StageText = "已停止并退回配置中"
		if err := s.store.Update(ctx, t); err != nil {
			return err
		}
		s.events.Publish(id, TaskEvent{Type: "status", Status: TaskStatusDraft, Progress: 0, Stage: t.StageText})
		s.triggerNext()
		return nil

	default:
		return ErrInvalidTaskState
	}
}

func (s *Scheduler) Delete(ctx context.Context, id string, deleteFiles bool) error {
	t, err := s.store.Get(ctx, id)
	if err != nil {
		return err
	}
	if t.Status == TaskStatusRunning {
		return ErrTaskRunning
	}
	if deleteFiles && t.OutputDir != "" {
		if err := s.safeRemoveDir(t.OutputDir); err != nil {
			return err
		}
	}
	s.events.Clear(id)
	return s.store.Delete(ctx, id)
}

func (s *Scheduler) safeRemoveDir(target string) error {
	if s.outputsRoot == "" {
		return os.RemoveAll(target)
	}
	absRoot, err := filepath.Abs(filepath.Clean(s.outputsRoot))
	if err != nil {
		return err
	}
	absTarget, err := filepath.Abs(filepath.Clean(target))
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(absRoot, absTarget)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return fmt.Errorf("%w: %s", ErrUnsafeOutputPath, target)
	}
	return os.RemoveAll(absTarget)
}

func (s *Scheduler) triggerNext() {
	s.mu.Lock()
	if s.closed || s.runningID != "" {
		s.mu.Unlock()
		return
	}
	ctx := context.Background()
	next, err := s.store.NextQueued(ctx)
	if err != nil || next == nil {
		s.mu.Unlock()
		return
	}

	now := time.Now()
	next.Status = TaskStatusRunning
	next.QueueOrder = nil
	next.Progress = 0
	next.StageText = "正在启动"
	next.ErrorMessage = ""
	next.StartedAt = &now
	next.FinishedAt = nil
	if err := s.store.Update(ctx, next); err != nil {
		s.mu.Unlock()
		return
	}

	runCtx, cancel := context.WithCancel(context.Background())
	s.runningID = next.ID
	s.runningCancel = cancel
	s.wg.Add(1)
	s.mu.Unlock()

	s.events.Publish(next.ID, TaskEvent{Type: "status", Status: TaskStatusRunning, Progress: 0, Stage: next.StageText})
	go s.runTask(runCtx, next)
}

func (s *Scheduler) runTask(ctx context.Context, task *Task) {
	defer s.wg.Done()
	start := time.Now()

	onProgress := func(progress int, stage string) {
		if ctx.Err() != nil {
			return
		}
		if cur, err := s.store.Get(context.Background(), task.ID); err == nil && cur.Status == TaskStatusRunning {
			cur.Progress = progress
			cur.StageText = stage
			_ = s.store.Update(context.Background(), cur)
		}
		s.events.Publish(task.ID, TaskEvent{
			Type:     "progress",
			Status:   TaskStatusRunning,
			Progress: progress,
			Stage:    stage,
		})
	}

	onEvent := func(ev TaskEvent) {
		if ctx.Err() != nil {
			return
		}
		s.events.Publish(task.ID, ev)
	}

	var err error
	if se, ok := s.exec.(StreamingExecutor); ok {
		err = se.ExecuteStream(ctx, task, onProgress, onEvent)
	} else {
		err = s.exec.Execute(ctx, task, onProgress)
	}

	bg := context.Background()
	cur, getErr := s.store.Get(bg, task.ID)
	if getErr == nil {
		if ctx.Err() != nil || errors.Is(err, context.Canceled) {
			cur.Status = TaskStatusDraft
			cur.QueueOrder = nil
			cur.Progress = 0
			cur.StageText = "已停止并退回配置中"
			cur.ErrorMessage = ""
			s.events.Publish(task.ID, TaskEvent{Type: "status", Status: TaskStatusDraft, Progress: 0, Stage: cur.StageText})
		} else if err != nil {
			fin := time.Now()
			dur := time.Since(start).Milliseconds()
			cur.Status = TaskStatusFailed
			cur.QueueOrder = nil
			cur.ErrorMessage = err.Error()
			cur.StageText = "运行失败"
			cur.FinishedAt = &fin
			cur.DurationMs = &dur
			s.events.Publish(task.ID, TaskEvent{Type: "error", Status: TaskStatusFailed, Stage: cur.StageText, Error: cur.ErrorMessage})
		} else {
			fin := time.Now()
			dur := time.Since(start).Milliseconds()
			cur.Status = TaskStatusCompleted
			cur.QueueOrder = nil
			cur.Progress = 100
			cur.StageText = "已完成"
			cur.FinishedAt = &fin
			cur.DurationMs = &dur
			s.events.Publish(task.ID, TaskEvent{Type: "complete", Status: TaskStatusCompleted, Progress: 100, Stage: cur.StageText})
		}
		_ = s.store.Update(bg, cur)
	}

	s.mu.Lock()
	if s.runningID == task.ID {
		s.runningID = ""
		s.runningCancel = nil
	}
	s.mu.Unlock()

	s.triggerNext()
}

func (s *Scheduler) Close() {
	s.mu.Lock()
	s.closed = true
	cancel := s.runningCancel
	s.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	s.wg.Wait()
}
