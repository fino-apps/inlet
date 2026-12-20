package app

import (
	"context"
	"strings"

	"github.com/fino-io/finokit/logs"

	// this service api
	"github.com/fino-apps/inlet/backend/internal/inlet/domain/service"
	"github.com/fino-apps/inlet/backend/pkg/errcode"
	pb "github.com/fino-apps/inlet/go/inlet/v1"
	"github.com/fino-io/core/go/fino/core"
)

type ServiceDeps struct {
	Workspace *service.Workspace
}

type inletServer struct {
	pb.UnimplementedInletServiceServer

	workspace *service.Workspace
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

	result, err := s.workspace.Overview()
	return result, publicError(err)
}

// SaveRoot implements Interface. fino:req-fields 1=Path
func (s inletServer) SaveRoot(ctx context.Context, in *pb.SaveRootRequest) (*core.Null, error) {
	logs.Ctx(ctx).Debugw("SaveRoot")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid save_root request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	return &core.Null{}, publicError(s.workspace.AddRoot(in.Path))
}

// SaveConnection implements Interface. fino:req-fields 1=Id,2=Name,3=Url,4=Username,5=Password
func (s inletServer) SaveConnection(ctx context.Context, in *pb.SaveConnectionRequest) (*core.Null, error) {
	logs.Ctx(ctx).Debugw("SaveConnection")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid save_connection request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	return &core.Null{}, publicError(s.workspace.Connect(ctx, &pb.SourceView{
		Id:       in.Id,
		Name:     strings.TrimSpace(in.Name),
		Url:      strings.TrimSpace(in.Url),
		Username: in.Username,
	}, in.Password))
}

// RemoveSource implements Interface. fino:req-fields 1=Id
func (s inletServer) RemoveSource(ctx context.Context, in *pb.RemoveSourceRequest) (*core.Null, error) {
	logs.Ctx(ctx).Debugw("RemoveSource")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid remove_source request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	return &core.Null{}, publicError(s.workspace.Remove(in.Id))
}

// ListFiles implements Interface. fino:req-fields 1=Location
func (s inletServer) ListFiles(ctx context.Context, in *pb.ListFilesRequest) (*pb.ListFilesResponse, error) {
	logs.Ctx(ctx).Debugw("ListFiles")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid list_files request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	result, err := s.workspace.Files(ctx, in.Location)
	return result, publicError(err)
}

// CreateFolder implements Interface. fino:req-fields 1=Location
func (s inletServer) CreateFolder(ctx context.Context, in *pb.CreateFolderRequest) (*core.Null, error) {
	logs.Ctx(ctx).Debugw("CreateFolder")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid create_folder request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	return &core.Null{}, publicError(s.workspace.Create(ctx, in.Location))
}

// RenameFile implements Interface. fino:req-fields 1=Location,2=Name
func (s inletServer) RenameFile(ctx context.Context, in *pb.RenameFileRequest) (*core.Null, error) {
	logs.Ctx(ctx).Debugw("RenameFile")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid rename_file request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	return &core.Null{}, publicError(s.workspace.Rename(ctx, in.Location, in.Name))
}

// DeleteFile implements Interface. fino:req-fields 1=Location
func (s inletServer) DeleteFile(ctx context.Context, in *pb.DeleteFileRequest) (*core.Null, error) {
	logs.Ctx(ctx).Debugw("DeleteFile")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid delete_file request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	return &core.Null{}, publicError(s.workspace.Delete(ctx, in.Location))
}

// SaveTask implements Interface. fino:req-fields 1=Id,2=Name,3=Source,4=Target
func (s inletServer) SaveTask(ctx context.Context, in *pb.SaveTaskRequest) (*core.Null, error) {
	logs.Ctx(ctx).Debugw("SaveTask")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid save_task request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	return &core.Null{}, publicError(s.workspace.SaveTask(&pb.TaskView{
		Id:     in.Id,
		Name:   strings.TrimSpace(in.Name),
		Source: in.Source,
		Target: in.Target,
	}))
}

// DeleteTask implements Interface. fino:req-fields 1=Id
func (s inletServer) DeleteTask(ctx context.Context, in *pb.DeleteTaskRequest) (*core.Null, error) {
	logs.Ctx(ctx).Debugw("DeleteTask")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid delete_task request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	return &core.Null{}, publicError(s.workspace.DeleteTask(in.Id))
}

// RunTask implements Interface. fino:req-fields 1=Id
func (s inletServer) RunTask(ctx context.Context, in *pb.RunTaskRequest) (*core.Null, error) {
	logs.Ctx(ctx).Debugw("RunTask")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid run_task request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	return &core.Null{}, publicError(s.workspace.Enqueue(in.Id, nil, nil))
}

// EnqueueTransfer implements Interface. fino:req-fields 1=Sources,2=Target
func (s inletServer) EnqueueTransfer(ctx context.Context, in *pb.EnqueueTransferRequest) (*core.Null, error) {
	logs.Ctx(ctx).Debugw("EnqueueTransfer")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid enqueue_transfer request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	return &core.Null{}, publicError(s.workspace.Enqueue("", in.Sources, in.Target))
}

// ListTransfers implements Interface. fino:req-fields 1=Before,2=TaskId,3=Limit
func (s inletServer) ListTransfers(ctx context.Context, in *pb.ListTransfersRequest) (*pb.ListTransfersResponse, error) {
	logs.Ctx(ctx).Debugw("ListTransfers")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid list_transfers request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	result, err := s.workspace.Transfers(in.Before, in.TaskId, int(in.Limit))
	return result, publicError(err)
}

// CancelTransfer implements Interface. fino:req-fields 1=Id
func (s inletServer) CancelTransfer(ctx context.Context, in *pb.CancelTransferRequest) (*core.Null, error) {
	logs.Ctx(ctx).Debugw("CancelTransfer")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid cancel_transfer request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	return &core.Null{}, publicError(s.workspace.Cancel(in.Id))
}

// RetryTransfer implements Interface. fino:req-fields 1=Id
func (s inletServer) RetryTransfer(ctx context.Context, in *pb.RetryTransferRequest) (*core.Null, error) {
	logs.Ctx(ctx).Debugw("RetryTransfer")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid retry_transfer request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	return &core.Null{}, publicError(s.workspace.Retry(in.Id))
}

// ClearTransfer implements Interface. fino:req-fields 1=Id,2=Finished
func (s inletServer) ClearTransfer(ctx context.Context, in *pb.ClearTransferRequest) (*core.Null, error) {
	logs.Ctx(ctx).Debugw("ClearTransfer")
	if in == nil {
		logs.Ctx(ctx).Warnw("invalid clear_transfer request", "reason", "request_missing")
		return nil, errcode.NewInletRequestMissing()
	}

	return &core.Null{}, publicError(s.workspace.Clear(in.Id, in.Finished))
}
