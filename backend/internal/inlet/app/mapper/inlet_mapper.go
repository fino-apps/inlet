package mapper

import (
	"github.com/fino-apps/inlet/backend/internal/inlet/domain/model"
	pb "github.com/fino-apps/inlet/go/inlet/v1"
)

func ToModelLocation(loc *pb.Location) model.Location {
	if loc == nil {
		return model.Location{}
	}
	return model.Location{
		SourceID: loc.SourceId,
		Path:     loc.Path,
	}
}

func ToModelLocations(locs []*pb.Location) []model.Location {
	if len(locs) == 0 {
		return nil
	}
	out := make([]model.Location, 0, len(locs))
	for _, loc := range locs {
		out = append(out, ToModelLocation(loc))
	}
	return out
}

func ToProtoLocation(loc model.Location) *pb.Location {
	return &pb.Location{
		SourceId: loc.SourceID,
		Path:     loc.Path,
	}
}

func SourceItemToView(item model.SourceItem) *pb.SourceView {
	if item.Source == nil {
		return nil
	}
	src := item.Source
	return &pb.SourceView{
		Id:       string(src.ID()),
		Name:     src.Name(),
		Path:     src.Path(),
		Url:      src.Url(),
		Username: src.Username(),
		Access:   item.Access,
	}
}

func TaskToView(task *model.Task) *pb.TaskView {
	if task == nil {
		return nil
	}
	return &pb.TaskView{
		Id:   string(task.ID()),
		Name: task.Name(),
		Source: &pb.Location{
			SourceId: task.SourceId(),
			Path:     task.SourcePath(),
		},
		Target: &pb.Location{
			SourceId: task.TargetSourceId(),
			Path:     task.TargetPath(),
		},
	}
}

func ToFileView(entry *model.FileEntry) *pb.FileView {
	if entry == nil {
		return nil
	}
	return &pb.FileView{
		Name:      entry.Name,
		Directory: entry.Directory,
		Size:      entry.Size,
		Modified:  entry.Modified,
	}
}

func ToFileViews(entries []*model.FileEntry) []*pb.FileView {
	if len(entries) == 0 {
		return nil
	}
	out := make([]*pb.FileView, 0, len(entries))
	for _, entry := range entries {
		out = append(out, ToFileView(entry))
	}
	return out
}

func TransferToView(job *model.Transfer) *pb.TransferView {
	if job == nil {
		return nil
	}
	return &pb.TransferView{
		Id:     string(job.ID()),
		TaskId: job.TaskId(),
		Source: &pb.Location{
			SourceId: job.SourceId(),
			Path:     job.SourcePath(),
		},
		Target: &pb.Location{
			SourceId: job.TargetSourceId(),
			Path:     job.TargetPath(),
		},
		Status:     job.Status(),
		Updated:    job.UpdatedMs(),
		Bytes:      job.Bytes(),
		Total:      job.Total(),
		Copied:     job.Copied(),
		Skipped:    job.Skipped(),
		Conflicts:  job.Conflicts(),
		Failed:     job.Failed(),
		Details:    job.Details(),
		Current:    job.Current(),
		SourceName: job.SourceName(),
		TargetName: job.TargetName(),
		Policy:     job.Policy(),
		RetryOf:    job.RetryOf(),
		Phase:      job.Phase(),
		FileSize:   job.FileSize(),
		FileBytes:  job.FileBytes(),
	}
}

func TransfersToViews(jobs []*model.Transfer) []*pb.TransferView {
	if len(jobs) == 0 {
		return nil
	}
	out := make([]*pb.TransferView, 0, len(jobs))
	for _, job := range jobs {
		out = append(out, TransferToView(job))
	}
	return out
}

func ToWorkspaceView(overview *model.WorkspaceOverview) *pb.WorkspaceView {
	if overview == nil {
		return nil
	}
	sources := make([]*pb.SourceView, 0, len(overview.Sources))
	for _, item := range overview.Sources {
		sources = append(sources, SourceItemToView(item))
	}
	tasks := make([]*pb.TaskView, 0, len(overview.Tasks))
	for _, task := range overview.Tasks {
		tasks = append(tasks, TaskToView(task))
	}
	return &pb.WorkspaceView{
		Shares:  overview.Shares,
		Sources: sources,
		Tasks:   tasks,
	}
}

func ToListTransfersResponse(list *model.TransferList) *pb.ListTransfersResponse {
	if list == nil {
		return nil
	}
	return &pb.ListTransfersResponse{
		Transfers:        TransfersToViews(list.Transfers),
		NextBefore:       list.NextBefore,
		ActiveCount:      list.ActiveCount,
		Running:          TransferToView(list.Running),
		LatestTasks:      TransfersToViews(list.LatestTasks),
		CompletionId:     list.CompletionID,
		CompletionStatus: list.CompletionStatus,
	}
}
