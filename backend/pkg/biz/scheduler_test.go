package biz

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type fakeTaskStore struct {
	mu    sync.Mutex
	tasks map[string]Task
}

func newFakeTaskStore() *fakeTaskStore {
	return &fakeTaskStore{tasks: make(map[string]Task)}
}

func (f *fakeTaskStore) List(context.Context, string) ([]Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]Task, 0, len(f.tasks))
	for _, t := range f.tasks {
		out = append(out, t)
	}
	return out, nil
}

func (f *fakeTaskStore) Get(_ context.Context, id string) (*Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	t, ok := f.tasks[id]
	if !ok {
		return nil, errors.New("not found")
	}
	cp := t
	return &cp, nil
}

func (f *fakeTaskStore) Create(_ context.Context, t *Task) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	now := time.Now()
	t.CreatedAt = now
	t.UpdatedAt = now
	f.tasks[t.ID] = *t
	return nil
}

func (f *fakeTaskStore) Update(_ context.Context, t *Task) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	t.UpdatedAt = time.Now()
	f.tasks[t.ID] = *t
	return nil
}

func (f *fakeTaskStore) Delete(_ context.Context, id string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.tasks, id)
	return nil
}

func (f *fakeTaskStore) MaxQueueOrder(context.Context) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	maxVal := 0
	for _, t := range f.tasks {
		if t.Status == TaskStatusQueued && t.QueueOrder != nil && *t.QueueOrder > maxVal {
			maxVal = *t.QueueOrder
		}
	}
	return maxVal, nil
}

func (f *fakeTaskStore) ReorderQueue(_ context.Context, queuedIDs []string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	for idx, id := range queuedIDs {
		t, ok := f.tasks[id]
		if !ok {
			return errors.New("not found")
		}
		if t.Status == TaskStatusRunning {
			return ErrCannotReorderRunning
		}
		if t.Status != TaskStatusQueued {
			continue
		}
		v := idx + 1
		t.QueueOrder = &v
		f.tasks[id] = t
	}
	return nil
}

func (f *fakeTaskStore) NextQueued(context.Context) (*Task, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var best *Task
	for _, t := range f.tasks {
		if t.Status != TaskStatusQueued {
			continue
		}
		cp := t
		if best == nil {
			best = &cp
			continue
		}
		bo := 1 << 30
		to := 1 << 30
		if best.QueueOrder != nil {
			bo = *best.QueueOrder
		}
		if cp.QueueOrder != nil {
			to = *cp.QueueOrder
		}
		if to < bo {
			best = &cp
		}
	}
	return best, nil
}

func (f *fakeTaskStore) RecoverInterrupted(context.Context) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	count := 0
	for id, t := range f.tasks {
		if t.Status == TaskStatusRunning {
			t.Status = TaskStatusDraft
			t.QueueOrder = nil
			t.Progress = 0
			t.StageText = "服务重启，已退回配置中"
			f.tasks[id] = t
			count++
		}
	}
	return count, nil
}

type blockingExecutor struct {
	mu           sync.Mutex
	active       int32
	maxActive    int32
	order        []string
	releaseFirst chan struct{}
	firstStarted chan struct{}
	once         sync.Once
}

func (b *blockingExecutor) Execute(ctx context.Context, task *Task, onProgress func(int, string)) error {
	cur := atomic.AddInt32(&b.active, 1)
	defer atomic.AddInt32(&b.active, -1)
	for {
		m := atomic.LoadInt32(&b.maxActive)
		if cur <= m || atomic.CompareAndSwapInt32(&b.maxActive, m, cur) {
			break
		}
	}
	b.mu.Lock()
	b.order = append(b.order, task.ID)
	idx := len(b.order)
	b.mu.Unlock()

	onProgress(50, "执行中")
	if idx == 1 && b.releaseFirst != nil {
		b.once.Do(func() { close(b.firstStarted) })
		select {
		case <-b.releaseFirst:
		case <-ctx.Done():
			return ctx.Err()
		}
	} else {
		time.Sleep(25 * time.Millisecond)
	}
	onProgress(100, "完成")
	return nil
}

