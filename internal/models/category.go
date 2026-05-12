package models

type Category struct {
	id   int
	name string
}

var _id = 0

func New(name string) *Category {
	_id++
	return &Category{
		id:   _id,
		name: name,
	}
}
