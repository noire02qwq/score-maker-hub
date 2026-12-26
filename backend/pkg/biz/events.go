package biz

import (
	"sync"
	"time"
)

type TaskEvent struct {
	Type            string         `json:"type"` // status | progress | note_start | note_end | beat_grid | complete | error
	TaskID          string         `json:"task_id"`
	Status          TaskStatus     `json:"status,omitempty"`
	Progress        int            `json:"progress,omitempty"`
	Stage           string         `json:"stage,omitempty"`
	Index           int            `json:"index,omitempty"`
	Pitch           int            `json:"pitch,omitempty"`
	StartTime       float64        `json:"start_time,omitempty"`
	EndTime         float64        `json:"end_time,omitempty"`
	StartEventIndex int            `json:"start_event_index,omitempty"`
	Instrument      string         `json:"instrument,omitempty"`
	BeatGrid        map[string]any `json:"beat_grid,omitempty"`
	Error           string         `json:"error,omitempty"`
	Timestamp       string         `json:"timestamp"`
}

const maxHistoryEvents = 2500

type EventHub struct {
	mu      sync.RWMutex
	history map[string][]TaskEvent
	subs    map[string]map[chan TaskEvent]struct{}
}

func NewEventHub() *EventHub {
	return &EventHub{
		history: make(map[string][]TaskEvent),
		subs:    make(map[string]map[chan TaskEvent]struct{}),
	}
}

func (h *EventHub) Publish(taskID string, ev TaskEvent) {
	ev.TaskID = taskID
	if ev.Timestamp == "" {
		ev.Timestamp = time.Now().UTC().Format(time.RFC3339Nano)
	}

	h.mu.Lock()
	hist := append(h.history[taskID], ev)
	if len(hist) > maxHistoryEvents {
		hist = hist[len(hist)-maxHistoryEvents:]
	}
	h.history[taskID] = hist

	var targets []chan TaskEvent
	for ch := range h.subs[taskID] {
		targets = append(targets, ch)
	}
	h.mu.Unlock()

	for _, ch := range targets {
		select {
		case ch <- ev:
		default:
			// slow consumer drop prevents blocking scheduler
		}
	}
}

func (h *EventHub) Subscribe(taskID string) ([]TaskEvent, <-chan TaskEvent, func()) {
	ch := make(chan TaskEvent, 128)
	h.mu.Lock()
	histCopy := make([]TaskEvent, len(h.history[taskID]))
	copy(histCopy, h.history[taskID])
	if h.subs[taskID] == nil {
		h.subs[taskID] = make(map[chan TaskEvent]struct{})
	}
	h.subs[taskID][ch] = struct{}{}
	h.mu.Unlock()

	unsub := func() {
		h.mu.Lock()
		if set, ok := h.subs[taskID]; ok {
			delete(set, ch)
			if len(set) == 0 {
				delete(h.subs, taskID)
			}
		}
		h.mu.Unlock()
	}
	return histCopy, ch, unsub
}

func (h *EventHub) Clear(taskID string) {
	h.mu.Lock()
	delete(h.history, taskID)
	h.mu.Unlock()
}

type InstrumentItem struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

type InstrumentGroup struct {
	Name  string           `json:"name"`
	Items []InstrumentItem `json:"items"`
}

// MuScriptorInstrumentGroups 返回按乐器家族分组的 MuScriptor 可约束乐器清单。
func MuScriptorInstrumentGroups() []InstrumentGroup {
	return []InstrumentGroup{
		{
			Name: "键盘",
			Items: []InstrumentItem{
				{ID: "acoustic_grand_piano", Label: "三角钢琴"},
				{ID: "electric_piano", Label: "电钢琴"},
				{ID: "organ", Label: "管风琴 / 电风琴"},
			},
		},
		{
			Name: "吉他与贝斯",
			Items: []InstrumentItem{
				{ID: "acoustic_guitar", Label: "原声吉他"},
				{ID: "clean_electric_guitar", Label: "清音电吉他"},
				{ID: "distorted_electric_guitar", Label: "失真电吉他"},
				{ID: "acoustic_bass", Label: "原声贝斯"},
				{ID: "electric_bass", Label: "电贝斯"},
			},
		},
		{
			Name: "人声与弦乐",
			Items: []InstrumentItem{
				{ID: "vocals", Label: "人声旋律"},
				{ID: "violin", Label: "小提琴"},
				{ID: "cello", Label: "大提琴"},
				{ID: "strings", Label: "弦乐合奏"},
			},
		},
		{
			Name: "管乐与合成器",
			Items: []InstrumentItem{
				{ID: "flute", Label: "长笛"},
				{ID: "saxophone", Label: "萨克斯"},
				{ID: "trumpet", Label: "小号"},
				{ID: "synth_lead", Label: "合成主音"},
				{ID: "synth_pad", Label: "合成铺底"},
			},
		},
		{
			Name: "打击乐",
			Items: []InstrumentItem{
				{ID: "drums", Label: "架子鼓"},
			},
		},
	}
}
