package server

import (
	"testing"
	"time"

	"github.com/johnny4091-allstar/aurora-media-server/internal/config"
)

func TestNextRun(t *testing.T) {
	at := func(s string) time.Time {
		v, err := time.ParseInLocation("2006-01-02 15:04", s, time.Local)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	started := at("2026-03-04 10:00") // a Wednesday
	never := time.Time{}
	cases := []struct {
		name string
		sch  config.TaskSchedule
		last time.Time
		want time.Time
	}{
		{"off", config.TaskSchedule{Mode: "off"}, at("2026-03-04 09:00"), never},
		{"every 15 minutes", config.TaskSchedule{Mode: "interval", Minutes: 15}, at("2026-03-04 10:20"), at("2026-03-04 10:35")},
		{"interval, never ran: after the server settles", config.TaskSchedule{Mode: "interval", Minutes: 60}, never, at("2026-03-04 10:05")},
		{"daily, later today", config.TaskSchedule{Mode: "daily", At: "23:30"}, at("2026-03-04 10:01"), at("2026-03-04 23:30")},
		{"daily, already ran today", config.TaskSchedule{Mode: "daily", At: "03:00"}, at("2026-03-04 03:00"), at("2026-03-05 03:00")},
		{"daily, never ran: waits for the time", config.TaskSchedule{Mode: "daily", At: "03:00"}, never, at("2026-03-05 03:00")},
		{"daily, missed while the PC was off", config.TaskSchedule{Mode: "daily", At: "03:00"}, at("2026-03-01 03:00"), at("2026-03-02 03:00")},
		{"daily, chosen after today's time had passed", config.TaskSchedule{Mode: "daily", At: "03:00", Since: at("2026-03-04 09:00").Unix()}, at("2026-03-03 20:00"), at("2026-03-05 03:00")},
		{"weekly, Saturday and Sunday", config.TaskSchedule{Mode: "weekly", At: "08:15", Days: []int{0, 6}}, at("2026-03-04 10:00"), at("2026-03-07 08:15")},
		{"weekly, same day later", config.TaskSchedule{Mode: "weekly", At: "18:00", Days: []int{3}}, at("2026-03-04 10:00"), at("2026-03-04 18:00")},
		{"weekly, same day already past", config.TaskSchedule{Mode: "weekly", At: "09:00", Days: []int{3}}, at("2026-03-04 10:00"), at("2026-03-11 09:00")},
	}
	for _, c := range cases {
		if got := nextRun(c.sch, c.last, started); !got.Equal(c.want) {
			t.Errorf("%s: next run %v, want %v", c.name, got, c.want)
		}
	}
	for _, bad := range []config.TaskSchedule{{Mode: "interval", Minutes: 1}, {Mode: "interval", Minutes: 99999}, {Mode: "daily", At: "25:00"}, {Mode: "daily", At: "3pm"},
		{Mode: "weekly", At: "03:00"}, {Mode: "weekly", At: "03:00", Days: []int{7}}, {Mode: "sometimes"}} {
		if checkSchedule(&bad) == "" {
			t.Errorf("schedule %+v was accepted", bad)
		}
	}
	ok := config.TaskSchedule{Mode: "weekly", At: "03:00", Days: []int{6, 1, 6}, Minutes: 9}
	if msg := checkSchedule(&ok); msg != "" || len(ok.Days) != 2 || ok.Days[0] != 1 || ok.Minutes != 0 {
		t.Errorf("tidying a weekly schedule: %q %+v", msg, ok)
	}
}
