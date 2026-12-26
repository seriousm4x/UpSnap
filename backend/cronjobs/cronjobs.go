package cronjobs

import (
	"sync"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
	"github.com/robfig/cron/v3"
	"github.com/seriousm4x/upsnap/iptracking"
	"github.com/seriousm4x/upsnap/logging"
	"github.com/seriousm4x/upsnap/networking"
	"github.com/seriousm4x/upsnap/uptime"
)

var (
	PingRunning         = false
	WakeShutdownRunning = false
	CronPing            = cron.New(cron.WithParser(cron.NewParser(
		cron.SecondOptional | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow,
	)))
	CronWakeShutdown = cron.New(cron.WithParser(cron.NewParser(
		cron.SecondOptional | cron.Minute | cron.Hour | cron.Dom | cron.Month | cron.Dow,
	)))
)

func SetPingJobs(app core.App, history *uptime.Recorder) {
	log := logging.Logger(app)
	// remove existing jobs
	for _, job := range CronPing.Entries() {
		CronPing.Remove(job.ID)
	}

	settingsPrivateRecords, err := app.FindAllRecords("settings_private")
	if err != nil {
		log.Error("Failed to load private settings", "error", err)
		return
	}

	CronPing.AddFunc(settingsPrivateRecords[0].GetString("interval"), func() {
		// skip cron if no realtime clients connected and lazy_ping is turned on
		realtimeClients := len(app.SubscriptionsBroker().Clients())
		if realtimeClients == 0 && settingsPrivateRecords[0].GetBool("lazy_ping") {
			return
		}

		devices, err := app.FindAllRecords("devices")
		if err != nil {
			log.Error("Failed to load devices for ping job", "error", err)
			return
		}

		// expand ports field
		merr := app.ExpandRecords(devices, []string{"ports"}, nil)
		if len(merr) > 0 {
			log.Error("Failed to expand device ports", "errors", merr)
			return
		}

		for _, device := range devices {
			// ping device
			go func(d *core.Record) {
				status := d.GetString("status")
				if status == "pending" {
					return
				}
				isUp, err := networking.PingDevice(d)
				if err != nil {
					log.Error("Failed to ping device", "device", d.GetString("name"), "error", err)
				} else if err := history.Record(app, d.Id, time.Now(), isUp); err != nil {
					log.Error("Failed to record uptime", "device", d.Id, "error", err)
				}
				if isUp {
					if status == "online" {
						return
					}
					d.Set("status", "online")
					if err := app.Save(d); err != nil {
						log.Error("Failed to save device status", "device", d.GetString("name"), "error", err)
					} else {
						log.Info("Device turned on", "device", d.GetString("name"))
					}
				} else {
					if status == "offline" {
						return
					}
					d.Set("status", "offline")
					if err := app.Save(d); err != nil {
						log.Error("Failed to save device status", "device", d.GetString("name"), "error", err)
					} else {
						log.Info("Device turned off", "device", d.GetString("name"))
					}
				}
			}(device)

			// ping ports
			go func(d *core.Record) {
				ports, err := app.FindRecordsByIds("ports", d.GetStringSlice("ports"))
				if err != nil {
					log.Error("Failed to load device ports", "device", d.GetString("name"), "error", err)
					return
				}
				deviceIP, resolveErr := networking.ResolveToIPAddr(d.GetString("ip"))
				if resolveErr != nil {
					log.Error("Failed to resolve device IP", "device", d.GetString("name"), "error", resolveErr)
				}
				for _, port := range ports {
					isUp := false
					// No IP found means the device is down.
					if resolveErr == nil && deviceIP != "" {
						var checkErr error
						isUp, checkErr = networking.CheckPort(deviceIP, port.GetString("number"))
						if checkErr != nil {
							log.Error("Failed to check port", "device", d.GetString("name"), "port", port.GetString("number"), "error", checkErr)
						}
					}
					if isUp != port.GetBool("status") {
						port.Set("status", isUp)
						if err := app.Save(port); err != nil {
							log.Error("Failed to save port status", "device", d.GetString("name"), "port", port.GetString("number"), "error", err)
						}
					}
				}
			}(device)
		}
	})

	// update ip addresses of opted-in devices from a periodic arp scan
	trackIpInterval := settingsPrivateRecords[0].GetString("track_ip_interval")
	if trackIpInterval != "" {
		if _, err := CronPing.AddFunc(trackIpInterval, func() {
			// pause scans if no realtime clients connected and lazy_ping is
			// turned on; a catch-up sweep runs when the next client connects
			realtimeClients := len(app.SubscriptionsBroker().Clients())
			iptracking.PeriodicSweep(app, realtimeClients == 0 && settingsPrivateRecords[0].GetBool("lazy_ping"))
		}); err != nil {
			log.Error("Failed to add IP tracking cron job", "error", err)
		}
	}
}

