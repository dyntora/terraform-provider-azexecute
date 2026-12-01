package client

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func slotFixture() TimeSlot {
	managed := false
	return TimeSlot{
		ID: "960ab618-ab7b-4c36-abbb-850eb35e742e", OperatorManaged: &managed,
		Configuration: TimeSlotConfiguration{Name: "Quarter close / + & Δ", Audience: "personal",
			Start: time.Date(2027, 3, 30, 18, 0, 0, 0, time.UTC), End: time.Date(2027, 4, 2, 6, 0, 0, 0, time.UTC)},
	}
}

func slotClient(t *testing.T, handler http.HandlerFunc) *Client {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	c, err := New(server.URL+"/prefix", "", "test", nil, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestLookupTimeSlotPreservesExactNameAndEndpointPrefix(t *testing.T) {
	slot := slotFixture()
	c := slotClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/prefix/api/terraform/v1/timeslots/lookup" || r.URL.Query().Get("name") != slot.Configuration.Name {
			t.Errorf("unexpected lookup URL %s", r.URL)
		}
		json.NewEncoder(w).Encode(slot)
	})
	if _, err := c.LookupTimeSlot(t.Context(), slot.Configuration.Name); err != nil {
		t.Fatal(err)
	}
}

func TestCreateTimeSlotRecoversOnlyConfirmedDefinitionAfterIncompleteResponse(t *testing.T) {
	for _, tc := range []struct {
		name      string
		mismatch  bool
		status    int
		wantRead  bool
		wantError bool
	}{
		{"committed", false, 200, true, false},
		{"different configuration", true, 200, true, true},
		{"access denied", false, 403, false, true},
		{"ID conflict", false, 409, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			slot := slotFixture()
			read := false
			c := slotClient(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method == http.MethodPost {
					w.WriteHeader(tc.status)
					return
				}
				read = true
				result := slot
				if tc.mismatch {
					result.Configuration.End = result.Configuration.End.Add(time.Hour)
				}
				json.NewEncoder(w).Encode(result)
			})
			_, err := c.CreateTimeSlot(t.Context(), slot.ID, slot.Configuration)
			if (err != nil) != tc.wantError || read != tc.wantRead {
				t.Fatalf("read=%v, error=%v", read, err)
			}
		})
	}
}

func TestTimeSlotRefreshOnlyForgetsConfirmedMissingResource(t *testing.T) {
	for _, tc := range []struct {
		status  int
		body    string
		missing bool
	}{
		{404, `{"code":"terraform_timeslot_not_found"}`, true},
		{404, "", false}, {403, `{"code":"terraform_timeslot_not_found"}`, false},
	} {
		c := slotClient(t, func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(tc.status)
			w.Write([]byte(tc.body))
		})
		_, err := c.GetTimeSlot(t.Context(), slotFixture().ID)
		if err == nil || IsTimeSlotNotFound(err) != tc.missing {
			t.Fatalf("status %d, error %v", tc.status, err)
		}
	}
}
