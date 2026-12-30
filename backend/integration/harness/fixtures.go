package harness

import (
	"backend/shared/util"
	"crypto/rand"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/google/uuid"
)

const DefaultPassword = "integration-password"

var (
	passwordHashOnce sync.Once
	passwordHash     string
	passwordHashErr  error

	builtInRoles     = map[string]string{}
	builtInRolesLock sync.Mutex
)

func Unique(prefix string) string {
	return prefix + "-" + strings.ToLower(rand.Text()[:12])
}

func Ptr[T any](v T) *T { return &v }

func (e *Env) AdminToken(t testing.TB) string {
	t.Helper()
	e.adminOnce.Do(func() {
		res := e.Auth(t, "").Post("/login", Object{"email": SeedAdminEmail, "password": SeedPassword})
		if res.StatusCode != http.StatusOK {
			e.adminErr = fmt.Errorf("log in as the seeded admin (is SEED_DATABASE=true?): %s", res)
			return
		}
		cookie := res.SessionCookie()
		if cookie == nil || cookie.Value == "" {
			e.adminErr = fmt.Errorf("logging in as the seeded admin set no session cookie: %s", res)
			return
		}
		e.adminToken = cookie.Value
	})
	if e.adminErr != nil {
		t.Fatal(e.adminErr)
	}
	return e.adminToken
}

func (e *Env) AdminCMS(t testing.TB) API {
	return e.CMS(t, e.AdminToken(t))
}

func (e *Env) AdminAuth(t testing.TB) API {
	return e.Auth(t, e.AdminToken(t))
}

func (e *Env) Login(t testing.TB, email, password string) string {
	t.Helper()
	res := e.Auth(t, "").Post("/login", Object{"email": email, "password": password}).Expect(http.StatusOK)
	if res.Object().Bool("two_factor_required") {
		t.Fatalf("login of %s needs 2FA", email)
	}
	return res.SessionToken()
}

func Create(t testing.TB, api API, path string, body any) Object {
	t.Helper()
	return api.Post(path, body).Expect(http.StatusCreated).Object()
}

type Company struct {
	UUID           string
	Name           string
	Domain         string
	DepartmentUUID string
}

func (e *Env) NewCompany(t testing.TB) Company {
	t.Helper()
	admin := e.AdminCMS(t)

	name := Unique("company")
	company := Create(t, admin, "/companies", Object{
		"name":        name,
		"description": "Created by an integration test",
		"domain":      name + ".it.test",
	})
	department := Create(t, admin, "/company-departments", Object{
		"name":         "Department of " + name,
		"company_uuid": company.Str("uuid"),
	})

	return Company{
		UUID:           company.Str("uuid"),
		Name:           name,
		Domain:         company.Str("domain"),
		DepartmentUUID: department.Str("uuid"),
	}
}

func (c Company) Email(prefix string) string {
	return Unique(prefix) + "@" + c.Domain
}

type User struct {
	UUID        string
	Email       string
	Password    string
	Token       string
	CompanyUUID string
}

type userSpec struct {
	status       string
	nameFirst    string
	roleTypes    []string
	permissions  map[string]string
	departments  []string
	withPassword bool
	login        bool
}

type UserOption func(*userSpec)

func AsCompanyAdmin() UserOption {
	return func(s *userSpec) { s.roleTypes = append(s.roleTypes, "COMPANY_ADMIN") }
}

func AsGeneralAdmin() UserOption {
	return func(s *userSpec) { s.roleTypes = append(s.roleTypes, "GENERAL_ADMIN") }
}

func WithPermissions(permissions map[string]string) UserOption {
	return func(s *userSpec) { s.permissions = permissions }
}

func InDepartments(departments ...string) UserOption {
	return func(s *userSpec) { s.departments = append(s.departments, departments...) }
}

func WithStatus(status string) UserOption {
	return func(s *userSpec) { s.status = status }
}

func WithFirstName(name string) UserOption {
	return func(s *userSpec) { s.nameFirst = name }
}

