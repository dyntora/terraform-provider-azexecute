package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
)

type TimeSlotConfiguration struct {
	Behavior string    `json:"behavior,omitempty"`
	Name     string    `json:"name"`
	Start    time.Time `json:"start"`
	End      time.Time `json:"end"`
	Audience string    `json:"audience"`
	TeamID   *int64    `json:"teamId"`
}
type TimeSlot struct {
	ID              string                `json:"id"`
	Configuration   TimeSlotConfiguration `json:"configuration"`
	OperatorManaged *bool                 `json:"operatorManaged"`
}
type TimeSlotAssignment struct {
	Behavior        string `json:"behavior"`
	SlotID          string `json:"slotId"`
	Kind            string `json:"kind"`
	TargetID        string `json:"targetId"`
	OperatorManaged *bool  `json:"operatorManaged"`
}

func IsTimeSlotNotFound(err error) bool {
	return isResourceNotFound(err, "terraform_timeslot_not_found")
}

func slotPath(id string) string { return "api/terraform/v1/timeslots/" + url.PathEscape(id) }

// Independent assignments share the slot's optimistic concurrency token. Retry
// only an explicit write race, keeping access failures and stale plans visible.
func (c *Client) timeSlotRequest(ctx context.Context, method, path string, input, result any) error {
	for attempt := 0; ; attempt++ {
		err := c.do(ctx, method, path, input, result)
		var api *APIError
		if attempt >= 6 || !errors.As(err, &api) || api.StatusCode != 409 || api.Code != "terraform_timeslot_concurrent_change" {
			return err
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(time.Duration(1<<attempt) * 25 * time.Millisecond):
		}
	}
}

func (c *Client) timeSlot(ctx context.Context, method, id string, input any) (*TimeSlot, error) {
	return c.readSlotResponse(ctx, method, slotPath(id), id, input)
}
func (c *Client) LookupTimeSlot(ctx context.Context, name string) (*TimeSlot, error) {
	s, err := c.readSlotResponse(ctx, http.MethodGet, "api/terraform/v1/timeslots/lookup?name="+url.QueryEscape(name), "", nil)
	if err == nil && s.Configuration.Name != name {
		return nil, fmt.Errorf("AZExecute returned a different TimeSlot name")
	}
	return s, err
}
func (c *Client) readSlotResponse(ctx context.Context, method, path, id string, input any) (*TimeSlot, error) {
	var s TimeSlot
	if err := c.timeSlotRequest(ctx, method, path, input, &s); err != nil {
		return nil, err
	}
	if s.Configuration.Behavior == "" {
		s.Configuration.Behavior = "freeze"
	}
	cfg := s.Configuration
	parsed, err := uuid.Parse(s.ID)
	if err != nil || parsed == uuid.Nil || (id != "" && !strings.EqualFold(id, s.ID)) || s.OperatorManaged == nil ||
		(cfg.Behavior != "allowed" && cfg.Behavior != "freeze") || strings.TrimSpace(cfg.Name) == "" || cfg.Start.IsZero() || !cfg.End.After(cfg.Start) ||
		(cfg.Audience != "personal" && cfg.Audience != "team" && cfg.Audience != "tenant") ||
		(cfg.Audience == "team") != (cfg.TeamID != nil) || (cfg.TeamID != nil && *cfg.TeamID <= 0) {
		return nil, fmt.Errorf("AZExecute returned an incomplete or mismatched TimeSlot; existing state is retained")
	}
	return &s, nil
}
func confirmSlot(s *TimeSlot, expected TimeSlotConfiguration) (*TimeSlot, error) {
	actual := s.Configuration
	sameTeam := actual.TeamID == nil && expected.TeamID == nil ||
		actual.TeamID != nil && expected.TeamID != nil && *actual.TeamID == *expected.TeamID
	if expected.Behavior == "" {
		expected.Behavior = "freeze"
	}
	if actual.Behavior != expected.Behavior || actual.Name != expected.Name || actual.Audience != expected.Audience || !sameTeam ||
		!actual.Start.Equal(expected.Start) || !actual.End.Equal(expected.End) {
		return nil, fmt.Errorf("AZExecute did not confirm the requested TimeSlot configuration")
	}
	return s, nil
}

func (c *Client) CreateTimeSlot(ctx context.Context, id string, cfg TimeSlotConfiguration) (*TimeSlot, error) {
	s, err := c.timeSlot(ctx, http.MethodPost, id, cfg)
	if err != nil {
		// If the POST committed but its response was lost, verify the same UUID and configuration.
		var api *APIError
		if ctx.Err() != nil || errors.As(err, &api) && api.StatusCode < 500 && api.StatusCode != http.StatusRequestTimeout {
			return nil, err
		}
		s, readErr := c.GetTimeSlot(ctx, id)
		if readErr != nil {
			return nil, err
		}
		return confirmSlot(s, cfg)
	}
	return confirmSlot(s, cfg)
}
func (c *Client) GetTimeSlot(ctx context.Context, id string) (*TimeSlot, error) {
	return c.timeSlot(ctx, http.MethodGet, id, nil)
}
func (c *Client) UpdateTimeSlot(ctx context.Context, id string, desired, expected TimeSlotConfiguration) (*TimeSlot, error) {
	s, err := c.timeSlot(ctx, http.MethodPut, id, map[string]TimeSlotConfiguration{"desired": desired, "expected": expected})
	if err != nil {
		return nil, err
	}
	return confirmSlot(s, desired)
}
func (c *Client) DeleteTimeSlot(ctx context.Context, id string, expected TimeSlotConfiguration) error {
	return c.timeSlotRequest(ctx, http.MethodDelete, slotPath(id), expected, nil)
}
func (c *Client) TimeSlotBinding(ctx context.Context, method, id, kind, target, behavior, expected string) (*TimeSlotAssignment, error) {
	path := slotPath(id) + "/assignments/" + url.PathEscape(kind) + "/" + url.PathEscape(target)
	if method == http.MethodDelete {
		return nil, c.timeSlotRequest(ctx, method, path, nil, nil)
	}
	if behavior != "" {
		path += "?behavior=" + url.QueryEscape(behavior) + "&expected=" + url.QueryEscape(expected)
	}
	var a TimeSlotAssignment
	if err := c.timeSlotRequest(ctx, method, path, nil, &a); err != nil {
		return nil, err
	}
	if a.Behavior == "" {
		a.Behavior = "default"
	}
	if (behavior != "" && a.Behavior != behavior) || (a.Behavior != "default" && a.Behavior != "allowed" && a.Behavior != "freeze") || !strings.EqualFold(a.SlotID, id) || a.Kind != kind || !strings.EqualFold(a.TargetID, target) || a.OperatorManaged == nil {
		return nil, fmt.Errorf("AZExecute did not confirm the requested TimeSlot assignment; existing state is retained")
	}
	return &a, nil
}
