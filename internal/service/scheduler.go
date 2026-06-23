package service

import (
	"context"
)

func (s *UTimeMasterService) ScheduleTask(ctx context.Context) error {
	return s.schedulerUC.Work(ctx)
}
