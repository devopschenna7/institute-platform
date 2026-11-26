package http

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	nethttp "net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	applicationauth "institute-platform/backend/internal/application/auth"
	applicationcourse "institute-platform/backend/internal/application/course"
	applicationregistration "institute-platform/backend/internal/application/registration"
	applicationstudent "institute-platform/backend/internal/application/student"
	domainauth "institute-platform/backend/internal/domain/auth"
	domaincourse "institute-platform/backend/internal/domain/course"
	domainregistration "institute-platform/backend/internal/domain/registration"
	domainstudent "institute-platform/backend/internal/domain/student"
)

// ---- fakes ----------------------------------------------------------------

type fakeCourseRepo struct {
	courses []domaincourse.Course
	err     error
}

func (f *fakeCourseRepo) GetAll(context.Context) ([]domaincourse.Course, error) {
	return f.courses, f.err
}
func (f *fakeCourseRepo) GetBySlug(_ context.Context, slug string) (*domaincourse.Course, error) {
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

type fakeStudentRepo struct {
	students map[int64]*domainstudent.Student
	err      error
	nextID   int64
}

func (f *fakeStudentRepo) Create(_ context.Context, s *domainstudent.Student) error {
	if f.err != nil {
		return f.err
	}
	f.nextID++
	s.ID = f.nextID
	f.students[s.ID] = s
	return nil
}
func (f *fakeStudentRepo) GetByID(_ context.Context, id int64) (*domainstudent.Student, error) {
	if s, ok := f.students[id]; ok {
		return s, nil
	}
	return nil, errors.New("not found")
}
func (f *fakeStudentRepo) GetByEmail(context.Context, string) (*domainstudent.Student, error) {
	return nil, nil
}
func (f *fakeStudentRepo) GetByStudentCode(context.Context, string) (*domainstudent.Student, error) {
	return nil, nil
}
func (f *fakeStudentRepo) GetAll(context.Context) ([]domainstudent.Student, error) {
	if f.err != nil {
		return nil, f.err
	}
	out := []domainstudent.Student{}
	for _, s := range f.students {
		out = append(out, *s)
	}
	return out, nil
}
func (f *fakeStudentRepo) Update(_ context.Context, s *domainstudent.Student) error {
	return f.err
}
func (f *fakeStudentRepo) GetDashboard(_ context.Context, id int64) (*domainstudent.Dashboard, error) {
	if f.err != nil {
		return nil, f.err
	}
	return &domainstudent.Dashboard{
		Student: domainstudent.Student{ID: id, Name: "Ann"},
		Registrations: []domainstudent.DashboardRegistration{
			{RegistrationID: 1, CourseName: "Go", Status: "pending"},
		},
	}, nil
}

type fakeRegRepo struct {
	regs map[int64]*domainregistration.Registration
	next int64
}

func (f *fakeRegRepo) Create(_ context.Context, r *domainregistration.Registration) error {
	f.next++
	r.ID = f.next
	r.CreatedAt = time.Date(2025, 1, 2, 3, 4, 5, 0, time.UTC)
	r.UpdatedAt = r.CreatedAt
	f.regs[r.ID] = r
	return nil
}
func (f *fakeRegRepo) GetByID(_ context.Context, id int64) (*domainregistration.Registration, error) {
	if r, ok := f.regs[id]; ok {
		return r, nil
	}
	return nil, errors.New("not found")
}
func (f *fakeRegRepo) GetByStudentID(_ context.Context, id int64) ([]domainregistration.Registration, error) {
	out := []domainregistration.Registration{}
	for _, r := range f.regs {
		if r.StudentID == id {
			out = append(out, *r)
		}
	}
	return out, nil
}
func (f *fakeRegRepo) GetByCourseID(_ context.Context, id int64) ([]domainregistration.Registration, error) {
	out := []domainregistration.Registration{}
	for _, r := range f.regs {
		if r.CourseID == id {
			out = append(out, *r)
		}
	}
	return out, nil
}
func (f *fakeRegRepo) GetByStudentAndCourse(_ context.Context, sid, cid int64) (*domainregistration.Registration, error) {
	for _, r := range f.regs {
		if r.StudentID == sid && r.CourseID == cid {
			return r, nil
		}
	}
	return nil, nil
}
func (f *fakeRegRepo) UpdateStatus(_ context.Context, id int64, s domainregistration.Status) error {
	r, ok := f.regs[id]
	if !ok {
		return errors.New("not found")
	}
	r.Status = s
	return nil
}

type fakeAuthRepo struct {
	accounts map[string]*domainauth.Account
	sessions map[string]int64
}

func (f *fakeAuthRepo) CreateAccount(_ context.Context, a *domainauth.Account) error {
	f.accounts[a.Email] = a
	return nil
}
func (f *fakeAuthRepo) GetAccountByEmail(_ context.Context, e string) (*domainauth.Account, error) {
	return f.accounts[e], nil
}
func (f *fakeAuthRepo) GetAccountByStudentID(context.Context, int64) (*domainauth.Account, error) {
	return nil, nil
}
func (f *fakeAuthRepo) CreateSession(_ context.Context, id int64) (string, error) {
	f.sessions["tok"] = id
	return "tok", nil
}
func (f *fakeAuthRepo) GetSessionStudentID(_ context.Context, s string) (int64, error) {
	if id, ok := f.sessions[s]; ok {
		return id, nil
	}
	return 0, errors.New("expired")
}
func (f *fakeAuthRepo) DeleteSession(_ context.Context, s string) error {
	delete(f.sessions, s)
	return nil
}

// ---- harness --------------------------------------------------------------

type env struct {
	handler nethttp.Handler
	courses *fakeCourseRepo
	studs   *fakeStudentRepo
	regs    *fakeRegRepo
	auth    *fakeAuthRepo
}

func newEnv() *env {
	e := &env{
		courses: &fakeCourseRepo{courses: []domaincourse.Course{
			{ID: 1, Name: "Go Basics", Slug: "go-basics", Duration: "4w", Level: "beginner"},
			{ID: 2, Name: "React", Slug: "react"},
		}},
		studs: &fakeStudentRepo{students: map[int64]*domainstudent.Student{}},
		regs:  &fakeRegRepo{regs: map[int64]*domainregistration.Registration{}},
		auth: &fakeAuthRepo{
			accounts: map[string]*domainauth.Account{},
			sessions: map[string]int64{},
		},
	}
	authSvc := applicationauth.NewService(e.auth, e.studs)
	studentSvc := applicationstudent.NewService(e.studs)
	srv := NewServer(
		"127.0.0.1", "0",
		slog.New(slog.NewTextHandler(io.Discard, nil)),
		NewCourseHandler(applicationcourse.NewService(e.courses)),
		NewStudentHandler(studentSvc),
		NewRegistrationHandler(applicationregistration.NewService(e.regs)),
		NewAuthHandler(authSvc),
		authSvc,
		NewStudentDashboardHandler(studentSvc),
	)
	e.handler = srv.httpServer.Handler
	return e
}

func (e *env) do(method, path, body string, cookies ...*nethttp.Cookie) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	for _, c := range cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	e.handler.ServeHTTP(rec, req)
	return rec
}

