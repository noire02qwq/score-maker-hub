package data

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"sort"
	"sync"
	"time"

	"github.com/noire02qwq/score-maker-hub/backend/pkg/biz"
)

type MemoryStore struct {
	mu       sync.RWMutex
	tasks    map[string]biz.Task
	settings map[string]string
}

func NewMemoryStore(defaultOutputDir, hfEndpoint, hfToken string) *MemoryStore {
	return &MemoryStore{
		tasks: make(map[string]biz.Task),
		settings: map[string]string{
			biz.SettingTheme:            biz.ThemeNordStage,
			biz.SettingLocale:           biz.LocaleZhCN,
			biz.SettingHFEndpoint:       hfEndpoint,
			biz.SettingHFToken:          hfToken,
			biz.SettingDefaultOutputDir: defaultOutputDir,
		},
	}
}

func (m *MemoryStore) Mode() string { return "memory" }

func (m *MemoryStore) Ping(context.Context) error { return nil }

func (m *MemoryStore) List(_ context.Context, statusFilter string) ([]biz.Task, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]biz.Task, 0, len(m.tasks))
	for _, t := range m.tasks {
		if statusFilter != "" && string(t.Status) != statusFilter {
			continue
		}
		out = append(out, t)
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt.After(out[j].CreatedAt)
	})
	return out, nil
}

func (m *MemoryStore) ListByTab(_ context.Context, tab string) ([]biz.Task, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]biz.Task, 0, len(m.tasks))
	for _, t := range m.tasks {
		switch tab {
		case biz.TaskTabDraft:
			if t.Status != biz.TaskStatusDraft {
				continue
			}
		case biz.TaskTabQueue:
			if t.Status != biz.TaskStatusRunning && t.Status != biz.TaskStatusQueued {
				continue
			}
		case biz.TaskTabCompleted:
			if t.Status != biz.TaskStatusCompleted && t.Status != biz.TaskStatusFailed {
				continue
			}
		}
		out = append(out, t)
	}
	if tab == biz.TaskTabQueue {
		sort.Slice(out, func(i, j int) bool {
			ri := out[i].Status == biz.TaskStatusRunning
			rj := out[j].Status == biz.TaskStatusRunning
			if ri != rj {
				return ri
			}
			oi := 1 << 30
			oj := 1 << 30
			if out[i].QueueOrder != nil {
				oi = *out[i].QueueOrder
			}
			if out[j].QueueOrder != nil {
				oj = *out[j].QueueOrder
			}
			if oi != oj {
				return oi < oj
			}
			return out[i].CreatedAt.Before(out[j].CreatedAt)
		})
	} else {
		sort.Slice(out, func(i, j int) bool {
			return out[i].UpdatedAt.After(out[j].UpdatedAt)
		})
	}
	return out, nil
}

func (m *MemoryStore) Counts(_ context.Context) (biz.DashboardCounts, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var c biz.DashboardCounts
	for _, t := range m.tasks {
		c.All++
		switch t.Status {
		case biz.TaskStatusDraft:
			c.Draft++
		case biz.TaskStatusQueued, biz.TaskStatusRunning:
			c.Queue++
		case biz.TaskStatusCompleted, biz.TaskStatusFailed:
			c.Completed++
		}
	}
	return c, nil
}

func (m *MemoryStore) Get(_ context.Context, id string) (*biz.Task, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	t, ok := m.tasks[id]
	if !ok {
		return nil, sql.ErrNoRows
	}
	cp := t
	return &cp, nil
}

func (m *MemoryStore) Create(_ context.Context, t *biz.Task) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	now := time.Now()
	t.CreatedAt = now
	t.UpdatedAt = now
	m.tasks[t.ID] = *t
	return nil
}

func (m *MemoryStore) Update(_ context.Context, t *Task) error {
	return m.updateTask(t)
}

func (m *MemoryStore) updateTask(t *biz.Task) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.tasks[t.ID]; !ok {
		return errors.New("task not found")
	}
	t.UpdatedAt = time.Now()
	if t.ModelConfig != nil {
		if raw, err := json.Marshal(t.ModelConfig); err == nil {
			var cp map[string]any
			if err := json.Unmarshal(raw, &cp); err == nil {
				t.ModelConfig = cp
			}
		}
	}
	m.tasks[t.ID] = *t
	return nil
}

type Task = biz.Task

func (m *MemoryStore) Delete(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.tasks, id)
	return nil
}

func (m *MemoryStore) MaxQueueOrder(_ context.Context) (int, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	maxVal := 0
	for _, t := range m.tasks {
		if t.Status == biz.TaskStatusQueued && t.QueueOrder != nil && *t.QueueOrder > maxVal {
			maxVal = *t.QueueOrder
		}
	}
	return maxVal, nil
}

func (m *MemoryStore) ReorderQueue(_ context.Context, queuedIDs []string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, id := range queuedIDs {
		t, ok := m.tasks[id]
		if !ok {
			return sql.ErrNoRows
		}
		if t.Status == biz.TaskStatusRunning {
			return biz.ErrCannotReorderRunning
		}
	}
	order := 1
	for _, id := range queuedIDs {
		t := m.tasks[id]
		if t.Status != biz.TaskStatusQueued {
			continue
		}
		v := order
		t.QueueOrder = &v
		t.UpdatedAt = time.Now()
		m.tasks[id] = t
		order++
	}
	return nil
}

func (m *MemoryStore) NextQueued(_ context.Context) (*biz.Task, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	var best *biz.Task
	for _, t := range m.tasks {
		if t.Status != biz.TaskStatusQueued {
			continue
		}
		cp := t
		if best == nil {
			best = &cp
			continue
		}
		bo, to := 1<<30, 1<<30
		if best.QueueOrder != nil {
			bo = *best.QueueOrder
		}
		if cp.QueueOrder != nil {
			to = *cp.QueueOrder
		}
		if to < bo || (to == bo && cp.CreatedAt.Before(best.CreatedAt)) {
			best = &cp
		}
	}
	return best, nil
}

func (m *MemoryStore) RecoverInterrupted(_ context.Context) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	n := 0
	for id, t := range m.tasks {
		if t.Status == biz.TaskStatusRunning {
			t.Status = biz.TaskStatusDraft
			t.QueueOrder = nil
			t.Progress = 0
			t.StageText = "服务重启，已退回配置中"
			t.UpdatedAt = time.Now()
			m.tasks[id] = t
			n++
		}
	}
	return n, nil
}

func (m *MemoryStore) GetAll(_ context.Context) (map[string]string, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	cp := make(map[string]string, len(m.settings))
	for k, v := range m.settings {
		cp[k] = v
	}
	return cp, nil
}

func (m *MemoryStore) Set(_ context.Context, key, value string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.settings[key] = value
	return nil
}
