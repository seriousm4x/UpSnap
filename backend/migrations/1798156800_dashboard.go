package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(func(app core.App) error {
		devices, err := app.FindCollectionByNameOrId("devices")
		if err != nil {
			return err
		}
		devices.Fields.Add(&core.TextField{Name: "icon", Max: 16})
		const mac = `(?:[a-fA-F0-9]{2}(?::[a-fA-F0-9]{2}){5}|[a-fA-F0-9]{2}(?:-[a-fA-F0-9]{2}){5})`
		devices.Fields.Add(&core.TextField{Name: "wake_macs", Max: 143, Pattern: "^" + mac + "(?:," + mac + "){0,7}$"})
		if err := app.Save(devices); err != nil {
			return err
		}

		timers := core.NewBaseCollection("power_timers")
		timers.Fields.Add(
			&core.RelationField{Name: "device", CollectionId: devices.Id, Required: true, CascadeDelete: true},
			&core.SelectField{Name: "action", Values: []string{"wake", "shutdown"}, Required: true},
			&core.DateField{Name: "due", Required: true},
		)
		timers.AddIndex("idx_power_timer_device", true, "device", "")
		timers.AddIndex("idx_power_timer_due", false, "due", "")
		return app.Save(timers)
	}, func(app core.App) error {
		timers, err := app.FindCollectionByNameOrId("power_timers")
		if err != nil {
			return err
		}
		if err := app.Delete(timers); err != nil {
			return err
		}
		devices, err := app.FindCollectionByNameOrId("devices")
		if err != nil {
			return err
		}
		devices.Fields.RemoveByName("icon")
		devices.Fields.RemoveByName("wake_macs")
		return app.Save(devices)
	})
}
