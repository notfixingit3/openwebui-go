package client

import (
	"context"
	"net/http"
	"strconv"
	"strings"
)

// GetCalendars returns all calendars.
func (c *Client) GetCalendars(ctx context.Context) ([]CalendarModel, error) {
	var result []CalendarModel
	if err := c.do(ctx, http.MethodGet, "/api/v1/calendars/", nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// CreateCalendar creates a new calendar.
func (c *Client) CreateCalendar(ctx context.Context, form *CalendarForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/calendars/create", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetCalendarEventsOptions holds optional query params for GetCalendarEvents.
type GetCalendarEventsOptions struct {
	CalendarIDs []string
}

func (o GetCalendarEventsOptions) query() map[string]string {
	q := map[string]string{}
	if len(o.CalendarIDs) > 0 {
		q["calendar_ids"] = strings.Join(o.CalendarIDs, ",")
	}
	return q
}

// GetCalendarEvents returns calendar events within a time range.
func (c *Client) GetCalendarEvents(ctx context.Context, start, end string, opts GetCalendarEventsOptions) ([]CalendarEventUserResponse, error) {
	q := opts.query()
	q["start"] = start
	q["end"] = end
	var result []CalendarEventUserResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/calendars/events", q, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// CreateCalendarEvent creates a new calendar event.
func (c *Client) CreateCalendarEvent(ctx context.Context, form *CalendarEventForm) (map[string]any, error) {
	var result map[string]any
	if err := c.do(ctx, http.MethodPost, "/api/v1/calendars/events/create", form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// SearchCalendarEventsOptions holds optional query params for SearchCalendarEvents.
type SearchCalendarEventsOptions struct {
	Query string
	Skip  int
	Limit int
}

func (o SearchCalendarEventsOptions) query() map[string]string {
	q := map[string]string{}
	if o.Query != "" {
		q["query"] = o.Query
	}
	if o.Skip > 0 {
		q["skip"] = strconv.Itoa(o.Skip)
	}
	if o.Limit > 0 {
		q["limit"] = strconv.Itoa(o.Limit)
	}
	return q
}

// SearchCalendarEvents searches calendar events.
func (c *Client) SearchCalendarEvents(ctx context.Context, opts SearchCalendarEventsOptions) (*CalendarEventListResponse, error) {
	var result CalendarEventListResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/calendars/events/search", opts.query(), nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// GetCalendarEvent returns a calendar event by ID.
func (c *Client) GetCalendarEvent(ctx context.Context, eventID string) (*CalendarEventUserResponse, error) {
	var result CalendarEventUserResponse
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/calendars/events/{event_id}", map[string]string{"event_id": eventID}, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateCalendarEvent updates a calendar event.
func (c *Client) UpdateCalendarEvent(ctx context.Context, eventID string, form *CalendarEventUpdateForm) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/calendars/events/{event_id}/update", map[string]string{"event_id": eventID}, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteCalendarEvent deletes a calendar event.
func (c *Client) DeleteCalendarEvent(ctx context.Context, eventID string) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodDelete, "/api/v1/calendars/events/{event_id}/delete", map[string]string{"event_id": eventID}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// RSVPEvent sets the RSVP status for an event.
func (c *Client) RSVPEvent(ctx context.Context, eventID string, form *RSVPForm) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/calendars/events/{event_id}/rsvp", map[string]string{"event_id": eventID}, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// GetCalendar returns a calendar by ID.
func (c *Client) GetCalendar(ctx context.Context, calendarID string) (*CalendarModel, error) {
	var result CalendarModel
	if err := c.doQuery(ctx, http.MethodGet, "/api/v1/calendars/{calendar_id}", map[string]string{"calendar_id": calendarID}, nil, &result); err != nil {
		return nil, err
	}
	return &result, nil
}

// UpdateCalendar updates a calendar.
func (c *Client) UpdateCalendar(ctx context.Context, calendarID string, form *CalendarUpdateForm) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/calendars/{calendar_id}/update", map[string]string{"calendar_id": calendarID}, form, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// DeleteCalendar deletes a calendar.
func (c *Client) DeleteCalendar(ctx context.Context, calendarID string) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodDelete, "/api/v1/calendars/{calendar_id}/delete", map[string]string{"calendar_id": calendarID}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// SetDefaultCalendar sets a calendar as the default.
func (c *Client) SetDefaultCalendar(ctx context.Context, calendarID string) (map[string]any, error) {
	var result map[string]any
	if err := c.doQuery(ctx, http.MethodPost, "/api/v1/calendars/{calendar_id}/default", map[string]string{"calendar_id": calendarID}, nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