func WithoutPassword() UserOption {
	return func(s *userSpec) { s.withPassword = false; s.login = false }
}

func WithoutLogin() UserOption {
	return func(s *userSpec) { s.login = false }
}

func (e *Env) NewUser(t testing.TB, company Company, opts ...UserOption) *User {
	t.Helper()
	spec := userSpec{status: "ACTIVE", nameFirst: "Test", withPassword: true, login: true}
	for _, opt := range opts {
		opt(&spec)
	}
	admin := e.AdminCMS(t)

	email := company.Email("user")
	created := Create(t, admin, "/users", Object{
		"email":        email,
		"name_first":   spec.nameFirst,
		"name_last":    "User",
		"status":       spec.status,
		"company_uuid": company.UUID,
	})
	user := &User{UUID: created.Str("uuid"), Email: email, CompanyUUID: company.UUID}

	for _, department := range spec.departments {
		Create(t, admin, "/user-departments", Object{"user_uuid": user.UUID, "department_uuid": department})
	}
	for _, roleType := range spec.roleTypes {
		e.AssignRole(t, company.UUID, user.UUID, e.BuiltInRole(t, roleType))
	}
	if spec.permissions != nil {
		role := e.NewRole(t, e.AdminAuth(t), company.UUID, spec.permissions)
		e.AssignRole(t, company.UUID, user.UUID, role)
	}

	if spec.withPassword {
		e.SetPassword(t, user.UUID)
		user.Password = DefaultPassword
	}
	if spec.login {
		user.Token = e.Login(t, user.Email, user.Password)
	}
	return user
}

func (e *Env) SetPassword(t testing.TB, userId string) {
	t.Helper()
	passwordHashOnce.Do(func() {
		passwordHash, passwordHashErr = util.HashPassword(DefaultPassword)
	})
	if passwordHashErr != nil {
		t.Fatalf("hash password: %v", passwordHashErr)
	}
	if e.Exec(t, "UPDATE users SET password_hash = $1 WHERE uuid = $2", passwordHash, userId) != 1 {
		t.Fatalf("user %s not found", userId)
	}
}

func (e *Env) BuiltInRole(t testing.TB, roleType string) string {
	t.Helper()
	builtInRolesLock.Lock()
	defer builtInRolesLock.Unlock()

	if id, ok := builtInRoles[roleType]; ok {
		return id
	}

	var companyId string
	e.QueryRow(t, "SELECT uuid::text FROM companies WHERE deleted_at IS NULL LIMIT 1", nil, &companyId)
	roles := e.AdminAuth(t).Get("/companies/" + companyId + "/roles").Expect(http.StatusOK).Objects()
	role := Find(roles, "type", roleType)
	if role == nil {
		t.Fatalf("no built-in role %s in %v", roleType, roles)
	}
	builtInRoles[roleType] = role.Str("uuid")
	return role.Str("uuid")
}

func (e *Env) NewRole(t testing.TB, api API, companyId string, permissions map[string]string) string {
	t.Helper()
	return Create(t, api, "/companies/"+companyId+"/roles", Object{
		"name":        Unique("role"),
		"is_default":  false,
		"permissions": PermissionList(permissions),
	}).Str("uuid")
}

func PermissionList(permissions map[string]string) []Object {
	list := []Object{}
	for resource, access := range permissions {
		list = append(list, Object{"resource": resource, "access": access})
	}
	return list
}

func (e *Env) AssignRole(t testing.TB, companyId, userId, roleId string) {
	t.Helper()
	Create(t, e.AdminAuth(t), "/companies/"+companyId+"/users/"+userId+"/roles", Object{"role_uuid": roleId})
}

type CaseSpec struct {
	Name      string
	Status    string
	Start     string
	Questions []QuestionSpec
	Terms     []string
}

type QuestionSpec struct {
	Key      string
	Type     string
	SortType string
	Options  []OptionSpec
}

type OptionSpec struct {
	Key         string
	Correct     bool
	EndsCase    bool
	Next        string
	Explanation string
}

type BuiltCase struct {
	UUID      string
	Questions map[string]string
	Options   map[string]string
}

