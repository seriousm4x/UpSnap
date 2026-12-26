package migrations

import (
	"errors"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

func init() {
	m.Register(func(app core.App) error {
		history, err := app.FindCollectionByNameOrId("device_uptime")
		if err != nil {
			return err
		}
		history.Fields.GetByName("slot").(*core.NumberField).Max = new(167.0)
		return app.Save(history)
	}, func(app core.App) error {
		settings, err := app.FindAllRecords("settings_public")
		if err != nil {
			return err
		}
		for _, record := range settings {
			if record.GetInt("uptime_range") > 120*record.GetInt("uptime_interval") {
				return errors.New("select at most 120 uptime intervals before rolling back")
			}
		}
		history, err := app.FindCollectionByNameOrId("device_uptime")
		if err != nil {
			return err
		}
		extra, err := app.FindRecordsByFilter(history, "slot >= 120", "", 0, 0)
		if err != nil {
			return err
		}
		for _, row := range extra {
			if err := app.Delete(row); err != nil {
				return err
			}
		}
		history.Fields.GetByName("slot").(*core.NumberField).Max = new(119.0)
		return app.Save(history)
	})
}
