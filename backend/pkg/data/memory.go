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

func (m *MemoryStore) Update(_ context.Context, t *biz.Task) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.tasks[t.ID]; !ok {
		return errors.New("task not found")
	}
	t.UpdatedAt = time.Now()
	// deep copy map via JSON for safety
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

func (m *MemoryStore) Delete(_ context.Context, id string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.tasks, id)
	return nil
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