func session(v string) *nethttp.Cookie { return &nethttp.Cookie{Name: sessionCookieName, Value: v} }

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("bad json %q: %v", rec.Body.String(), err)
	}
	return v
}

func wantStatus(t *testing.T, rec *httptest.ResponseRecorder, want int) {
	t.Helper()
	if rec.Code != want {
		t.Fatalf("status = %d, want %d (body %q)", rec.Code, want, rec.Body.String())
	}
}

// ---- server / middleware --------------------------------------------------

func TestHealth(t *testing.T) {
	rec := newEnv().do("GET", "/health", "")
	wantStatus(t, rec, 200)
	if got := decode[map[string]string](t, rec); got["status"] != "ok" {
		t.Fatalf("got %v", got)
	}
}

func TestCORS(t *testing.T) {
	rec := newEnv().do("OPTIONS", "/api/v1/courses", "")
	wantStatus(t, rec, 204)
	h := rec.Header()
	if h.Get("Access-Control-Allow-Origin") != "http://localhost:5173" ||
		h.Get("Access-Control-Allow-Credentials") != "true" {
		t.Fatalf("missing CORS headers: %v", h)
	}
}

func TestRequireAuth(t *testing.T) {
	e := newEnv()
	e.auth.sessions["good"] = 5

	wantStatus(t, e.do("GET", "/api/v1/auth/me", ""), 401)
	wantStatus(t, e.do("GET", "/api/v1/auth/me", "", session("")), 401)
	wantStatus(t, e.do("GET", "/api/v1/auth/me", "", session("bad")), 401)

	rec := e.do("GET", "/api/v1/auth/me", "", session("good"))
	wantStatus(t, rec, 200)
	if got := decode[map[string]int64](t, rec); got["student_id"] != 5 {
		t.Fatalf("got %v", got)
	}
}

func TestGetStudentIDFromContext_Missing(t *testing.T) {
	if _, ok := GetStudentIDFromContext(context.Background()); ok {
		t.Fatal("expected no student id")
	}
}

// ---- courses --------------------------------------------------------------

