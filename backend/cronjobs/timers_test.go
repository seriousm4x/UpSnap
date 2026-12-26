package cronjobs

import (
	"testing"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"
	_ "github.com/seriousm4x/upsnap/migrations"
)

func TestPowerTimers(t *testing.T) {
	app, err := tests.NewTestApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer app.Cleanup()
	devices, err := app.FindCollectionByNameOrId("devices")
	if err != nil {
		t.Fatal(err)
	}
	device := core.NewRecord(devices)
	device.Set("name", "Workstation")
	device.Set("mac", "02:00:00:00:00:01")
	device.Set("ip", "192.0.2.1")
	device.Set("netmask", "255.255.255.0")
	device.Set("icon", "🖥️")
	if err := app.Save(device); err != nil {
		t.Fatal(err)
	}
	timers, err := app.FindCollectionByNameOrId("power_timers")
	if err != nil {
		t.Fatal(err)
	}
	if timers.ListRule != nil || timers.ViewRule != nil || timers.CreateRule != nil || timers.UpdateRule != nil || timers.DeleteRule != nil {
		t.Fatal("timers must require superuser access")
	}
	at := time.Now().UTC().Truncate(time.Second)
	create := func(action string) error {
		timer := core.NewRecord(timers)
		timer.Set("device", device.Id)
		timer.Set("due", at)
		timer.Set("action", action)
		return app.Save(timer)
	}
	if create("invalid") == nil {
		t.Fatal("accepted invalid action")
	}
	if err := create("wake"); err != nil {
		t.Fatal(err)
	}
	if create("shutdown") == nil {
		t.Fatal("accepted conflicting timer")
	}
	for _, step := range []struct {
		offset time.Duration
		count  int
	}{{-time.Second, 0}, {0, 1}, {time.Second, 0}} {
		got, err := takeTimers(app, at.Add(step.offset))
		if err != nil || len(got) != step.count {
			t.Fatalf("offset %s: got %d timers, err %v", step.offset, len(got), err)
		}
	}
	if err := create("shutdown"); err != nil {
		t.Fatal(err)
	}
	if err := app.Delete(device); err != nil {
		t.Fatal(err)
	}
	if count, err := app.CountRecords(timers); err != nil || count != 0 {
		t.Fatalf("orphaned timers: %d, err %v", count, err)
	}
}
