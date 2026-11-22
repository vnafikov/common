package slices

func Transform[T, R any](entities []T, transformFunc func(entity *T) R) []R {
	newEntities := make([]R, len(entities))
	for i := range entities {
		newEntities[i] = transformFunc(&entities[i])
	}
	return newEntities
}

func TransformPtr[T, R any](entities []*T, transformFunc func(entity *T) R) []R {
	newEntities := make([]R, len(entities))
	for i, entity := range entities {
		newEntities[i] = transformFunc(entity)
	}
	return newEntities
}
