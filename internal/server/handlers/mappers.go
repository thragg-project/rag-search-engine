package handlers

import (
	"github.com/thragg-project/rag-search-engine/internal/core"
	"github.com/thragg-project/rag-search-engine/internal/server/gen"
)

func mapEntity(source core.Entity) gen.Entity {
	return gen.Entity{
		Id:     *source.Id,
		Field1: source.Field1,
		Field2: int32(source.Field2),
	}
}