func StandardCase() CaseSpec {
	return CaseSpec{
		Name:   Unique("case"),
		Status: "PUBLISHED",
		Start:  "q1",
		Questions: []QuestionSpec{
			{Key: "q1", Type: "MULTIPLE_CHOICE", SortType: "INDEX", Options: []OptionSpec{
				{Key: "right", Correct: true, Next: "q2"},
				{Key: "wrong", Explanation: "wrong because q1"},
			}},
			{Key: "q2", Type: "TRUE_FALSE", SortType: "INDEX", Options: []OptionSpec{
				{Key: "true", Correct: true, EndsCase: true},
				{Key: "false", Explanation: "wrong because q2"},
			}},
		},
		Terms: []string{"Zeta", "Alpha"},
	}
}

func BuildCase(t testing.TB, api API, moduleId string, sortIndex int, spec CaseSpec) BuiltCase {
	t.Helper()
	if spec.Status == "" {
		spec.Status = "PUBLISHED"
	}
	if spec.Name == "" {
		spec.Name = Unique("case")
	}

	created := Create(t, api, "/cases", Object{
		"module_uuid": moduleId,
		"name":        spec.Name,
		"type":        "CASE",
		"sort_index":  sortIndex,
		"status":      spec.Status,
	})
	caseId := created.Str("uuid")

	temporary := map[string]string{}
	for _, question := range spec.Questions {
		temporary[question.Key] = uuid.NewString()
	}

	questions := []Object{}
	for _, question := range spec.Questions {
		options := []Object{}
		for i, option := range question.Options {
			body := Object{"text": option.Key, "is_correct": option.Correct, "ends_case": option.EndsCase, "sort_index": i}
			if option.Next != "" {
				body["next_question_uuid"] = temporary[option.Next]
			}
			if option.Explanation != "" {
				body["explanation"] = option.Explanation
			}
			options = append(options, body)
		}
		questions = append(questions, Object{
			"uuid":             temporary[question.Key],
			"description":      question.Key,
			"type":             question.Type,
			"option_sort_type": question.SortType,
			"options":          options,
		})
	}
	terms := []Object{}
	for _, term := range spec.Terms {
		terms = append(terms, Object{"term": term, "description": "About " + term})
	}

	body := Object{
		"module_uuid": moduleId,
		"name":        spec.Name,
		"type":        "CASE",
		"sort_index":  sortIndex,
		"questions":   questions,
		"terms":       terms,
	}
	if spec.Start != "" {
		body["start_question_uuid"] = temporary[spec.Start]
	}
	complete := api.Put("/cases/"+caseId+"/complete", body).Expect(http.StatusOK).Object()

	built := BuiltCase{UUID: caseId, Questions: map[string]string{}, Options: map[string]string{}}
	for _, question := range complete.List("questions") {
		built.Questions[question.Str("description")] = question.Str("uuid")
		for _, option := range question.List("options") {
			built.Options[question.Str("description")+"/"+option.Str("text")] = option.Str("uuid")
		}
	}
	return built
}

func (c BuiltCase) Option(question, option string) string {
	return c.Options[question+"/"+option]
}

type Training struct {
	Company Company
	Admin   *User
	Trainee *User
	Module  string
	Case    BuiltCase
}

func (e *Env) NewTraining(t testing.TB, certificates bool) Training {
	t.Helper()
	company := e.NewCompany(t)
	admin := e.NewUser(t, company, AsCompanyAdmin())
	cms := e.CMS(t, admin.Token)

	module := Create(t, cms, "/modules", Object{
		"department_uuid":     company.DepartmentUUID,
		"title":               Unique("module"),
		"status":              "PUBLISHED",
		"certificate_enabled": certificates,
	}).Str("uuid")
	built := BuildCase(t, cms, module, 0, StandardCase())
	trainee := e.NewUser(t, company, InDepartments(company.DepartmentUUID), WithFirstName("Trainee"))

	return Training{Company: company, Admin: admin, Trainee: trainee, Module: module, Case: built}
}