func SetWakeShutdownJobs(app core.App) {
	log := logging.Logger(app)
	// remove existing jobs
	for _, job := range CronWakeShutdown.Entries() {
		CronWakeShutdown.Remove(job.ID)
	}
	CronWakeShutdown.AddFunc("*/5 * * * * *", func() {
		runTimers(app, time.Now())
	})

	devices, err := app.FindAllRecords("devices")
	if err != nil {
		log.Error("Failed to load devices for wake and shutdown jobs", "error", err)
		return
	}
	for _, dev := range devices {
		wake_cron := dev.GetString("wake_cron")
		wake_cron_enabled := dev.GetBool("wake_cron_enabled")
		shutdown_cron := dev.GetString("shutdown_cron")
		shutdown_cron_enabled := dev.GetBool("shutdown_cron_enabled")

		if wake_cron_enabled && wake_cron != "" {
			_, err := CronWakeShutdown.AddFunc(wake_cron, func() {
				runScheduled(app, dev.Id, "wake", "cron")
			})
			if err != nil {
				log.Error("Failed to add wake cron job", "device", dev.GetString("name"), "error", err)
			}
		}

		if shutdown_cron_enabled && shutdown_cron != "" {
			_, err := CronWakeShutdown.AddFunc(shutdown_cron, func() {
				runScheduled(app, dev.Id, "shutdown", "cron")
			})
			if err != nil {
				log.Error("Failed to add shutdown cron job", "device", dev.GetString("name"), "error", err)
			}
		}
	}
}

func takeTimers(app core.App, now time.Time) ([]*core.Record, error) {
	var due []*core.Record
	err := app.RunInTransaction(func(tx core.App) error {
		at, err := types.ParseDateTime(now)
		if err != nil {
			return err
		}
		due, err = tx.FindRecordsByFilter("power_timers", "due <= {:now}", "due", 0, 0, dbx.Params{"now": at.String()})
		if err != nil {
			return err
		}
		for _, timer := range due {
			if err := tx.Delete(timer); err != nil {
				return err
			}
		}
		return nil
	})
	return due, err
}

func runTimers(app core.App, now time.Time) {
	due, err := takeTimers(app, now)
	if err != nil {
		logging.Logger(app).Error("Failed to collect power timers", "error", err)
		return
	}
	for _, timer := range due {
		// Never replay a stale shutdown after an extended outage.
		if now.Sub(timer.GetDateTime("due").Time()) > time.Minute {
			logging.Logger(app).Warn("Skipped expired timer", "device", timer.GetString("device"))
			continue
		}
		go runScheduled(app, timer.GetString("device"), timer.GetString("action"), "timer")
	}
}

var scheduled sync.Map

func runScheduled(app core.App, id, action, trigger string) {
	if action != "wake" && action != "shutdown" {
		return
	}
	if _, running := scheduled.LoadOrStore(id, true); running {
		return
	}
	defer scheduled.Delete(id)
	log := logging.Logger(app)
	d, err := app.FindRecordById("devices", id)
	if err != nil {
		log.Error("Failed to load scheduled device", "device", id, "error", err)
		return
	}
	if d.GetString("status") == "pending" || (action == "shutdown" && d.GetString("shutdown_cmd") == "") {
		return
	}
	// Lazy ping can leave the stored status stale while the dashboard is closed.
	online, err := networking.PingDevice(d)
	if err != nil {
		log.Error("Scheduled ping failed", "device", id, "error", err)
		return
	}
	if online == (action == "wake") {
		return
	}
	d.Set("status", "pending")
	if err := app.Save(d); err != nil {
		log.Error("Failed to save pending status", "device", id, "error", err)
		return
	}
	if action == "wake" {
		err = networking.WakeDevice(app, d, trigger)
	} else {
		err = networking.ShutdownDevice(app, d, trigger)
	}
	if err != nil {
		log.Error("Scheduled action failed", "action", action, "device", id, "error", err)
	} else {
		online = !online
	}
	if online {
		d.Set("status", "online")
	} else {
		d.Set("status", "offline")
	}
	if err := app.Save(d); err != nil {
		log.Error("Failed to save scheduled device status", "device", id, "error", err)
	}
}

func StartWakeShutdown() {
	WakeShutdownRunning = true
	go CronWakeShutdown.Run()

}

func StopWakeShutdown(app core.App) {
	if WakeShutdownRunning {
		logging.Logger(app).Info("Stopping wake and shutdown cron jobs")
		CronWakeShutdown.Stop()
	}
	WakeShutdownRunning = false
}

func StartPing() {
	PingRunning = true
	go CronPing.Run()
}

func StopPing(app core.App) {
	if PingRunning {
		logging.Logger(app).Info("Stopping ping cron jobs")
		CronPing.Stop()
	}
	PingRunning = false
}

func StopAll(app core.App) {
	StopPing(app)
	StopWakeShutdown(app)
}
