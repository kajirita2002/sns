package postgres

import (
	"strings"

	"github.com/kajirita2002/sns/go/pkg/errcode"
)

type sortKey string

const (
	sortCreatedDesc sortKey = "created_desc"
	sortCreatedAsc  sortKey = "created_asc"
	sortIdDesc      sortKey = "id_desc"
	sortIdAsc       sortKey = "id_asc"
)

func getKeysetOp(key sortKey) (string, error) {
	if strings.HasSuffix(string(key), "_desc") {
		return "<", nil
	}
	if strings.HasSuffix(string(key), "_asc") {
		return ">", nil
	}
	return "", errcode.NewInternal("invalid sort key naming: %s", key)
}

func normalizePageSize(ps int32) int {
	if ps <= 0 {
		return defaultPageSize
	}
	if ps > maxPageSize {
		return maxPageSize
	}
	return int(ps)
}

func resolveOrder(orderBy string) (sortKey, error) {
	switch sortKey(orderBy) {
	case sortCreatedDesc, "":
		return sortCreatedDesc, nil
	case sortCreatedAsc:
		return sortCreatedAsc, nil
	case sortIdDesc:
		return sortIdDesc, nil
	case sortIdAsc:
		return sortIdAsc, nil
	default:
		return "", errcode.NewInternal("invalid OrderBy")
	}
}
