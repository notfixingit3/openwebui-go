package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/notfixingit3/openwebui-go/internal/gen"
)

func TestGetCalendars(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		if r.URL.Path != "/api/v1/calendars/" {
			t.Errorf("path = %s, want /api/v1/calendars/", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode([]gen.CalendarModel{
			{Id: "cal-1", Name: "Work", CreatedAt: 100, UpdatedAt: 100, UserId: "u1"},
			{Id: "cal-2", Name: "Personal", CreatedAt: 200, UpdatedAt: 200, UserId: "u2"},
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetCalendars(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 2 {
		t.Fatalf("len = %d, want 2", len(result))
	}
	if result[0].Id != "cal-1" || result[0].Name != "Work" {
		t.Errorf("result[0] = %+v, want Id=cal-1 Name=Work", result[0])
	}
	if result[1].Id != "cal-2" || result[1].Name != "Personal" {
		t.Errorf("result[1] = %+v, want Id=cal-2 Name=Personal", result[1])
	}
}

func TestCreateCalendar(t *testing.T) {
	t.Parallel()

	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"cal-new"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.CalendarForm{Name: "NewCalendar"}
	result, err := c.CreateCalendar(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(gotBody), `"name":"NewCalendar"`) {
		t.Errorf("body = %q, want name field", string(gotBody))
	}
	if result["id"] != "cal-new" {
		t.Errorf("result[id] = %v, want cal-new", result["id"])
	}
}

func TestGetCalendarEvents(t *testing.T) {
	t.Parallel()

	var gotURL string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		gotURL = r.URL.String()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode([]gen.CalendarEventUserResponse{
			{Id: "ev-1", Title: "Meeting", CalendarId: "cal-1", StartAt: 1000, UserId: "u1"},
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	opts := GetCalendarEventsOptions{CalendarIDs: []string{"cal-1", "cal-2"}}
	result, err := c.GetCalendarEvents(context.Background(), "1000", "2000", opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result) != 1 {
		t.Fatalf("len = %d, want 1", len(result))
	}
	if !strings.Contains(gotURL, "start=1000") {
		t.Errorf("URL missing start: %q", gotURL)
	}
	if !strings.Contains(gotURL, "end=2000") {
		t.Errorf("URL missing end: %q", gotURL)
	}
	if !strings.Contains(gotURL, "calendar_ids=cal-1%2Ccal-2") {
		t.Errorf("URL missing calendar_ids: %q", gotURL)
	}
	if result[0].Title != "Meeting" {
		t.Errorf("Title = %q, want Meeting", result[0].Title)
	}
}

func TestCreateCalendarEvent(t *testing.T) {
	t.Parallel()

	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"ev-new"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.CalendarEventForm{
		CalendarId: "cal-1",
		StartAt:    1000,
		Title:      "New Event",
	}
	result, err := c.CreateCalendarEvent(context.Background(), form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(string(gotBody), `"title":"New Event"`) {
		t.Errorf("body = %q, want title field", string(gotBody))
	}
	if result["id"] != "ev-new" {
		t.Errorf("result[id] = %v, want ev-new", result["id"])
	}
}

func TestSearchCalendarEvents(t *testing.T) {
	t.Parallel()

	var gotURL string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		gotURL = r.URL.String()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(gen.CalendarEventListResponse{
			Items: []gen.CalendarEventUserResponse{
				{Id: "ev-s", Title: "SearchResult", CalendarId: "cal-1", StartAt: 100, UserId: "u1"},
			},
			Total: 1,
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	opts := SearchCalendarEventsOptions{Query: "test", Skip: 0, Limit: 10}
	result, err := c.SearchCalendarEvents(context.Background(), opts)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(gotURL, "query=test") {
		t.Errorf("URL missing query: %q", gotURL)
	}
	if !strings.Contains(gotURL, "limit=10") {
		t.Errorf("URL missing limit: %q", gotURL)
	}
	if result.Total != 1 {
		t.Errorf("Total = %d, want 1", result.Total)
	}
	if len(result.Items) != 1 {
		t.Fatalf("len(Items) = %d, want 1", len(result.Items))
	}
	if result.Items[0].Title != "SearchResult" {
		t.Errorf("Title = %q, want SearchResult", result.Items[0].Title)
	}
}

func TestGetCalendarEvent(t *testing.T) {
	t.Parallel()

	var gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(gen.CalendarEventUserResponse{
			Id: "ev-42", Title: "MyEvent", CalendarId: "cal-1", StartAt: 500, UserId: "u1",
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetCalendarEvent(context.Background(), "ev-42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(gotPath, "ev-42") {
		t.Errorf("path = %q, want ev-42", gotPath)
	}
	if result.Id != "ev-42" {
		t.Errorf("Id = %q, want ev-42", result.Id)
	}
}

func TestUpdateCalendarEvent(t *testing.T) {
	t.Parallel()

	var gotPath string
	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		gotPath = r.URL.Path
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"ev-42"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.CalendarEventUpdateForm{Title: strPtr("UpdatedEvent")}
	result, err := c.UpdateCalendarEvent(context.Background(), "ev-42", form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(gotPath, "ev-42") {
		t.Errorf("path = %q, want ev-42", gotPath)
	}
	if !strings.Contains(string(gotBody), `"title":"UpdatedEvent"`) {
		t.Errorf("body = %q, want title field", string(gotBody))
	}
	if result["id"] != "ev-42" {
		t.Errorf("result[id] = %v, want ev-42", result["id"])
	}
}

func TestDeleteCalendarEvent(t *testing.T) {
	t.Parallel()

	var gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("method = %s, want DELETE", r.Method)
		}
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"deleted":true}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.DeleteCalendarEvent(context.Background(), "ev-42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(gotPath, "ev-42") {
		t.Errorf("path = %q, want ev-42", gotPath)
	}
	if !strings.Contains(gotPath, "delete") {
		t.Errorf("path = %q, want delete", gotPath)
	}
	if result["deleted"] != true {
		t.Errorf("result[deleted] = %v, want true", result["deleted"])
	}
}

func TestRSVPEvent(t *testing.T) {
	t.Parallel()

	var gotPath string
	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		gotPath = r.URL.Path
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"accepted"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.RSVPForm{Status: "accepted"}
	result, err := c.RSVPEvent(context.Background(), "ev-99", form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(gotPath, "ev-99") {
		t.Errorf("path = %q, want ev-99", gotPath)
	}
	if !strings.Contains(gotPath, "rsvp") {
		t.Errorf("path = %q, want rsvp", gotPath)
	}
	if !strings.Contains(string(gotBody), `"status":"accepted"`) {
		t.Errorf("body = %q, want status field", string(gotBody))
	}
	if result["status"] != "accepted" {
		t.Errorf("result[status] = %v, want accepted", result["status"])
	}
}

func TestGetCalendar(t *testing.T) {
	t.Parallel()

	var gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("method = %s, want GET", r.Method)
		}
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(gen.CalendarModel{
			Id: "cal-7", Name: "SpecificCal", CreatedAt: 100, UpdatedAt: 100, UserId: "u1",
		})
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.GetCalendar(context.Background(), "cal-7")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(gotPath, "cal-7") {
		t.Errorf("path = %q, want cal-7", gotPath)
	}
	if result.Id != "cal-7" {
		t.Errorf("Id = %q, want cal-7", result.Id)
	}
}

func TestUpdateCalendar(t *testing.T) {
	t.Parallel()

	var gotPath string
	var gotBody []byte
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		gotPath = r.URL.Path
		gotBody, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"cal-7"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	form := &gen.CalendarUpdateForm{Name: strPtr("UpdatedCal")}
	result, err := c.UpdateCalendar(context.Background(), "cal-7", form)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(gotPath, "cal-7") {
		t.Errorf("path = %q, want cal-7", gotPath)
	}
	if !strings.Contains(string(gotBody), `"name":"UpdatedCal"`) {
		t.Errorf("body = %q, want name field", string(gotBody))
	}
	if result["id"] != "cal-7" {
		t.Errorf("result[id] = %v, want cal-7", result["id"])
	}
}

func TestDeleteCalendar(t *testing.T) {
	t.Parallel()

	var gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			t.Errorf("method = %s, want DELETE", r.Method)
		}
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"deleted":true}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.DeleteCalendar(context.Background(), "cal-7")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(gotPath, "cal-7") {
		t.Errorf("path = %q, want cal-7", gotPath)
	}
	if !strings.Contains(gotPath, "delete") {
		t.Errorf("path = %q, want delete", gotPath)
	}
	if result["deleted"] != true {
		t.Errorf("result[deleted] = %v, want true", result["deleted"])
	}
}

func TestSetDefaultCalendar(t *testing.T) {
	t.Parallel()

	var gotPath string
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		gotPath = r.URL.Path
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"default":true}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	result, err := c.SetDefaultCalendar(context.Background(), "cal-7")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(gotPath, "cal-7") {
		t.Errorf("path = %q, want cal-7", gotPath)
	}
	if !strings.Contains(gotPath, "default") {
		t.Errorf("path = %q, want default", gotPath)
	}
	if result["default"] != true {
		t.Errorf("result[default] = %v, want true", result["default"])
	}
}

func TestCalendarsHTTPError(t *testing.T) {
	t.Parallel()

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error":"calendar not found"}`))
	}))
	defer ts.Close()

	c := setupClient(t, ts)
	_, err := c.GetCalendarEvent(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	he, ok := err.(*HTTPError)
	if !ok {
		t.Fatalf("expected *HTTPError, got %T", err)
	}
	if he.StatusCode != http.StatusNotFound {
		t.Errorf("StatusCode = %d, want %d", he.StatusCode, http.StatusNotFound)
	}
	if !strings.Contains(string(he.Body), "calendar not found") {
		t.Errorf("Body = %q, want error body", string(he.Body))
	}
}
