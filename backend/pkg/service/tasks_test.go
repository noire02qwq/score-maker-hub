package service

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"
)

func TestTasksMultipartUploadAutoName(t *testing.T) {
	srv, _ := newTestServer(t)

	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	_ = mw.WriteField("model_id", "duet")
	fw, err := mw.CreateFormFile("file", "月光奏鸣曲.mp3")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = fw.Write([]byte("fake-audio-bytes"))
	_ = mw.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /tasks multipart expected 201, got %d: %s", rec.Code, rec.Body.String())
	}
	var created map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatal(err)
	}
	if created["name"] != "月光奏鸣曲" {
		t.Fatalf("expected auto-stripped name 月光奏鸣曲, got %v", created["name"])
	}
	if created["status"] != "draft" {
		t.Fatalf("expected status draft, got %v", created["status"])
	}
}

func TestTasksLifecycleQueueStopDeleteAndDashboard(t *testing.T) {
	srv, _ := newTestServer(t)

	createJSON := func(name string) string {
		b := `{"name":"` + name + `","model_id":"transkun"}`
		req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks", bytes.NewBufferString(b))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("create %s expected 201, got %d: %s", name, rec.Code, rec.Body.String())
		}
		var resp map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &resp)
		return resp["id"].(string)
	}

	id1 := createJSON("Song A")
	id2 := createJSON("Song B")

	// Start both
	for _, id := range []string{id1, id2} {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks/"+id+"/start", nil)
		rec := httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("start %s expected 200, got %d: %s", id, rec.Code, rec.Body.String())
		}
	}

	// Stop id1 (running) -> reverts to draft
	req := httptest.NewRequest(http.MethodPost, "/api/v1/tasks/"+id1+"/stop", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("stop %s expected 200, got %d: %s", id1, rec.Code, rec.Body.String())
	}

	// Wait briefly for mock executor to complete id2
	deadline := time.Now().Add(4 * time.Second)
	var id2OutDir string
	for time.Now().Before(deadline) {
		req = httptest.NewRequest(http.MethodGet, "/api/v1/tasks/"+id2, nil)
		rec = httptest.NewRecorder()
		srv.ServeHTTP(rec, req)
		var detail map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &detail)
		if detail["status"] == "completed" {
			id2OutDir, _ = detail["output_dir"].(string)
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	if id2OutDir == "" {
		t.Fatalf("expected Song B to complete after stopping Song A")
	}

	// Dashboard reflects counts
	req = httptest.NewRequest(http.MethodGet, "/api/v1/dashboard", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /dashboard expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var dash struct {
		Counts struct {
			Draft     int `json:"draft"`
			Completed int `json:"completed"`
		} `json:"counts"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &dash)
	if dash.Counts.Draft != 1 || dash.Counts.Completed != 1 {
		t.Fatalf("unexpected dashboard counts: %+v", dash.Counts)
	}

	// Delete id2 with delete_files=true removes output dir
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/tasks/"+id2+"?delete_files=true", nil)
	rec = httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("DELETE expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if _, err := os.Stat(id2OutDir); !os.IsNotExist(err) {
		t.Fatalf("expected output_dir removed on delete_files=true")
	}
}
