package eval

import (
	"context"
	"time"

	"github.com/agungmyid-git/idnbot/internal/scheduler"
)

// StartSchedule menjalankan evaluasi sesuai ekspresi cron 5 kolom (mis.
// "0 2 * * 0" = Minggu 02:00) sampai ctx dibatalkan. Ekspresi tidak valid
// mengembalikan error segera.
func (r *Runner) StartSchedule(ctx context.Context, cronExpr string) error {
	if _, err := scheduler.NextRun(cronExpr, scheduler.Now()); err != nil {
		return err
	}
	go func() {
		for {
			next, err := scheduler.NextRun(cronExpr, scheduler.Now())
			if err != nil {
				return
			}
			timer := time.NewTimer(time.Until(next))
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
			if _, err := r.RunSync(ctx); err != nil && r.log != nil {
				r.log.Warn("evaluasi terjadwal dilewati", "error", err)
			}
		}
	}()
	return nil
}
