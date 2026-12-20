package model

import (
	"encoding/json"
	"slices"
)

type TransferFilter struct {
	IDs      []TransferID
	TaskId   string
	BeforeID TransferID
}

func (t *Transfer) IsActive() bool {
	return t != nil && (t.Status() == "running" || t.Status() == "queued")
}

func (t *Transfer) Details() []string {
	if t == nil || t.DetailsJson() == "" || t.DetailsJson() == "[]" {
		return nil
	}
	var out []string
	if err := json.Unmarshal([]byte(t.DetailsJson()), &out); err != nil {
		return nil
	}
	return out
}

func EncodeDetails(details []string) string {
	if len(details) == 0 {
		return "[]"
	}
	data, err := json.Marshal(details)
	if err != nil {
		return "[]"
	}
	return string(data)
}

func (t *Transfer) Clone() *Transfer {
	if t == nil {
		return nil
	}
	return RebuildTransfer(t.Snapshot())
}

func (t *Transfer) CloneWithDetails(details []string) *Transfer {
	if t == nil {
		return nil
	}
	snap := t.Snapshot()
	snap.DetailsJson = EncodeDetails(slices.Clone(details))
	return RebuildTransfer(snap)
}
