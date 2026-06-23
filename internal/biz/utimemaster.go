package biz

import (
	"context"
	"fmt"
	"github.com/BitofferHub/UTimeMaster/internal/conf"
	"github.com/BitofferHub/UTimeMaster/internal/constant"
	"github.com/BitofferHub/UTimeMaster/internal/utils"
	"github.com/BitofferHub/pkg/middlewares/lock"
	"github.com/BitofferHub/pkg/middlewares/log"
	context2 "golang.org/x/net/context"
	"time"
)

const defaultEnableGapSeconds = 3

// 表定义也需要放在biz层, 还是为了解耦biz与data层
type Timer struct {
	TimerId         int64 `gorm:"column:id"`
	App             string
	Name            string
	Status          int
	Cron            string
	NotifyHTTPParam string     `gorm:"column:notify_http_param;NOT NULL" json:"notify_http_param,omitempty"` // Http 回调参数
	CreateTime      *time.Time `gorm:"column:create_time;default:null"`
	ModifyTime      *time.Time `gorm:"column:modify_time;default:null"`
}

// TableName 表名
func (p *Timer) TableName() string {
	return "utime_master_timer"
}

func (t *Timer) BatchTasksFromTimer(executeTimes []time.Time) []*TimerTask {
	tasks := make([]*TimerTask, 0, len(executeTimes))
	for _, executeTime := range executeTimes {
		tasks = append(tasks, &TimerTask{
			App:      t.App,
			TimerID:  t.TimerId,
			Status:   constant.NotRunned.ToInt(),
			RunTimer: executeTime.UnixMilli(),
		})
	}
	return tasks
}

// TimerRepo is a Greater timerRepo.
type TimerRepo interface {
	Save(context.Context, *Timer) (*Timer, error)
	Update(context.Context, *Timer) (*Timer, error)
	FindByID(context.Context, int64) (*Timer, error)
	FindByStatus(context.Context, int) ([]*Timer, error)
	Delete(context.Context, int64) error
}

// utimeMasterUseCase is a User usecase.
type UTimeMasterUseCase struct {
	confData  *conf.Data
	timerRepo TimerRepo
	taskRepo  TimerTaskRepo
	taskCache TaskCache
	tm        Transaction
	muc       *MigratorUseCase
}

// NewUserUseCase new a User usecase.
func NewUTimeMasterUseCase(confData *conf.Data, timerRepo TimerRepo, taskRepo TimerTaskRepo, taskCache TaskCache, tm Transaction, muc *MigratorUseCase) *UTimeMasterUseCase {
	return &UTimeMasterUseCase{confData: confData, timerRepo: timerRepo, taskRepo: taskRepo, taskCache: taskCache, tm: tm, muc: muc}
}

func (uc *UTimeMasterUseCase) DisableTimer(ctx context.Context, app string, timerId int64) error {
	// 1. 抢同一把分布式锁（与 EnableTimer 互斥）
	locker := lock.NewRedisLock(utils.GetEnableLockKey(app),
		lock.WithExpireSeconds(defaultEnableGapSeconds),
		lock.WithWatchDogMode())
	defer func(locker *lock.RedisLock, ctx context2.Context) {
		err := locker.Unlock(ctx)
		if err != nil {
			log.ErrorContextf(ctx, "DisableTimer 自动解锁失败: %v", err)
		}
	}(locker, ctx)

	err := locker.Lock(ctx)
	if err != nil {
		log.InfoContextf(ctx, "去激活操作过于频繁，请稍后再试！app=%s", app)
		// 抢锁失败, 直接跳过执行, 下一轮
		return nil
	}

	// 2. 开启事务
	return uc.tm.InTx(ctx, func(ctx context.Context) error {
		// 3. 数据库获取 Timer
		timer, err := uc.timerRepo.FindByID(ctx, timerId)
		if err != nil {
			log.ErrorContextf(ctx, "去激活失败，timer不存在: timerId=%d, err: %v", timerId, err)
			return err
		}

		// 4. 校验状态：必须是已启用才能去激活
		if timer.Status != constant.Enabled.ToInt() {
			return fmt.Errorf("Timer非Enabled状态，去激活失败，timerId:: %d", timerId)
		}

		// 5. 改回未启用状态
		timer.Status = constant.Unabled.ToInt()
		_, err = uc.timerRepo.Update(ctx, timer)
		if err != nil {
			log.ErrorContextf(ctx, "去激活失败，更新状态失败: timerId=%d, err: %v", timerId, err)
			return err
		}

		return nil
	})
}

func (uc *UTimeMasterUseCase) CreateTimer(ctx context.Context, g *Timer) (*Timer, error) {
	return uc.timerRepo.Save(ctx, g)
}

func (uc *UTimeMasterUseCase) EnableTimer(ctx context.Context, app string, timerId int64) error {
	// 限制激活和去激活频次
	locker := lock.NewRedisLock(utils.GetEnableLockKey(app),
		lock.WithExpireSeconds(defaultEnableGapSeconds),
		lock.WithWatchDogMode())
	defer func(locker *lock.RedisLock, ctx context2.Context) {
		err := locker.Unlock(ctx)
		if err != nil {
			log.ErrorContextf(ctx, "EnableTimer 自动解锁失败", err.Error())
		}
	}(locker, ctx)
	err := locker.Lock(ctx)
	if err != nil {
		log.InfoContextf(ctx, "激活/去激活操作过于频繁，请稍后再试！", err.Error())
		// 抢锁失败, 直接跳过执行, 下一轮
		return nil
	}

	// 开启事务
	uc.tm.InTx(ctx, func(ctx context.Context) error {
		// 1. 数据库获取Timer
		timer, err := uc.timerRepo.FindByID(ctx, timerId)
		if err != nil {
			log.ErrorContextf(ctx, "激活失败，timer不存在：timerId, err: %v", err)
			return err
		}

		// 2. 校验状态
		if timer.Status != constant.Unabled.ToInt() {
			return fmt.Errorf("Timer非Unable状态，激活失败，timerId:: %d", timerId)
		}

		// 修改timer为激活状态
		timer.Status = constant.Enabled.ToInt()
		_, err = uc.timerRepo.Update(ctx, timer)
		if err != nil {
			log.ErrorContextf(ctx, "激活失败，timer不存在：timerId, err: %v", err)
			return err
		}

		// 迁移数据
		if err := uc.muc.MigratorTimer(ctx, timer); err != nil {
			log.ErrorContextf(ctx, "迁移timer失败: %v", err)
			return err
		}
		return nil
	})
	return nil
}
