package repo

import (
	"context"
	"fmt"

	"github.com/fino-apps/inlet/backend/internal/inlet/domain/model"
	domainrepo "github.com/fino-apps/inlet/backend/internal/inlet/domain/repo"
	"github.com/fino-apps/inlet/backend/internal/inlet/infra/repo/dao"
	repomapper "github.com/fino-apps/inlet/backend/internal/inlet/infra/repo/mapper"
	"github.com/fino-io/core/go/fino/core"
	"github.com/fino-io/finokit/pagination"
)

var _ domainrepo.ITaskRepo = (*TaskRepoImpl)(nil)

type TaskRepoDeps struct {
	TaskDao        dao.ITaskDao
	PageTokenCodec *pagination.CursorCodec
}

type TaskRepoImpl struct {
	taskDao        dao.ITaskDao
	pageTokenCodec *pagination.CursorCodec
}

func NewTaskRepo(deps TaskRepoDeps) domainrepo.ITaskRepo {
	return &TaskRepoImpl{
		taskDao:        deps.TaskDao,
		pageTokenCodec: deps.PageTokenCodec,
	}
}

func (r *TaskRepoImpl) GetTask(ctx context.Context, id model.TaskID) (*model.Task, error) {
	if r.taskDao == nil {
		return nil, fmt.Errorf("task dao is nil")
	}

	record, err := r.taskDao.Get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get task %s: %w", id, err)
	}

	return repomapper.RecordToTask(record), nil
}

func (r *TaskRepoImpl) ListTasks(ctx context.Context, query model.ListTaskQuery) (model.ListTaskResult, error) {
	if r.taskDao == nil {
		return model.ListTaskResult{}, fmt.Errorf("task dao is nil")
	}

	afterID, pageSize, binding, err := pagination.ResolveKeyset(r.pageTokenCodec, query.PageToken, query.PageSize, "task", query.Filter)
	if err != nil {
		return model.ListTaskResult{}, core.NewBadRequestError("resolve task pagination: %v", err)
	}

	records, err := r.taskDao.List(ctx, query.Filter, model.TaskID(afterID), pageSize+1)
	if err != nil {
		return model.ListTaskResult{}, fmt.Errorf("list tasks: %w", err)
	}

	var totalCount int32
	if !query.SkipTotalCount {
		total, countErr := r.taskDao.Count(ctx, query.Filter)
		if countErr != nil {
			return model.ListTaskResult{}, fmt.Errorf("count tasks: %w", countErr)
		}
		totalCount = clampInt32(total)
	}

	nextPageToken := ""
	if len(records) > pageSize {
		records = records[:pageSize]
		nextPageToken, err = r.pageTokenCodec.EncodeKeyset(string(records[len(records)-1].ID), binding)
		if err != nil {
			return model.ListTaskResult{}, fmt.Errorf("failed to encode page token: %w", err)
		}
	}

	return model.ListTaskResult{
		Items:         repomapper.RecordsToTasks(records),
		TotalCount:    totalCount,
		NextPageToken: nextPageToken,
	}, nil
}

func (r *TaskRepoImpl) CreateTask(ctx context.Context, entity *model.Task) (*model.Task, error) {
	if entity == nil {
		return nil, fmt.Errorf("task is nil")
	}

	if r.taskDao == nil {
		return nil, fmt.Errorf("task dao is nil")
	}

	record := repomapper.TaskToRecord(entity)
	if _, err := r.taskDao.Create(ctx, record); err != nil {
		return nil, fmt.Errorf("create task: %w", err)
	}

	return repomapper.RecordToTask(record), nil
}

func (r *TaskRepoImpl) UpdateTask(ctx context.Context, entity *model.Task, updateMask []string) error {
	if entity == nil {
		return fmt.Errorf("task is nil")
	}

	if r.taskDao == nil {
		return fmt.Errorf("task dao is nil")
	}

	snapshot := entity.Snapshot()
	if err := r.taskDao.Update(ctx, snapshot.ID, repomapper.TaskFields(snapshot, updateMask)); err != nil {
		return fmt.Errorf("update task %s: %w", snapshot.ID, err)
	}

	return nil
}

func (r *TaskRepoImpl) DeleteTask(ctx context.Context, id model.TaskID) error {
	if r.taskDao == nil {
		return fmt.Errorf("task dao is nil")
	}

	if err := r.taskDao.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete task %s: %w", id, err)
	}

	return nil
}
