package routes

import (
	"context"

	"github.com/rapide-go/rapide"
	"github.com/rapide-go/rapide/cache"
	schedule "github.com/rapide-go/rapide/console/scheduling"
	applog "github.com/rapide-go/rapide/log"
)

func init() {
	rapide.RegisterSchedule(RegisterSchedule)
}

// RegisterSchedule defines recurring tasks.
func RegisterSchedule(s *schedule.Scheduler) {
	s.Call(func(ctx context.Context) error {
		if mem, ok := cache.Cache().(*cache.Memory); ok {
			mem.Sweep()
		}
		applog.Debug("schedule: swept expired cache entries")
		return nil
	}).Name("cache:sweep").EveryFiveMinutes().WithoutOverlapping()

	s.Call(func(ctx context.Context) error {
		applog.Info("schedule: daily heartbeat")
		return nil
	}).Name("app:heartbeat").DailyAt("00:00").WithoutOverlapping()
}
