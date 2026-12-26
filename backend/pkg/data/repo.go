package data

import (
	"context"

	"github.com/noire02qwq/score-maker-hub/backend/pkg/biz"
)

// TaskRepo 抽象任务持久化接口（Docker 版使用 MySQL 8.0，下期 Wails 桌面版无缝切 SQLite）。
type TaskRepo interface {
	List(ctx context.Context, statusFilter string) ([]biz.Task, error)
	Get(ctx context.Context, id string) (*biz.Task, error)
	Create(ctx context.Context, t *biz.Task) error
	Update(ctx context.Context, t *biz.Task) error
	Delete(ctx context.Context, id string) error
	Ping(ctx context.Context) error
	Mode() string
}

// SettingRepo 抽象全局设置键值接口。
type SettingRepo interface {
	GetAll(ctx context.Context) (map[string]string, error)
	Set(ctx context.Context, key, value string) error
	Ping(ctx context.Context) error
}
