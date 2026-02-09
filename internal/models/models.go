package models

import "fmt"

type Model interface {
	Table() string
	GetIntID() int64
}

func ToIntMap[T Model](entities []T) map[int64]T {
	m := make(map[int64]T, len(entities))
	for _, entity := range entities {
		m[entity.GetIntID()] = entity
	}
	return m
}

func ToStringMap[T Model](entities []T) map[string]*T {
	m := make(map[string]*T, len(entities))
	for i, entity := range entities {
		m[fmt.Sprint(entity.GetIntID())] = &entities[i]
	}
	return m
}