func TestSchedulerStrictSerialAndStopNext(t *testing.T) {
	ctx := context.Background()
	store := newFakeTaskStore()
	exec := &blockingExecutor{
		releaseFirst: make(chan struct{}),
		firstStarted: make(chan struct{}),
	}
	outRoot := t.TempDir()
	sched := NewScheduler(store, exec, outRoot)
	defer sched.Close()

	for _, id := range []string{"t1", "t2", "t3"} {
		_ = store.Create(ctx, &Task{
			ID:        id,
			Name:      id,
			ModelID:   ModelDuET,
			Status:    TaskStatusDraft,
			OutputDir: filepath.Join(outRoot, id),
		})
	}

	if err := sched.Enqueue(ctx, "t1"); err != nil {
		t.Fatal(err)
	}
	<-exec.firstStarted

	// Enqueue t2 and t3 while t1 is running
	if err := sched.Enqueue(ctx, "t2"); err != nil {
		t.Fatal(err)
	}
	if err := sched.Enqueue(ctx, "t3"); err != nil {
		t.Fatal(err)
	}

	// Reordering running task must fail
	if err := sched.Reorder(ctx, []string{"t1", "t2"}); !errors.Is(err, ErrCannotReorderRunning) {
		t.Fatalf("expected ErrCannotReorderRunning, got %v", err)
	}

	// Swap queued order: t3 before t2
	if err := sched.Reorder(ctx, []string{"t3", "t2"}); err != nil {
		t.Fatalf("reorder failed: %v", err)
	}

	// Stop running t1 -> t1 reverts to draft, t3 auto-starts before t2
	if err := sched.Stop(ctx, "t1"); err != nil {
		t.Fatalf("stop t1 failed: %v", err)
	}

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		t1, _ := store.Get(ctx, "t1")
		t2, _ := store.Get(ctx, "t2")
		t3, _ := store.Get(ctx, "t3")
		if t1.Status == TaskStatusDraft && t2.Status == TaskStatusCompleted && t3.Status == TaskStatusCompleted {
			if atomic.LoadInt32(&exec.maxActive) != 1 {
				t.Fatalf("expected strict serial maxActive=1, got %d", exec.maxActive)
			}
			exec.mu.Lock()
			defer exec.mu.Unlock()
			if len(exec.order) != 3 || exec.order[0] != "t1" || exec.order[1] != "t3" || exec.order[2] != "t2" {
				t.Fatalf("unexpected execution order: %v", exec.order)
			}
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("timed out waiting for stop-and-next serial execution")
}

func TestSchedulerDeleteModesAndSafety(t *testing.T) {
	ctx := context.Background()
	store := newFakeTaskStore()
	outRoot := t.TempDir()
	sched := NewScheduler(store, &blockingExecutor{}, outRoot)
	defer sched.Close()

	dirKeep := filepath.Join(outRoot, "keep")
	dirDel := filepath.Join(outRoot, "del")
	_ = os.MkdirAll(dirKeep, 0o755)
	_ = os.MkdirAll(dirDel, 0o755)

	_ = store.Create(ctx, &Task{ID: "keep", Name: "keep", ModelID: ModelDuET, Status: TaskStatusCompleted, OutputDir: dirKeep})
	_ = store.Create(ctx, &Task{ID: "del", Name: "del", ModelID: ModelDuET, Status: TaskStatusCompleted, OutputDir: dirDel})

	if err := sched.Delete(ctx, "keep", false); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dirKeep); err != nil {
		t.Fatalf("expected dirKeep preserved when deleteFiles=false")
	}

	if err := sched.Delete(ctx, "del", true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(dirDel); !os.IsNotExist(err) {
		t.Fatalf("expected dirDel removed when deleteFiles=true")
	}
}

func TestSafeOutputDir(t *testing.T) {
	root := t.TempDir()
	d1 := SafeOutputDir(root, "月光奏鸣曲")
	if filepath.Base(d1) != "月光奏鸣曲" {
		t.Fatalf("unexpected dir: %s", d1)
	}
	_ = os.MkdirAll(d1, 0o755)
	d2 := SafeOutputDir(root, "月光奏鸣曲")
	if filepath.Base(d2) != "月光奏鸣曲_2" {
		t.Fatalf("expected collision suffix _2, got %s", d2)
	}
}
