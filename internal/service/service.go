package service

import (
	"github.com/BitofferHub/UTimeMaster/internal/biz"
	pb "github.com/BitofferHub/proto_center/api/xtimer/v1"
	"github.com/google/wire"
)

// ProviderSet is service providers.
var ProviderSet = wire.NewSet(NewUTimeMasterService)

type UTimeMasterService struct {
	pb.UnimplementedXTimerServer
	timerUC     *biz.UTimeMasterUseCase
	schedulerUC *biz.SchedulerUseCase
	migratorUC  *biz.MigratorUseCase
}

func NewUTimeMasterService(timerUC *biz.UTimeMasterUseCase, schedulerUC *biz.SchedulerUseCase, migratorUC *biz.MigratorUseCase) *UTimeMasterService {
	return &UTimeMasterService{timerUC: timerUC, schedulerUC: schedulerUC, migratorUC: migratorUC}
}
