package auth_test

import (
	"context"
	"errors"
	"testing"

	applicationauth "institute-platform/backend/internal/application/auth"
	domainauth "institute-platform/backend/internal/domain/auth"
	domainstudent "institute-platform/backend/internal/domain/student"

	"golang.org/x/crypto/bcrypt"
)

type fakeAuthRepo struct {
	accounts   map[string]*domainauth.Account
	created    *domainauth.Account
	getErr     error
	createErr  error
	sessionErr error
	sessions   map[string]int64
	deleted    string
}

func newAuthRepo() *fakeAuthRepo {
	return &fakeAuthRepo{
		accounts: map[string]*domainauth.Account{},
		sessions: map[string]int64{},
	}
}

func (f *fakeAuthRepo) CreateAccount(_ context.Context, a *domainauth.Account) error {
	if f.createErr != nil {
		return f.createErr
	}
	f.created = a
	f.accounts[a.Email] = a
	return nil
}

func (f *fakeAuthRepo) GetAccountByEmail(_ context.Context, email string) (*domainauth.Account, error) {
	if f.getErr != nil {
		return nil, f.getErr
	}
	return f.accounts[email], nil
}

func (f *fakeAuthRepo) GetAccountByStudentID(context.Context, int64) (*domainauth.Account, error) {
	return nil, nil
}

func (f *fakeAuthRepo) CreateSession(_ context.Context, id int64) (string, error) {
	if f.sessionErr != nil {
		return "", f.sessionErr
	}
	f.sessions["sess-1"] = id
	return "sess-1", nil
}

func (f *fakeAuthRepo) GetSessionStudentID(_ context.Context, s string) (int64, error) {
	id, ok := f.sessions[s]
	if !ok {
		return 0, errors.New("not found")
	}
	return id, nil
}

func (f *fakeAuthRepo) DeleteSession(_ context.Context, s string) error {
	f.deleted = s
	delete(f.sessions, s)
	return nil
}

type fakeStudentRepo struct {
	created   *domainstudent.Student
	createErr error
}

func (f *fakeStudentRepo) Create(_ context.Context, s *domainstudent.Student) error {
	if f.createErr != nil {
		return f.createErr
	}
	s.ID = 42
	f.created = s
	return nil
}
func (f *fakeStudentRepo) GetByID(context.Context, int64) (*domainstudent.Student, error) {
	return nil, nil
}
func (f *fakeStudentRepo) GetByEmail(context.Context, string) (*domainstudent.Student, error) {
	return nil, nil
}
func (f *fakeStudentRepo) GetByStudentCode(context.Context, string) (*domainstudent.Student, error) {
	return nil, nil
}
func (f *fakeStudentRepo) GetAll(context.Context) ([]domainstudent.Student, error) { return nil, nil }
func (f *fakeStudentRepo) Update(context.Context, *domainstudent.Student) error      { return nil }
func (f *fakeStudentRepo) GetDashboard(context.Context, int64) (*domainstudent.Dashboard, error) {
	return nil, nil
}

