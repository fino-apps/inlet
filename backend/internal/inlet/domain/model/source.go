package model

type SourceFilter struct {
	IDs []SourceID
}

func (s *Source) IsLocal() bool {
	return s != nil && s.Path() != ""
}

func (s *Source) Equal(other *Source) bool {
	if s == nil || other == nil {
		return s == other
	}
	return s.ID() == other.ID() &&
		s.Name() == other.Name() &&
		s.Path() == other.Path() &&
		s.Url() == other.Url() &&
		s.Username() == other.Username()
}