func TestCourses(t *testing.T) {
	e := newEnv()

	rec := e.do("GET", "/api/v1/courses", "")
	wantStatus(t, rec, 200)
	list := decode[[]CourseResponse](t, rec)
	if len(list) != 2 || list[0].Slug != "go-basics" || list[0].Level != "beginner" {
		t.Fatalf("got %+v", list)
	}

	rec = e.do("GET", "/api/v1/courses/react", "")
	wantStatus(t, rec, 200)
	if c := decode[CourseResponse](t, rec); c.ID != 2 {
		t.Fatalf("got %+v", c)
	}

	wantStatus(t, e.do("GET", "/api/v1/courses/nope", ""), 404)

	e.courses.err = errors.New("db")
	wantStatus(t, e.do("GET", "/api/v1/courses", ""), 500)
	wantStatus(t, e.do("GET", "/api/v1/courses/react", ""), 500)
}

func TestCourses_EmptyListIsJSONArray(t *testing.T) {
	e := newEnv()
	e.courses.courses = nil
	rec := e.do("GET", "/api/v1/courses", "")
	if strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Fatalf("got %q", rec.Body.String())
	}
}

// ---- students -------------------------------------------------------------

func TestStudentsCRUD(t *testing.T) {
	e := newEnv()

	wantStatus(t, e.do("POST", "/api/v1/students", "{bad"), 400)

	rec := e.do("POST", "/api/v1/students", `{"name":"Ann","email":"a@b.c","phone":"1"}`)
	wantStatus(t, rec, 201)
	created := decode[StudentResponse](t, rec)
	if created.ID == 0 || created.Name != "Ann" {
		t.Fatalf("got %+v", created)
	}

	rec = e.do("GET", "/api/v1/students/1", "")
	wantStatus(t, rec, 200)
	if got := decode[StudentResponse](t, rec); got.Email != "a@b.c" {
		t.Fatalf("got %+v", got)
	}

	wantStatus(t, e.do("GET", "/api/v1/students/abc", ""), 400)
	wantStatus(t, e.do("GET", "/api/v1/students/99", ""), 404)

	rec = e.do("GET", "/api/v1/students", "")
	wantStatus(t, rec, 200)
	if got := decode[[]StudentResponse](t, rec); len(got) != 1 {
		t.Fatalf("got %+v", got)
	}

	rec = e.do("PUT", "/api/v1/students/1", `{"name":"Bob","email":"b@b.c"}`)
	wantStatus(t, rec, 200)
	if got := decode[StudentResponse](t, rec); got.ID != 1 || got.Name != "Bob" {
		t.Fatalf("got %+v", got)
	}
	wantStatus(t, e.do("PUT", "/api/v1/students/x", `{}`), 400)
	wantStatus(t, e.do("PUT", "/api/v1/students/1", `{bad`), 400)

	e.studs.err = errors.New("db")
	wantStatus(t, e.do("POST", "/api/v1/students", `{}`), 500)
	wantStatus(t, e.do("GET", "/api/v1/students", ""), 500)
	wantStatus(t, e.do("PUT", "/api/v1/students/1", `{}`), 500)
}

func TestDashboard(t *testing.T) {
	e := newEnv()
	e.auth.sessions["tok"] = 3

	wantStatus(t, e.do("GET", "/api/v1/students/me/dashboard", ""), 401)

	rec := e.do("GET", "/api/v1/students/me/dashboard", "", session("tok"))
	wantStatus(t, rec, 200)
	d := decode[domainstudent.Dashboard](t, rec)
	if d.Student.ID != 3 || len(d.Registrations) != 1 {
		t.Fatalf("got %+v", d)
	}

	e.studs.err = errors.New("db")
	wantStatus(t, e.do("GET", "/api/v1/students/me/dashboard", "", session("tok")), 500)
}

// ---- registrations --------------------------------------------------------

func TestCreateRegistration(t *testing.T) {
	e := newEnv()
	e.auth.sessions["tok"] = 1
	body := `{"student_id":1,"course_id":2}`

	wantStatus(t, e.do("POST", "/api/v1/registrations", body), 401)
	wantStatus(t, e.do("POST", "/api/v1/registrations", `{bad`, session("tok")), 400)
	wantStatus(t, e.do("POST", "/api/v1/registrations", `{"student_id":0,"course_id":2}`, session("tok")), 400)
	wantStatus(t, e.do("POST", "/api/v1/registrations", `{"student_id":1,"course_id":-1}`, session("tok")), 400)

	rec := e.do("POST", "/api/v1/registrations", body, session("tok"))
	wantStatus(t, rec, 201)
	r := decode[RegistrationResponse](t, rec)
	if r.Status != "pending" || r.StudentID != 1 || r.CourseID != 2 || r.CreatedAt != "2025-01-02T03:04:05Z" {
		t.Fatalf("got %+v", r)
	}

	// duplicate
	wantStatus(t, e.do("POST", "/api/v1/registrations", body, session("tok")), 409)
}