func TestRegister_RequiredFields(t *testing.T) {
	cases := []struct{ name, code, email, pw string }{
		{"empty code", "", "a@b.c", "pw"},
		{"blank code", "   ", "a@b.c", "pw"},
		{"empty email", "S1", "  ", "pw"},
		{"empty password", "S1", "a@b.c", ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc := applicationauth.NewService(newAuthRepo(), &fakeStudentRepo{})
			if err := svc.Register(context.Background(), tc.code, tc.email, tc.pw); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestRegister_Success(t *testing.T) {
	repo := newAuthRepo()
	students := &fakeStudentRepo{}
	svc := applicationauth.NewService(repo, students)

	if err := svc.Register(context.Background(), " S100 ", "  User@Example.COM ", "secret"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if students.created == nil || students.created.StudentCode != "S100" || students.created.Email != "user@example.com" {
		t.Fatalf("student not normalized: %+v", students.created)
	}
	acc := repo.created
	if acc == nil {
		t.Fatal("account not created")
	}
	if acc.Email != "user@example.com" || acc.StudentID != 42 {
		t.Fatalf("unexpected account: %+v", acc)
	}
	if acc.PasswordHash == "secret" {
		t.Fatal("password stored in plaintext")
	}
	if bcrypt.CompareHashAndPassword([]byte(acc.PasswordHash), []byte("secret")) != nil {
		t.Fatal("hash does not match password")
	}
}

func TestRegister_AccountExists(t *testing.T) {
	repo := newAuthRepo()
	repo.accounts["a@b.c"] = &domainauth.Account{Email: "a@b.c"}
	svc := applicationauth.NewService(repo, &fakeStudentRepo{})

	err := svc.Register(context.Background(), "S1", "A@B.c", "pw")
	if !errors.Is(err, applicationauth.ErrAccountExists) {
		t.Fatalf("want ErrAccountExists, got %v", err)
	}
}

func TestRegister_RepositoryErrors(t *testing.T) {
	boom := errors.New("boom")

	t.Run("student create fails", func(t *testing.T) {
		svc := applicationauth.NewService(newAuthRepo(), &fakeStudentRepo{createErr: boom})
		if err := svc.Register(context.Background(), "S1", "a@b.c", "pw"); !errors.Is(err, boom) {
			t.Fatalf("want wrapped boom, got %v", err)
		}
	})
	t.Run("account lookup fails", func(t *testing.T) {
		repo := newAuthRepo()
		repo.getErr = boom
		svc := applicationauth.NewService(repo, &fakeStudentRepo{})
		if err := svc.Register(context.Background(), "S1", "a@b.c", "pw"); !errors.Is(err, boom) {
			t.Fatalf("want boom, got %v", err)
		}
	})
	t.Run("account create fails", func(t *testing.T) {
		repo := newAuthRepo()
		repo.createErr = boom
		svc := applicationauth.NewService(repo, &fakeStudentRepo{})
		if err := svc.Register(context.Background(), "S1", "a@b.c", "pw"); !errors.Is(err, boom) {
			t.Fatalf("want boom, got %v", err)
		}
	})
}

func registered(t *testing.T) (*applicationauth.Service, *fakeAuthRepo) {
	t.Helper()
	repo := newAuthRepo()
	svc := applicationauth.NewService(repo, &fakeStudentRepo{})
	if err := svc.Register(context.Background(), "S1", "a@b.c", "pw123"); err != nil {
		t.Fatal(err)
	}
	return svc, repo
}

func TestLogin(t *testing.T) {
	svc, repo := registered(t)
	ctx := context.Background()

	t.Run("success normalizes email", func(t *testing.T) {
		sid, err := svc.Login(ctx, "  A@B.C ", "pw123")
		if err != nil || sid != "sess-1" {
			t.Fatalf("got %q, %v", sid, err)
		}
		if repo.sessions["sess-1"] != 42 {
			t.Fatal("session not tied to student")
		}
	})
	t.Run("wrong password", func(t *testing.T) {
		if _, err := svc.Login(ctx, "a@b.c", "nope"); !errors.Is(err, applicationauth.ErrInvalidCredentials) {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("unknown account", func(t *testing.T) {
		if _, err := svc.Login(ctx, "x@y.z", "pw123"); !errors.Is(err, applicationauth.ErrInvalidCredentials) {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("lookup error is masked", func(t *testing.T) {
		repo.getErr = errors.New("db down")
		defer func() { repo.getErr = nil }()
		if _, err := svc.Login(ctx, "a@b.c", "pw123"); !errors.Is(err, applicationauth.ErrInvalidCredentials) {
			t.Fatalf("got %v", err)
		}
	})
	t.Run("session creation fails", func(t *testing.T) {
		repo.sessionErr = errors.New("nope")
		defer func() { repo.sessionErr = nil }()
		_, err := svc.Login(ctx, "a@b.c", "pw123")
		if err == nil || errors.Is(err, applicationauth.ErrInvalidCredentials) {
			t.Fatalf("want session error, got %v", err)
		}
	})
}

func TestLogoutAndSessionLookup(t *testing.T) {
	svc, repo := registered(t)
	ctx := context.Background()
	sid, _ := svc.Login(ctx, "a@b.c", "pw123")

	id, err := svc.GetSessionStudentID(ctx, sid)
	if err != nil || id != 42 {
		t.Fatalf("got %d, %v", id, err)
	}
	if err := svc.Logout(ctx, sid); err != nil || repo.deleted != sid {
		t.Fatalf("logout failed: %v", err)
	}
	if _, err := svc.GetSessionStudentID(ctx, sid); err == nil {
		t.Fatal("session should be gone")
	}
}
