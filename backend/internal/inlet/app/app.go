package app

import (
	"context"

	// this service api
	"github.com/fino-apps/inlet/backend/internal/inlet/app/mapper"
	"github.com/fino-apps/inlet/backend/internal/inlet/domain/model"
	"github.com/fino-apps/inlet/backend/internal/inlet/domain/service"
	"github.com/fino-apps/inlet/backend/pkg/errcode"
	pb "github.com/fino-apps/inlet/go/inlet/v1"
	"github.com/fino-io/core/go/fino/core"
	"github.com/fino-io/finokit/logs"
)

type ServiceDeps struct {
	Workspace service.IInletService
}

type inletServer struct {
	pb.UnimplementedInletServiceServer

	workspace service.IInletService
}

// NewService wires the generated transport server to the application service.
func NewService(deps ServiceDeps) pb.InletServiceServer {
	return inletServer{
		workspace: deps.Workspace,
	}
}

// GetWorkspace implements Interface. fino:req-fields
func (s inletServer) GetWorkspace(ctx context.Context, in *pb.GetWorkspaceRequest) (*pb.WorkspaceView, error) {
	logs.Ctx(ctx).Debugw("GetWorkspace")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid get_workspace request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	result, err := s.workspace.Overview(ctx)
	if err != nil {
		return nil, mapError(ctx, "get_workspace", err)
	}

	return mapper.ToWorkspaceView(result), nil
}

// SaveRoot implements Interface. fino:req-fields 1=Path
func (s inletServer) SaveRoot(ctx context.Context, in *pb.SaveRootRequest) (*core.Null, error) {
	logs.Ctx(ctx).Debugw("SaveRoot")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid save_root request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	if err := s.workspace.AddRoot(ctx, in.GetPath()); err != nil {
		return nil, mapError(ctx, "save_root", err)
	}

	logs.Ctx(ctx).Infow("root saved", "path", in.GetPath())
	return &core.Null{}, nil
}

// SaveConnection implements Interface. fino:req-fields 1=Id,2=Name,3=Url,4=Username,5=Password
func (s inletServer) SaveConnection(ctx context.Context, in *pb.SaveConnectionRequest) (*core.Null, error) {
	logs.Ctx(ctx).Debugw("SaveConnection")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid save_connection request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	err := s.workspace.Connect(ctx, model.ConnectInput{
		ID:       in.GetId(),
		Name:     in.GetName(),
		URL:      in.GetUrl(),
		Username: in.GetUsername(),
		Password: in.GetPassword(),
	})
	if err != nil {
		return nil, mapError(ctx, "save_connection", err)
	}

	logs.Ctx(ctx).Infow("connection saved", "source_id", in.GetId(), "name", in.GetName())
	return &core.Null{}, nil
}

// RemoveSource implements Interface. fino:req-fields 1=Id
func (s inletServer) RemoveSource(ctx context.Context, in *pb.RemoveSourceRequest) (*core.Null, error) {
	logs.Ctx(ctx).Debugw("RemoveSource")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid remove_source request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	if err := s.workspace.Remove(ctx, in.GetId()); err != nil {
		return nil, mapError(ctx, "remove_source", err)
	}

	logs.Ctx(ctx).Infow("source removed", "source_id", in.GetId())
	return &core.Null{}, nil
}

// ListFiles implements Interface. fino:req-fields 1=Location
func (s inletServer) ListFiles(ctx context.Context, in *pb.ListFilesRequest) (*pb.ListFilesResponse, error) {
	logs.Ctx(ctx).Debugw("ListFiles")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid list_files request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	files, err := s.workspace.Files(ctx, mapper.ToModelLocation(in.GetLocation()))
	if err != nil {
		return nil, mapError(ctx, "list_files", err)
	}

	return &pb.ListFilesResponse{
		Files: mapper.ToFileViews(files),
	}, nil
}

// CreateFolder implements Interface. fino:req-fields 1=Location
func (s inletServer) CreateFolder(ctx context.Context, in *pb.CreateFolderRequest) (*core.Null, error) {
	logs.Ctx(ctx).Debugw("CreateFolder")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid create_folder request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	if err := s.workspace.Create(ctx, mapper.ToModelLocation(in.GetLocation())); err != nil {
		return nil, mapError(ctx, "create_folder", err)
	}

	logs.Ctx(ctx).Infow("folder created")
	return &core.Null{}, nil
}

// RenameFile implements Interface. fino:req-fields 1=Location,2=Name
func (s inletServer) RenameFile(ctx context.Context, in *pb.RenameFileRequest) (*core.Null, error) {
	logs.Ctx(ctx).Debugw("RenameFile")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid rename_file request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	if err := s.workspace.Rename(ctx, mapper.ToModelLocation(in.GetLocation()), in.GetName()); err != nil {
		return nil, mapError(ctx, "rename_file", err)
	}

	logs.Ctx(ctx).Infow("file renamed")
	return &core.Null{}, nil
}

// DeleteFile implements Interface. fino:req-fields 1=Location
func (s inletServer) DeleteFile(ctx context.Context, in *pb.DeleteFileRequest) (*core.Null, error) {
	logs.Ctx(ctx).Debugw("DeleteFile")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid delete_file request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	if err := s.workspace.Delete(ctx, mapper.ToModelLocation(in.GetLocation())); err != nil {
		return nil, mapError(ctx, "delete_file", err)
	}

	logs.Ctx(ctx).Infow("file deleted")
	return &core.Null{}, nil
}

