package migrations

import (
	"fmt"
	"slices"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(func(app core.App) error {
		devices, err := app.FindCollectionByNameOrId("devices")
		if err != nil {
			return err
		}

		// The first history implementation had no collection metadata. Import
		// its samples inside PocketBase's migration transaction.
		const name = "device_uptime"
		var legacy []struct {
			Device string
			Minute int64
			State  int
		}
		if app.HasTable(name) {
			columns, err := app.TableColumns(name)
			if err != nil {
				return err
			}
			if !slices.Equal(columns, []string{"device", "slot", "minute", "state"}) {
				return fmt.Errorf("unexpected %s schema; refusing to replace it", name)
			}
			if err := app.DB().Select("device", "minute", "state").From(name).All(&legacy); err != nil {
				return err
			}
			if err := app.DeleteTable(name); err != nil {
				return err
			}
		}

		history := core.NewBaseCollection(name)
		states := []string{"online", "offline", "mixed"}
		history.Fields.Add(
			&core.RelationField{Name: "device", CollectionId: devices.Id, Required: true, CascadeDelete: true},
			&core.NumberField{Name: "slot", OnlyInt: true, Min: new(0.0), Max: new(59.0)},
			&core.DateField{Name: "minute", Required: true},
			&core.SelectField{Name: "state", Values: states, Required: true},
		)
		history.AddIndex("idx_device_uptime_slot", true, "device, slot", "")
		if err := app.Save(history); err != nil {
			return err
		}
		for _, sample := range legacy {
			if sample.State < 1 || sample.State > len(states) {
				return fmt.Errorf("invalid uptime state %d for device %s", sample.State, sample.Device)
			}
			record := core.NewRecord(history)
			record.Set("device", sample.Device)
			record.Set("slot", sample.Minute%60)
			record.Set("minute", time.Unix(sample.Minute*60, 0).UTC())
			record.Set("state", states[sample.State-1])
			if err := app.Save(record); err != nil {
				return err
			}
		}
		return nil
	}, func(app core.App) error {
		history, err := app.FindCollectionByNameOrId("device_uptime")
		if err != nil {
			return err
		}
		return app.Delete(history)
	})
}
