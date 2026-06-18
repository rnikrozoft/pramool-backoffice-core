package repository

import "strings"

type ListSort struct {
	Column string
	Desc   bool
}

func ParseListSort(sortKey, order string, allowed map[string]string, defaultColumn string) ListSort {
	key := strings.TrimSpace(sortKey)
	col, ok := allowed[key]
	if !ok {
		col = defaultColumn
	}
	desc := strings.EqualFold(strings.TrimSpace(order), "desc")
	if key != "" && ok {
		return ListSort{Column: col, Desc: desc}
	}
	if key == "" {
		return ListSort{Column: defaultColumn, Desc: true}
	}
	return ListSort{Column: defaultColumn, Desc: desc}
}

func (s ListSort) SQL() string {
	if s.Desc {
		return s.Column + " DESC NULLS LAST"
	}
	return s.Column + " ASC NULLS LAST"
}
