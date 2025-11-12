package dto

type FollowEdge struct {
	ID        string
	Follower  string
	Followee  string
	CreatedAt int64
	DeletedAt int64
}

type FollowEdges []*FollowEdge

func (f *FollowEdge) FieldNames() []string {
	return []string{"ID", "Follower", "Followee"}
}

func (f *FollowEdge) FieldValues() []any {
	return []any{f.ID, f.Follower, f.Followee}
}

func (f *FollowEdge) MetaFieldNames() []string {
	return []string{"CreatedAt", "DeletedAt"}
}
