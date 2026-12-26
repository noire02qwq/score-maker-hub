package biz

import (
	"testing"
	"time"
)

func TestEventHubReplayAndLiveDelivery(t *testing.T) {
	hub := NewEventHub()
	hub.Publish("t1", TaskEvent{Type: "progress", Progress: 20, Stage: "加载模型"})
	hub.Publish("t1", TaskEvent{Type: "note_start", Index: 1, Pitch: 60, StartTime: 0.5, Instrument: "acoustic_grand_piano"})

	history, ch, unsub := hub.Subscribe("t1")
	defer unsub()

	if len(history) != 2 {
		t.Fatalf("expected 2 replayed events, got %d", len(history))
	}
	if history[1].Pitch != 60 {
		t.Fatalf("expected replayed pitch 60, got %d", history[1].Pitch)
	}

	hub.Publish("t1", TaskEvent{Type: "note_end", StartEventIndex: 1, EndTime: 1.2})
	select {
	case ev := <-ch:
		if ev.Type != "note_end" || ev.StartEventIndex != 1 {
			t.Fatalf("unexpected live event: %+v", ev)
		}
	case <-time.After(1 * time.Second):
		t.Fatalf("timed out waiting for live event")
	}

	hub.Clear("t1")
	histAfter, _, unsub2 := hub.Subscribe("t1")
	defer unsub2()
	if len(histAfter) != 0 {
		t.Fatalf("expected empty history after Clear, got %d", len(histAfter))
	}
}

func TestMuScriptorInstrumentGroups(t *testing.T) {
	groups := MuScriptorInstrumentGroups()
	if len(groups) < 4 {
		t.Fatalf("expected at least 4 instrument groups, got %d", len(groups))
	}
	foundPiano := false
	for _, g := range groups {
		for _, item := range g.Items {
			if item.ID == "acoustic_grand_piano" {
				foundPiano = true
			}
		}
	}
	if !foundPiano {
		t.Fatalf("expected acoustic_grand_piano in instrument groups")
	}
}