func TestRegistrationQueriesAndStatus(t *testing.T) {
	e := newEnv()
	e.auth.sessions["tok"] = 1
	wantStatus(t, e.do("POST", "/api/v1/registrations", `{"student_id":1,"course_id":2}`, session("tok")), 201)

	rec := e.do("GET", "/api/v1/registrations/1", "")
	wantStatus(t, rec, 200)
	if r := decode[RegistrationResponse](t, rec); r.ID != 1 {
		t.Fatalf("got %+v", r)
	}
	wantStatus(t, e.do("GET", "/api/v1/registrations/abc", ""), 400)
	wantStatus(t, e.do("GET", "/api/v1/registrations/42", ""), 404)

	rec = e.do("GET", "/api/v1/students/1/registrations", "")
	wantStatus(t, rec, 200)
	if got := decode[[]RegistrationResponse](t, rec); len(got) != 1 {
		t.Fatalf("got %+v", got)
	}
	rec = e.do("GET", "/api/v1/students/77/registrations", "")
	if strings.TrimSpace(rec.Body.String()) != "[]" {
		t.Fatalf("want empty array, got %q", rec.Body.String())
	}
	wantStatus(t, e.do("GET", "/api/v1/students/x/registrations", ""), 400)

	rec = e.do("GET", "/api/v1/courses/2/registrations", "")
	wantStatus(t, rec, 200)
	if got := decode[[]RegistrationResponse](t, rec); len(got) != 1 {
		t.Fatalf("got %+v", got)
	}
	wantStatus(t, e.do("GET", "/api/v1/courses/x/registrations", ""), 400)

	// status updates
	rec = e.do("PUT", "/api/v1/registrations/1/status", `{"status":"confirmed"}`)
	wantStatus(t, rec, 200)
	if r := decode[RegistrationResponse](t, rec); r.Status != "confirmed" {
		t.Fatalf("got %+v", r)
	}
	wantStatus(t, e.do("PUT", "/api/v1/registrations/1/status", `{"status":"bogus"}`), 400)
	wantStatus(t, e.do("PUT", "/api/v1/registrations/1/status", `{bad`), 400)
	wantStatus(t, e.do("PUT", "/api/v1/registrations/x/status", `{"status":"pending"}`), 400)
	wantStatus(t, e.do("PUT", "/api/v1/registrations/42/status", `{"status":"pending"}`), 500)
}

// ---- auth -----------------------------------------------------------------

func TestAuthFlow(t *testing.T) {
	e := newEnv()

	wantStatus(t, e.do("POST", "/api/v1/auth/register", `{bad`), 400)
	wantStatus(t, e.do("POST", "/api/v1/auth/register", `{"student_code":"S1","email":"a@b.c"}`), 400)

	rec := e.do("POST", "/api/v1/auth/register", `{"student_code":"S1","email":"A@b.c","password":"pw"}`)
	wantStatus(t, rec, 201)
	if _, ok := e.auth.accounts["a@b.c"]; !ok {
		t.Fatal("account not stored under normalized email")
	}

	wantStatus(t, e.do("POST", "/api/v1/auth/login", `{bad`), 400)
	wantStatus(t, e.do("POST", "/api/v1/auth/login", `{"email":"a@b.c"}`), 400)
	wantStatus(t, e.do("POST", "/api/v1/auth/login", `{"email":"a@b.c","password":"wrong"}`), 401)
	wantStatus(t, e.do("POST", "/api/v1/auth/login", `{"email":"no@b.c","password":"pw"}`), 401)

	rec = e.do("POST", "/api/v1/auth/login", `{"email":"a@b.c","password":"pw"}`)
	wantStatus(t, rec, 200)
	var cookie *nethttp.Cookie
	for _, c := range rec.Result().Cookies() {
		if c.Name == sessionCookieName {
			cookie = c
		}
	}
	if cookie == nil || cookie.Value != "tok" || !cookie.HttpOnly || cookie.MaxAge != 86400 {
		t.Fatalf("bad session cookie: %+v", cookie)
	}

	wantStatus(t, e.do("GET", "/api/v1/auth/me", "", cookie), 200)

	rec = e.do("POST", "/api/v1/auth/logout", "", cookie)
	wantStatus(t, rec, 200)
	cleared := rec.Result().Cookies()
	if len(cleared) == 0 || cleared[0].MaxAge >= 0 {
		t.Fatalf("cookie not cleared: %+v", cleared)
	}
	wantStatus(t, e.do("GET", "/api/v1/auth/me", "", cookie), 401)

	// logout without a cookie is still fine
	wantStatus(t, e.do("POST", "/api/v1/auth/logout", ""), 200)
}
