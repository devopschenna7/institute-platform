package course_test

import (
	"context"
	"errors"
	"testing"

	applicationcourse "institute-platform/backend/internal/application/course"
	domaincourse "institute-platform/backend/internal/domain/course"
)

type fakeRepo struct {
	courses  []domaincourse.Course
	err      error
	gotSlug  string
	slugHits int
}

func (f *fakeRepo) GetAll(context.Context) ([]domaincourse.Course, error) {
	return f.courses, f.err
}

func (f *fakeRepo) GetBySlug(_ context.Context, slug string) (*domaincourse.Course, error) {
	f.slugHits++
	f.gotSlug = slug
	if f.err != nil {
		return nil, f.err
	}
	for i := range f.courses {
		if f.courses[i].Slug == slug {
			return &f.courses[i], nil
		}
	}
	return nil, domaincourse.ErrNotFound
}

func TestGetCourses(t *testing.T) {
	repo := &fakeRepo{courses: []domaincourse.Course{{ID: 1, Slug: "go"}, {ID: 2, Slug: "react"}}}
	got, err := applicationcourse.NewService(repo).GetCourses(context.Background())
	if err != nil || len(got) != 2 {
		t.Fatalf("got %v, %v", got, err)
	}

	repo.err = errors.New("db")
	if _, err := applicationcourse.NewService(repo).GetCourses(context.Background()); err == nil {
		t.Fatal("expected error")
	}
}

func TestGetCourseBySlug(t *testing.T) {
	repo := &fakeRepo{courses: []domaincourse.Course{{ID: 1, Slug: "go"}}}
	svc := applicationcourse.NewService(repo)
	ctx := context.Background()

	c, err := svc.GetCourseBySlug(ctx, "  go ")
	if err != nil || c.ID != 1 || repo.gotSlug != "go" {
		t.Fatalf("slug should be trimmed: %v %v %q", c, err, repo.gotSlug)
	}

	for _, s := range []string{"", "   "} {
		if _, err := svc.GetCourseBySlug(ctx, s); err == nil {
			t.Fatalf("expected error for %q", s)
		}
	}
	if repo.slugHits != 1 {
		t.Fatal("repository must not be hit for blank slug")
	}

	if _, err := svc.GetCourseBySlug(ctx, "missing"); !errors.Is(err, domaincourse.ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
