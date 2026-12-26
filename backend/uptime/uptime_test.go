package uptime

import (
	"slices"
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	_ "github.com/seriousm4x/upsnap/migrations"
)

func TestHistory(t *testing.T) {
	app, err := tests.NewTestApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()
	history, err := app.FindCollectionByNameOrId("device_uptime")
	if err != nil {
		t.Fatal(err)
	}
	if history.ListRule != nil || history.ViewRule != nil || history.CreateRule != nil || history.UpdateRule != nil || history.DeleteRule != nil {
		t.Fatal("direct access to uptime records must require a superuser")
	}
	collection, err := app.FindCollectionByNameOrId("devices")
	if err != nil {
		t.Fatal(err)
	}
	device := core.NewRecord(collection)
	device.Set("name", "Server")
	device.Set("ip", "192.0.2.1")
	device.Set("mac", "02:00:00:00:00:01")
	device.Set("netmask", "255.255.255.0")
	if err := app.Save(device); err != nil {
		t.Fatal(err)
	}
	now := time.Now().Truncate(time.Minute)
	var recorder Recorder
	recorder.Configure(Config{Enabled: true, Range: 3600, Interval: 60})
	for _, sample := range []struct {
		ago int
		up  bool
	}{{61, true}, {60, false}, {59, false}, {3, true}, {3, false}, {3, true}, {0, true}, {60, false}} {
		if err := recorder.Record(app, device.Id, now.Add(-time.Duration(sample.ago)*time.Minute), sample.up); err != nil {
			t.Fatal(err)
		}
	}
	if count, err := app.CountRecords(history); err != nil || count != 4 {
		t.Fatalf("expected four occupied slots, got %d, error: %v", count, err)
	}
	mixed, err := app.FindFirstRecordByData(history, "state", "mixed")
	if err != nil {
		t.Fatal(err)
	}
	if !mixed.GetDateTime("minute").Time().Equal(now.Add(-3 * time.Minute)) {
		t.Fatal("wrong timestamp for mixed sample")
	}
	if err := recorder.Attach(app, []*core.Record{device}, now); err != nil {
		t.Fatal(err)
	}
	want := []int{0: offline, 56: online | offline, 59: online}
	if got := device.Get("uptime").(*History); got.Start != now.Unix()-59*60 || got.Interval != 60 || !slices.Equal(got.Samples, want) {
		t.Fatalf("unexpected history: %+v", got)
	}
	recorder.Configure(Config{Range: 3600, Interval: 60})
	if err := recorder.Record(app, device.Id, now, false); err != nil {
		t.Fatal(err)
	}
	if err := recorder.Record(app, device.Id, now.Add(2*time.Minute), true); err != nil {
		t.Fatal(err)
	}
	fresh, err := app.FindRecordById("devices", device.Id)
	if err != nil {
		t.Fatal(err)
	}
	if err := recorder.Attach(app, []*core.Record{fresh}, now); err != nil || fresh.Get("uptime") != nil {
		t.Fatalf("disabled history was returned: %v", err)
	}
	if count, err := app.CountRecords(history); err != nil || count != 4 {
		t.Fatalf("disabled recorder inserted samples: %d, %v", count, err)
	}
	recorder.Configure(Config{Enabled: true, Range: 3600, Interval: 60})
	if err := recorder.Attach(app, []*core.Record{fresh}, now); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(fresh.Get("uptime").(*History).Samples, want) {
		t.Fatal("disabled recorder changed existing samples")
	}
	recorder.Configure(Config{Enabled: true, Range: 1800, Interval: 15})
	later := now.Add(2 * time.Hour)
	for _, s := range []int{0, 14, 15} {
		if err := recorder.Record(app, device.Id, later.Add(time.Duration(s)*time.Second), s == 0); err != nil {
			t.Fatal(err)
		}
	}
	if err := recorder.Attach(app, []*core.Record{fresh}, later.Add(15*time.Second)); err != nil {
		t.Fatal(err)
	}
	got := fresh.Get("uptime").(*History)
	if len(got.Samples) != 120 || got.Interval != 15 || got.Samples[118] != 3 || got.Samples[119] != offline {
		t.Fatalf("unexpected custom interval: %+v", got)
	}
	recorder.Configure(Config{Enabled: true, Range: 7 * 86400, Interval: 3600})
	start := later.Truncate(time.Hour).Add(time.Hour)
	for hour := 0; hour <= 168; hour++ {
		if err := recorder.Record(app, device.Id, start.Add(time.Duration(hour)*time.Hour), hour > 0); err != nil {
			t.Fatal(err)
		}
	}
	if err := recorder.Attach(app, []*core.Record{fresh}, start.Add(168*time.Hour)); err != nil {
		t.Fatal(err)
	}
	week := fresh.Get("uptime").(*History)
	if len(week.Samples) != 168 || week.Interval != 3600 || week.Start != start.Add(time.Hour).Unix() {
		t.Fatalf("unexpected weekly history: %+v", week)
	}
	for hour, state := range week.Samples {
		if state != online {
			t.Fatalf("hour %d: expected online after rollover, got %d", hour, state)
		}
	}
	if err := app.Delete(device); err != nil {
		t.Fatal(err)
	}
	if count, err := app.CountRecords(history); err != nil || count != 0 {
		t.Fatalf("orphaned samples: %d, error: %v", count, err)
	}
}

func TestConfig(t *testing.T) {
	for _, c := range []Config{{Range: 3600}, {Range: 900, Interval: 3600}, {Range: 3600, Interval: 10}, {Range: 3600, Interval: 61}} {
		if c.Valid() {
			t.Errorf("accepted invalid range/interval: %+v", c)
		}
	}
}
