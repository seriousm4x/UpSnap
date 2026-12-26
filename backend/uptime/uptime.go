package uptime

import (
	"slices"
	"sync"
	"time"

	"ganigeorgiev.com/pocketbase/dbx"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

const (
	online  = 1
	offline = 2
)

var states = [...]string{"", "online", "offline", "mixed"}

type Config struct {
	Enabled         bool
	Range, Interval int64 // seconds
}

func Settings(record *core.Record) Config {
	return Config{
		Enabled:  record.GetBool("uptime_enabled"),
		Range:    int64(record.GetInt("uptime_range")),
		Interval: int64(record.GetInt("uptime_interval")),
	}
}

func (c Config) Valid() bool {
	return c.Interval >= 10 && c.Interval <= 86400 && c.Range >= 900 && c.Range <= 604800 &&
		c.Range%c.Interval == 0 && c.Range/c.Interval >= 2 && c.Range/c.Interval <= 168
}

// Recorder skips repeated results within an interval across concurrent ping jobs.
type Recorder struct {
	mu     sync.Mutex
	config Config
	bucket int64
	seen   map[string]int
}

func (r *Recorder) Configure(config Config) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if config != r.config {
		r.config = config
		r.seen = nil
	}
}

func (r *Recorder) Record(app core.App, device string, at time.Time, up bool) error {
	state := offline
	if up {
		state = online
	}
	r.mu.Lock()
	cfg := r.config
	if !cfg.Enabled || !cfg.Valid() {
		r.mu.Unlock()
		return nil
	}
	bucket := at.Unix() / cfg.Interval
	if r.seen == nil || bucket > r.bucket {
		r.bucket = bucket
		r.seen = make(map[string]int)
	}
	known := bucket == r.bucket && r.seen[device]&state != 0
	r.mu.Unlock()
	if known {
		return nil
	}

	err := app.RunInTransaction(func(tx core.App) error {
		// Settings may have changed while waiting for the database writer.
		r.mu.Lock()
		changed := r.config != cfg
		r.mu.Unlock()
		if changed {
			return nil
		}
		collection, err := tx.FindCollectionByNameOrId("device_uptime")
		if err != nil {
			return err
		}
		slot := bucket % (cfg.Range / cfg.Interval)
		records, err := tx.FindAllRecords(collection, dbx.HashExp{"device": device, "slot": slot})
		if err != nil {
			return err
		}
		var record *core.Record
		value := states[state]
		if len(records) == 0 {
			record = core.NewRecord(collection)
			record.Set("device", device)
			record.Set("slot", slot)
		} else {
			record = records[0]
			previous := record.GetDateTime("minute").Time().Unix() / cfg.Interval
			if previous > bucket {
				return nil
			}
			if previous == bucket {
				if old := record.GetString("state"); old == value || old == "mixed" {
					return nil
				}
				value = "mixed"
			}
		}
		record.Set("minute", time.Unix(bucket*cfg.Interval, 0).UTC())
		record.Set("state", value)
		return tx.Save(record)
	})
	if err == nil {
		r.mu.Lock()
		if cfg == r.config && bucket == r.bucket && r.seen != nil {
			r.seen[device] |= state
		}
		r.mu.Unlock()
	}
	return err
}

type History struct {
	Start    int64 `json:"start"`
	Interval int64 `json:"interval"`
	Samples  []int `json:"samples"`
}

// Only attach history to devices already authorized by PocketBase's list rule.
func (r *Recorder) Attach(app core.App, devices []*core.Record, at time.Time) error {
	r.mu.Lock()
	cfg := r.config
	r.mu.Unlock()
	if !cfg.Enabled || !cfg.Valid() || len(devices) == 0 {
		return nil
	}
	window := cfg.Range / cfg.Interval
	first := at.Unix()/cfg.Interval - window + 1
	ids := make([]any, 0, len(devices))
	history := make(map[string]*History, len(devices))
	for _, d := range devices {
		ids = append(ids, d.Id)
		history[d.Id] = &History{Start: first * cfg.Interval, Interval: cfg.Interval, Samples: make([]int, window)}
	}
	rows, err := app.FindAllRecords("device_uptime", dbx.In("device", ids...))
	if err != nil {
		return err
	}
	for _, row := range rows {
		index := row.GetDateTime("minute").Time().Unix()/cfg.Interval - first
		if index < 0 || index >= window {
			continue
		}
		if state := slices.Index(states[:], row.GetString("state")); state > 0 {
			history[row.GetString("device")].Samples[index] |= state
		}
	}
	for _, d := range devices {
		d.WithCustomData(true).Set("uptime", history[d.Id])
	}
	return nil
}
