package controller_test

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/spushjo/wtrain/internal/web/apitypes"
	"github.com/spushjo/wtrain/internal/web/webtest"
)

// fixtureCounts is reference.json's fixture.counts.
func fixtureCounts(t *testing.T) []int {
	t.Helper()
	var ref struct {
		Fixture struct {
			Counts struct {
				Exercises        int `json:"exercises"`
				Workouts         int `json:"workouts"`
				WorkoutExercises int `json:"workout_exercises"`
				SetEntries       int `json:"set_entries"`
			} `json:"counts"`
		} `json:"fixture"`
	}
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "tools", "reference", "expected", "reference.json"))
	if err == nil {
		err = json.Unmarshal(raw, &ref)
	}
	if err != nil {
		t.Fatalf("read reference.json: %v", err)
	}
	c := ref.Fixture.Counts
	return []int{c.Exercises, c.Workouts, c.WorkoutExercises, c.SetEntries}
}

// wantAttachment checks a download's status, media type and file name.
func wantAttachment(t *testing.T, rec interface {
	Result() *http.Response
}, mediaType, filename string,
) {
	t.Helper()
	res := rec.Result()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("the download answered %d, want 200", res.StatusCode)
	}
	if got, _, err := mime.ParseMediaType(res.Header.Get("Content-Type")); err != nil || got != mediaType {
		t.Errorf("Content-Type is %q, want %s", res.Header.Get("Content-Type"), mediaType)
	}
	if got, want := res.Header.Get("Content-Disposition"), `attachment; filename="`+filename+`"`; got != want {
		t.Errorf("Content-Disposition is %q, want %q", got, want)
	}
}

func TestExport(t *testing.T) {
	// 22:30 UTC on Dec 13 is already Dec 14 in Istanbul, the owner's zone: file names carry the owner's date.
	const lateEvening = 14*time.Hour + 10*time.Minute

	t.Run("sets_csv_is_a_dated_attachment_of_every_set", func(t *testing.T) {
		f := seededOwner(t)
		f.s.Clock.Advance(lateEvening)
		rec := f.s.As(f.cookie, f.csrf, webtest.Request(http.MethodGet, "api/v1/export/sets.csv", ""))
		wantAttachment(t, rec, "text/csv", "wtrain-sets-20261214.csv")
		records, err := csv.NewReader(bytes.NewReader(rec.Body.Bytes())).ReadAll()
		if err != nil {
			t.Fatalf("the body is not CSV: %v", err)
		}
		if want := fixtureCounts(t)[3]; len(records) != want+1 {
			t.Errorf("the CSV has %d lines, want the header and one per set: %d", len(records), want+1)
		}
	})

	t.Run("full_json_holds_every_row", func(t *testing.T) {
		f := seededOwner(t)
		f.s.Clock.Advance(lateEvening)
		rec := f.s.As(f.cookie, f.csrf, webtest.Request(http.MethodGet, "api/v1/export/full.json", ""))
		wantAttachment(t, rec, "application/json", "wtrain-export-20261214.json")
		var full apitypes.FullExport
		dec := json.NewDecoder(bytes.NewReader(rec.Body.Bytes()))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&full); err != nil {
			t.Fatalf("the body is not a FullExport: %v", err)
		}
		if full.Format != "wtrain.export.v1" || full.ExportedAt != "2026-12-13T22:30:00.000Z" || full.Profile.TimeZone != "Europe/Istanbul" {
			t.Errorf("the export is format %q at %s for a profile in %s, want wtrain.export.v1 at the clock's instant for the owner in Europe/Istanbul",
				full.Format, full.ExportedAt, full.Profile.TimeZone)
		}
		var entries, sets int
		for _, w := range full.Workouts {
			entries += len(w.Exercises)
			for _, e := range w.Exercises {
				sets += len(e.Sets)
			}
		}
		if got, want := []int{len(full.Exercises), len(full.Workouts), entries, sets}, fixtureCounts(t); !slices.Equal(got, want) {
			t.Errorf("the export holds %v exercises, workouts, workout exercises and sets, want %v (fixture.counts)", got, want)
		}
	})

	t.Run("needs_the_read_scope", func(t *testing.T) {
		o := newOwner(t)
		readToken, writeToken := o.s.Token(t, o.cookie, o.csrf, "reader", "read"), o.s.Token(t, o.cookie, o.csrf, "writer", "write")
		for _, path := range []string{"api/v1/export/sets.csv", "api/v1/export/full.json"} {
			if rec := o.s.Bearer(writeToken, webtest.Request(http.MethodGet, path, "")); rec.Code != http.StatusForbidden || webtest.ErrorCode(rec) != "forbidden" {
				t.Errorf("GET %s with a write token answered %d %s, want 403 forbidden: exports need read", path, rec.Code, webtest.ErrorCode(rec))
			}
			if rec := o.s.Bearer(readToken, webtest.Request(http.MethodGet, path, "")); rec.Code != http.StatusOK {
				t.Errorf("GET %s with a read token answered %d %s, want 200", path, rec.Code, webtest.ErrorCode(rec))
			}
		}
	})
}
