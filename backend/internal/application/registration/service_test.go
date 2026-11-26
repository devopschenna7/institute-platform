package registration_test

import (
	"context"
	"errors"
	"testing"

	applicationregistration "institute-platform/backend/internal/application/registration"
	domain "institute-platform/backend/internal/domain/registration"
)

type fakeRepo struct {
	existing  *domain.Registration
	getErr    error
	createErr error
	created   *domain.Registration
	updatedID int64
	updatedTo domain.Status
}

func (f *fakeRepo) Create(_ context.Context, r *domain.Registration) error {
	if f.createErr != nil {
		return f.createErr
	}
	r.ID = 7
	f.created = r
	return nil
}
func (f *fakeRepo) GetByID(_ context.Context, id int64) (*domain.Registration, error) {
	return &domain.Registration{ID: id}, f.getErr
}
func (f *fakeRepo) GetByStudentID(_ context.Context, id int64) ([]domain.Registration, error) {
	return []domain.Registration{{StudentID: id}}, f.getErr
}
func (f *fakeRepo) GetByCourseID(_ context.Context, id int64) ([]domain.Registration, error) {
	return []domain.Registration{{CourseID: id}}, f.getErr
}
func (f *fakeRepo) GetByStudentAndCourse(context.Context, int64, int64) (*domain.Registration, error) {
	return f.existing, f.getErr
}
func (f *fakeRepo) UpdateStatus(_ context.Context, id int64, s domain.Status) error {
	f.updatedID, f.updatedTo = id, s
	return nil
}

func TestCreateRegistration(t *testing.T) {
	ctx := context.Background()

	t.Run("creates pending registration", func(t *testing.T) {
		repo := &fakeRepo{}
		got, err := applicationregistration.NewService(repo).CreateRegistration(ctx, 1, 2)
		if err != nil {
			t.Fatal(err)
		}
		if got.ID != 7 || got.StudentID != 1 || got.CourseID != 2 || got.Status != domain.StatusPending {
			t.Fatalf("unexpected: %+v", got)
		}
	})
	t.Run("duplicate rejected", func(t *testing.T) {
		repo := &fakeRepo{existing: &domain.Registration{ID: 1}}
		if _, err := applicationregistration.NewService(repo).CreateRegistration(ctx, 1, 2); err == nil {
			t.Fatal("expected duplicate error")
		}
		if repo.created != nil {
			t.Fatal("must not create duplicate")
		}
	})
	t.Run("lookup error propagates", func(t *testing.T) {
		boom := errors.New("boom")
		_, err := applicationregistration.NewService(&fakeRepo{getErr: boom}).CreateRegistration(ctx, 1, 2)
		if !errors.Is(err, boom) {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("create error propagates", func(t *testing.T) {
		boom := errors.New("boom")
		_, err := applicationregistration.NewService(&fakeRepo{createErr: boom}).CreateRegistration(ctx, 1, 2)
		if !errors.Is(err, boom) {
			t.Fatalf("got %v", err)
		}
	})
}

func TestPassThroughQueries(t *testing.T) {
	ctx := context.Background()
	repo := &fakeRepo{}
	svc := applicationregistration.NewService(repo)

	if r, _ := svc.GetRegistration(ctx, 5); r.ID != 5 {
		t.Fatal("GetRegistration")
	}
	if r, _ := svc.GetStudentRegistrations(ctx, 3); r[0].StudentID != 3 {
		t.Fatal("GetStudentRegistrations")
	}
	if r, _ := svc.GetCourseRegistrations(ctx, 4); r[0].CourseID != 4 {
		t.Fatal("GetCourseRegistrations")
	}
	if err := svc.UpdateStatus(ctx, 9, domain.StatusConfirmed); err != nil ||
		repo.updatedID != 9 || repo.updatedTo != domain.StatusConfirmed {
		t.Fatal("UpdateStatus")
	}
}
