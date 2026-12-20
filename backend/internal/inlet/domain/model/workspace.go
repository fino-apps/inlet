package model

type Location struct {
	SourceID string
	Path     string
}

func (l Location) Equal(other Location) bool {
	return l.SourceID == other.SourceID && l.Path == other.Path
}

type FileEntry struct {
	Name      string
	Directory bool
	Size      int64
	Modified  int64
}

type SourceItem struct {
	Source *Source
	Access string
}

type WorkspaceOverview struct {
	Shares  []string
	Sources []SourceItem
	Tasks   []*Task
}

type TransferList struct {
	Transfers        []*Transfer
	NextBefore       string
	ActiveCount      int32
	Running          *Transfer
	LatestTasks      []*Transfer
	CompletionID     string
	CompletionStatus string
}

type ConnectInput struct {
	ID       string
	Name     string
	URL      string
	Username string
	Password string
}

type TaskInput struct {
	ID     string
	Name   string
	Source Location
	Target Location
}
