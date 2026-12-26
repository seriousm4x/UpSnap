package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(func(app core.App) error {
		settings, err := app.FindCollectionByNameOrId("settings_public")
		if err != nil {
			return err
		}
		settings.Fields.Add(
			&core.BoolField{Name: "uptime_enabled"},
			&core.NumberField{Name: "uptime_range", Required: true, OnlyInt: true, Min: new(900.0), Max: new(604800.0)},
			&core.NumberField{Name: "uptime_interval", Required: true, OnlyInt: true, Min: new(10.0), Max: new(86400.0)},
		)
		if err := app.Save(settings); err != nil {
			return err
		}
		records, err := app.FindAllRecords(settings)
		if err != nil {
			return err
		}
		for _, record := range records {
			record.Set("uptime_enabled", true)
			record.Set("uptime_range", 3600)
			record.Set("uptime_interval", 60)
			if err := app.Save(record); err != nil {
				return err
			}
		}
		history, err := app.FindCollectionByNameOrId("device_uptime")
		if err != nil {
			return err
		}
		history.Fields.GetByName("slot").(*core.NumberField).Max = new(119.0)
		return app.Save(history)
	}, func(app core.App) error {
		settings, err := app.FindCollectionByNameOrId("settings_public")
		if err != nil {
			return err
		}
		for _, name := range []string{"uptime_enabled", "uptime_range", "uptime_interval"} {
			settings.Fields.RemoveByName(name)
		}
		if err := app.Save(settings); err != nil {
			return err
		}
		history, err := app.FindCollectionByNameOrId("device_uptime")
		if err != nil {
			return err
		}
		extra, err := app.FindRecordsByFilter(history, "slot >= 60", "", 0, 0)
		if err != nil {
			return err
		}
		for _, row := range extra {
			if err := app.Delete(row); err != nil {
				return err
			}
		}
		history.Fields.GetByName("slot").(*core.NumberField).Max = new(59.0)
		return app.Save(history)
	})
}
