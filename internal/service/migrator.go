package service

import (
	"context"
)

func (s *UTimeMasterService) MigratorTimer(ctx context.Context) error {
	return s.migratorUC.BatchMigratorTimer(ctx)
}
