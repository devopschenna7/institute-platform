package student_test

import (
	"context"
	"errors"
	"testing"

	applicationstudent "institute-platform/backend/internal/application/student"
	domain "institute-platform/backend/internal/domain/student"
)

type fakeRepo struct {
	err     error
	created *domain.Student
	updated *domain.Student
}

func (f *fakeRepo) Create(_ context.Context, s *domain.Student) error {
	f.created = s
	return f.err
}
func (f *fakeRepo) GetByID(_ context.Context, id int64) (*domain.Student, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &domain.Student{ID: id}, nil
}
func (f *fakeRepo) GetByEmail(context.Context, string) (*domain.Student, error) { return nil, nil }
func (f *fakeRepo) GetByStudentCode(context.Context, string) (*domain.Student, error) {
	return nil, nil
}
func (f *fakeRepo) GetAll(context.Context) ([]domain.Student, error) {
	return []domain.Student{{ID: 1}, {ID: 2}}, f.err
}
func (f *fakeRepo) Update(_ context.Context, s *domain.Student) error {
	f.updated = s
	return f.err
}
func (f *fakeRepo) GetDashboard(_ context.Context, id int64) (*domain.Dashboard, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &domain.Dashboard{Student: domain.Student{ID: id}}, nil
}

func TestStudentServiceDelegates(t *testing.T) {
	ctx := context.Background()
	repo := &fakeRepo{}
	svc := applicationstudent.NewService(repo)

	s := &domain.Student{Name: "A"}
	if err := svc.CreateStudent(ctx, s); err != nil || repo.created != s {
		t.Fatal("CreateStudent")
	}
	if got, err := svc.GetStudent(ctx, 3); err != nil || got.ID != 3 {
		t.Fatal("GetStudent")
	}
	if got, err := svc.GetStudents(ctx); err != nil || len(got) != 2 {
		t.Fatal("GetStudents")
	}
	if err := svc.UpdateStudent(ctx, s); err != nil || repo.updated != s {
		t.Fatal("UpdateStudent")
	}
	if d, err := svc.GetDashboard(ctx, 8); err != nil || d.Student.ID != 8 {
		t.Fatal("GetDashboard")
	}
}

func TestStudentServicePropagatesErrors(t *testing.T) {
	ctx := context.Background()
	boom := errors.New("boom")
	svc := applicationstudent.NewService(&fakeRepo{err: boom})

	if err := svc.CreateStudent(ctx, &domain.Student{}); !errors.Is(err, boom) {
		t.Fatal("CreateStudent")
	}
	if _, err := svc.GetStudent(ctx, 1); !errors.Is(err, boom) {
		t.Fatal("GetStudent")
	}
	if _, err := svc.GetStudents(ctx); !errors.Is(err, boom) {
		t.Fatal("GetStudents")
	}
	if err := svc.UpdateStudent(ctx, &domain.Student{}); !errors.Is(err, boom) {
		t.Fatal("UpdateStudent")
	}
	if _, err := svc.GetDashboard(ctx, 1); !errors.Is(err, boom) {
		t.Fatal("GetDashboard")
	}
}
