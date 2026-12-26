package service

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	khttp "github.com/go-kratos/kratos/v2/transport/http"

	"github.com/noire02qwq/score-maker-hub/backend/pkg/biz"
)

func (a *API) handleMuScriptorInstruments(ctx khttp.Context) error {
	return writeJSON(ctx, http.StatusOK, map[string]any{
		"groups": biz.MuScriptorInstrumentGroups(),
	})
}

func (a *API) handleTaskEventsSSE(ctx khttp.Context) error {
	id := ctx.Vars().Get("id")
	if _, err := a.tasks.Get(ctx, id); err != nil {
		return writeJSON(ctx, http.StatusNotFound, map[string]any{"error": "任务不存在"})
	}

	w := ctx.Response()
	flusher, ok := w.(http.Flusher)
	if !ok {
		return writeJSON(ctx, http.StatusInternalServerError, map[string]any{"error": "当前连接不支持 SSE 流式响应"})
	}

	w.Header().Set("Content-Type", "text/event-stream; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)

	history, ch, unsub := a.scheduler.Events().Subscribe(id)
	defer unsub()

	send := func(ev biz.TaskEvent) {
		raw, err := json.Marshal(ev)
		if err != nil {
			return
		}
		_, _ = fmt.Fprintf(w, "data: %s\n\n", raw)
		flusher.Flush()
	}

	for _, ev := range history {
		send(ev)
	}

	reqCtx := ctx.Request().Context()
	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-reqCtx.Done():
			return nil
		case ev := <-ch:
			send(ev)
			if ev.Type == "complete" || ev.Type == "error" {
				return nil
			}
		case <-ticker.C:
			_, _ = fmt.Fprintf(w, ": ping\n\n")
			flusher.Flush()
		}
	}
}
