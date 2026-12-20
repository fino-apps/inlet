package repo

import (
	"context"

	"github.com/fino-apps/inlet/backend/internal/inlet/domain/model"
)

//go:generate mockgen -destination=mocks/task.go -package=mocks . ITaskRepo
type ITaskRepo interface {
	GetTask(ctx context.Context, id model.TaskID) (*model.Task, error)
	ListTasks(ctx context.Context, query model.ListTaskQuery) (model.ListTaskResult, error)
	CreateTask(ctx context.Context, entity *model.Task) (*model.Task, error)
	UpdateTask(ctx context.Context, entity *model.Task, updateMask []string) error
	DeleteTask(ctx context.Context, id model.TaskID) error
}
