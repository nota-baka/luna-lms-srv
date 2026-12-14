package postgres

import (
	"context"

	"Luna.LMS/server/entities"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CoursesWrapper struct {
	dbPool *pgxpool.Pool
}

func (w *CoursesWrapper) Add(c context.Context, crs *entities.Course) error {
	// TODO: implement me
	panic("implement me")
}

func (w *CoursesWrapper) GetPaged(c context.Context, page int, pageSize int) ([]entities.Course, error) {
	// TODO: implement me
	panic("implement me")
}

func (w *CoursesWrapper) Modify(c context.Context, crs *entities.Course) error {
	// TODO: implement me
	panic("implement me")
}

func (w *CoursesWrapper) Remove(c context.Context, id string) error {
	// TODO: implement me
	panic("implement me")
}