// SaveTask implements Interface. fino:req-fields 1=Id,2=Name,3=Source,4=Target
func (s inletServer) SaveTask(ctx context.Context, in *pb.SaveTaskRequest) (*core.Null, error) {
	logs.Ctx(ctx).Debugw("SaveTask")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid save_task request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	err := s.workspace.SaveTask(ctx, model.TaskInput{
		ID:     in.GetId(),
		Name:   in.GetName(),
		Source: mapper.ToModelLocation(in.GetSource()),
		Target: mapper.ToModelLocation(in.GetTarget()),
	})
	if err != nil {
		return nil, mapError(ctx, "save_task", err)
	}

	logs.Ctx(ctx).Infow("task saved", "task_id", in.GetId(), "name", in.GetName())
	return &core.Null{}, nil
}

// DeleteTask implements Interface. fino:req-fields 1=Id
func (s inletServer) DeleteTask(ctx context.Context, in *pb.DeleteTaskRequest) (*core.Null, error) {
	logs.Ctx(ctx).Debugw("DeleteTask")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid delete_task request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	if err := s.workspace.DeleteTask(ctx, in.GetId()); err != nil {
		return nil, mapError(ctx, "delete_task", err)
	}

	logs.Ctx(ctx).Infow("task deleted", "task_id", in.GetId())
	return &core.Null{}, nil
}

// RunTask implements Interface. fino:req-fields 1=Id
func (s inletServer) RunTask(ctx context.Context, in *pb.RunTaskRequest) (*core.Null, error) {
	logs.Ctx(ctx).Debugw("RunTask")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid run_task request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	if err := s.workspace.Enqueue(ctx, in.GetId(), nil, model.Location{}); err != nil {
		return nil, mapError(ctx, "run_task", err)
	}

	logs.Ctx(ctx).Infow("task queued", "task_id", in.GetId())
	return &core.Null{}, nil
}

// EnqueueTransfer implements Interface. fino:req-fields 1=Sources,2=Target
func (s inletServer) EnqueueTransfer(ctx context.Context, in *pb.EnqueueTransferRequest) (*core.Null, error) {
	logs.Ctx(ctx).Debugw("EnqueueTransfer")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid enqueue_transfer request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	err := s.workspace.Enqueue(
		ctx,
		"",
		mapper.ToModelLocations(in.GetSources()),
		mapper.ToModelLocation(in.GetTarget()),
	)
	if err != nil {
		return nil, mapError(ctx, "enqueue_transfer", err)
	}

	logs.Ctx(ctx).Infow("transfer queued", "count", len(in.GetSources()))
	return &core.Null{}, nil
}

// ListTransfers implements Interface. fino:req-fields 1=Before,2=TaskId,3=Limit
func (s inletServer) ListTransfers(ctx context.Context, in *pb.ListTransfersRequest) (*pb.ListTransfersResponse, error) {
	logs.Ctx(ctx).Debugw("ListTransfers")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid list_transfers request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	result, err := s.workspace.Transfers(ctx, in.GetBefore(), in.GetTaskId(), int(in.GetLimit()))
	if err != nil {
		return nil, mapError(ctx, "list_transfers", err)
	}

	return mapper.ToListTransfersResponse(result), nil
}

// CancelTransfer implements Interface. fino:req-fields 1=Id
func (s inletServer) CancelTransfer(ctx context.Context, in *pb.CancelTransferRequest) (*core.Null, error) {
	logs.Ctx(ctx).Debugw("CancelTransfer")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid cancel_transfer request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	if err := s.workspace.Cancel(ctx, in.GetId()); err != nil {
		return nil, mapError(ctx, "cancel_transfer", err)
	}

	logs.Ctx(ctx).Infow("transfer canceled", "transfer_id", in.GetId())
	return &core.Null{}, nil
}

// RetryTransfer implements Interface. fino:req-fields 1=Id
func (s inletServer) RetryTransfer(ctx context.Context, in *pb.RetryTransferRequest) (*core.Null, error) {
	logs.Ctx(ctx).Debugw("RetryTransfer")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid retry_transfer request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	if err := s.workspace.Retry(ctx, in.GetId()); err != nil {
		return nil, mapError(ctx, "retry_transfer", err)
	}

	logs.Ctx(ctx).Infow("transfer retried", "transfer_id", in.GetId())
	return &core.Null{}, nil
}

// ClearTransfer implements Interface. fino:req-fields 1=Id,2=Finished
func (s inletServer) ClearTransfer(ctx context.Context, in *pb.ClearTransferRequest) (*core.Null, error) {
	logs.Ctx(ctx).Debugw("ClearTransfer")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid clear_transfer request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	if err := s.workspace.Clear(ctx, in.GetId(), in.GetFinished()); err != nil {
		return nil, mapError(ctx, "clear_transfer", err)
	}

	logs.Ctx(ctx).Infow("transfer cleared", "transfer_id", in.GetId(), "finished", in.GetFinished())
	return &core.Null{}, nil
}
