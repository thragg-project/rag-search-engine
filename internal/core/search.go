package core

type Storage struct {
	ID             int64
	Collection     string
	EmbeddingModel string
	Dimensions     int
}

type SearchRequest struct {
	Query      string
	StorageIDs []int64
	Limit      int
}

type Match struct {
	PointID  string
	Score    float32
	Text     string
	Metadata map[string]any
}

type StorageResult struct {
	StorageID int64
	Matches   []Match
}
