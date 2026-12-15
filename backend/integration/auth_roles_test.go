package integration

import (
	"backend/integration/harness"
	"net/http"
	"testing"

	"github.com/google/uuid"
)

func rolesPath(companyId string) string { return "/companies/" + companyId + "/roles" }

func userRolesPath(companyId, userId string) string {
	return "/companies/" + companyId + "/users/" + userId + "/roles"
}

func permissionsOf(t *testing.T, env *harness.Env, token string) map[string]string {
	t.Helper()
	result := map[string]string{}
	for _, permission := range env.Auth(t, token).Get("/me").Expect(http.StatusOK).Object().List("permissions") {
		result[permission.Str("resource")] = permission.Str("access")
	}
	return result
}

func TestRolesListBuiltInAndOwnRolesOnly(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	other := env.NewCompany(t)
	admin := env.NewUser(t, company, harness.AsCompanyAdmin())

	own := env.NewRole(t, env.AdminAuth(t), company.UUID, map[string]string{"CASES": "READ"})
	foreign := env.NewRole(t, env.AdminAuth(t), other.UUID, map[string]string{"CASES": "READ"})

	roles := env.Auth(t, admin.Token).Get(rolesPath(company.UUID)).Expect(http.StatusOK).Objects()
	if harness.Find(roles, "type", "GENERAL_ADMIN") == nil || harness.Find(roles, "type", "COMPANY_ADMIN") == nil {
		t.Fatalf("the built-in roles are listed: %v", roles)
	}
	if role := harness.Find(roles, "uuid", own); role == nil || len(role.List("permissions")) != 1 {
		t.Fatalf("the company's own role is listed with its permissions: %v", roles)
	}
	if harness.Find(roles, "uuid", foreign) != nil {
		t.Fatalf("another company's role must not be listed: %v", roles)
	}

	env.Auth(t, admin.Token).Get(rolesPath(company.UUID)+"/"+foreign).ExpectProblem(http.StatusNotFound, "role not found")
	env.Auth(t, admin.Token).Get(rolesPath(other.UUID)).ExpectProblem(http.StatusForbidden, "insufficient permissions")
	env.Auth(t, admin.Token).Get(rolesPath(other.UUID) + "/" + foreign).Expect(http.StatusForbidden)
}

func TestRoleCRUD(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	other := env.NewCompany(t)
	admin := env.NewUser(t, company, harness.AsCompanyAdmin())
	auth := env.Auth(t, admin.Token)

	name := harness.Unique("Trainers")
	role := harness.Create(t, auth, rolesPath(company.UUID), H{
		"name":        "  " + name + "  ",
		"description": "Can manage content",
		"is_default":  false,
		"permissions": []H{{"resource": "MODULES", "access": "WRITE"}, {"resource": "USERS", "access": "READ"}},
	})
	if role.Str("name") != name || role.Str("type") != "CUSTOM" || role.Str("company_uuid") != company.UUID || len(role.List("permissions")) != 2 {
		t.Fatalf("unexpected role: %v", role)
	}
	id := role.Str("uuid")
	auth.Get(rolesPath(company.UUID) + "/" + id).Expect(http.StatusOK)

	// Names are unique per company.
	auth.Post(rolesPath(company.UUID), H{"name": name, "is_default": false, "permissions": []H{}}).ExpectProblem(http.StatusConflict, "role already exists")
	harness.Create(t, env.AdminAuth(t), rolesPath(other.UUID), H{"name": name, "is_default": false, "permissions": []H{}})

	for label, body := range map[string]H{
		"duplicate resource": {"name": harness.Unique("dup"), "is_default": false, "permissions": []H{{"resource": "CASES", "access": "READ"}, {"resource": "CASES", "access": "WRITE"}}},
		"blank name":         {"name": "   ", "is_default": false, "permissions": []H{}},
		"empty name":         {"name": "", "is_default": false, "permissions": []H{}},
		"unknown resource":   {"name": harness.Unique("x"), "is_default": false, "permissions": []H{{"resource": "EVERYTHING", "access": "READ"}}},
		"unknown access":     {"name": harness.Unique("x"), "is_default": false, "permissions": []H{{"resource": "CASES", "access": "ADMIN"}}},
		"missing perms":      {"name": harness.Unique("x"), "is_default": false},
	} {
		t.Run(label, func(t *testing.T) {
			res := auth.Post(rolesPath(company.UUID), body).Expect(http.StatusUnprocessableEntity)
			if label == "duplicate resource" && res.Detail() != "each resource can only be listed once per role" {
				t.Fatalf("unexpected detail: %s", res)
			}
		})
	}

	// Replace it.
	updated := auth.Put(rolesPath(company.UUID)+"/"+id, H{
		"name":        name + " v2",
		"is_default":  true,
		"permissions": []H{{"resource": "THEORIES", "access": "READ"}},
	}).Expect(http.StatusOK).Object()
	if updated.Str("name") != name+" v2" || !updated.Bool("is_default") || len(updated.List("permissions")) != 1 ||
		updated.List("permissions")[0].Str("resource") != "THEORIES" {
		t.Fatalf("the update must replace the name, flag and permissions: %v", updated)
	}

	// Built-in roles can't be changed.
	companyAdminRole := env.BuiltInRole(t, "COMPANY_ADMIN")
	auth.Put(rolesPath(company.UUID)+"/"+companyAdminRole, H{"name": "Hacked", "is_default": false, "permissions": []H{}}).
		ExpectProblem(http.StatusForbidden, "built-in roles cannot be changed")
	auth.Delete(rolesPath(company.UUID)+"/"+companyAdminRole).ExpectProblem(http.StatusForbidden, "built-in roles cannot be changed")
	env.AdminAuth(t).Delete(rolesPath(company.UUID) + "/" + env.BuiltInRole(t, "GENERAL_ADMIN")).Expect(http.StatusForbidden)

	// Roles of other companies can't be reached through this company.
	foreign := env.NewRole(t, env.AdminAuth(t), other.UUID, map[string]string{"CASES": "READ"})
	auth.Put(rolesPath(company.UUID)+"/"+foreign, H{"name": "Mine now", "is_default": false, "permissions": []H{}}).Expect(http.StatusNotFound)
	auth.Delete(rolesPath(company.UUID) + "/" + foreign).Expect(http.StatusNotFound)
	auth.Put(rolesPath(other.UUID)+"/"+foreign, H{"name": "Mine now", "is_default": false, "permissions": []H{}}).Expect(http.StatusForbidden)
	auth.Put(rolesPath(company.UUID)+"/"+uuid.NewString(), H{"name": "Nothing", "is_default": false, "permissions": []H{}}).Expect(http.StatusNotFound)

	auth.Delete(rolesPath(company.UUID) + "/" + id).Expect(http.StatusNoContent)
	auth.Get(rolesPath(company.UUID) + "/" + id).Expect(http.StatusNotFound)
	auth.Delete(rolesPath(company.UUID) + "/" + id).Expect(http.StatusNotFound)
	auth.Get(rolesPath(company.UUID) + "/not-a-uuid").Expect(http.StatusUnprocessableEntity)
}

func TestRolePermissionEscalation(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	manager := env.NewUser(t, company, harness.WithPermissions(map[string]string{"ROLES": "WRITE", "USERS": "READ"}))
	auth := env.Auth(t, manager.Token)

	create := func(permissions map[string]string) *harness.Response {
		return auth.Post(rolesPath(company.UUID), H{"name": harness.Unique("role"), "is_default": false, "permissions": harness.PermissionList(permissions)})
	}
	create(map[string]string{"USERS": "READ"}).Expect(http.StatusCreated)
	create(map[string]string{"ROLES": "READ"}).Expect(http.StatusCreated)
	create(map[string]string{"ROLES": "WRITE", "USERS": "READ"}).Expect(http.StatusCreated)
	create(map[string]string{"USERS": "WRITE"}).ExpectProblem(http.StatusForbidden, "you can only grant permissions you have yourself")
	create(map[string]string{"MODULES": "READ"}).Expect(http.StatusForbidden)

	// Roles with permissions the manager lacks can't be changed or deleted, not even to
	// take permissions away.
	powerful := env.NewRole(t, env.AdminAuth(t), company.UUID, map[string]string{"MODULES": "WRITE", "USERS": "READ"})
	auth.Put(rolesPath(company.UUID)+"/"+powerful, H{"name": harness.Unique("weaker"), "is_default": false, "permissions": []H{{"resource": "USERS", "access": "READ"}}}).
		Expect(http.StatusForbidden)
	auth.Delete(rolesPath(company.UUID) + "/" + powerful).Expect(http.StatusForbidden)

	// Read access is not enough to write.
	reader := env.NewUser(t, company, harness.WithPermissions(map[string]string{"ROLES": "READ"}))
	env.Auth(t, reader.Token).Get(rolesPath(company.UUID)).Expect(http.StatusOK)
	env.Auth(t, reader.Token).Post(rolesPath(company.UUID), H{"name": harness.Unique("x"), "is_default": false, "permissions": []H{}}).
		ExpectProblem(http.StatusForbidden, "insufficient permissions")

	nobody := env.NewUser(t, company)
	env.Auth(t, nobody.Token).Get(rolesPath(company.UUID)).Expect(http.StatusForbidden)
}

func TestUserRoles(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	other := env.NewCompany(t)
	admin := env.NewUser(t, company, harness.AsCompanyAdmin())
	auth := env.Auth(t, admin.Token)
	member := env.NewUser(t, company)
	stranger := env.NewUser(t, other)

	role := env.NewRole(t, auth, company.UUID, map[string]string{"CASES": "WRITE"})

	env.Auth(t, member.Token).Get("/me").Expect(http.StatusOK) // cache the permissions
	link := harness.Create(t, auth, userRolesPath(company.UUID, member.UUID), H{"role_uuid": role})
	if link.Str("user_uuid") != member.UUID || link.Str("role_uuid") != role {
		t.Fatalf("unexpected user role: %v", link)
	}
	if got := permissionsOf(t, env, member.Token); got["CASES"] != "WRITE" {
		t.Fatalf("a new role applies at once, got %v", got)
	}
	env.CMS(t, member.Token).Get("/cases").Expect(http.StatusOK)

	roles := auth.Get(userRolesPath(company.UUID, member.UUID)).Expect(http.StatusOK).Objects()
	if len(roles) != 1 || roles[0].Str("uuid") != role {
		t.Fatalf("expected the assigned role, got %v", roles)
	}

	auth.Post(userRolesPath(company.UUID, member.UUID), H{"role_uuid": role}).ExpectProblem(http.StatusConflict, "user role already exists")

	foreignRole := env.NewRole(t, env.AdminAuth(t), other.UUID, map[string]string{"CASES": "READ"})
	auth.Post(userRolesPath(company.UUID, member.UUID), H{"role_uuid": foreignRole}).ExpectProblem(http.StatusUnprocessableEntity, "the role does not exist in this company")
	auth.Post(userRolesPath(company.UUID, member.UUID), H{"role_uuid": uuid.NewString()}).Expect(http.StatusUnprocessableEntity)
	auth.Post(userRolesPath(company.UUID, stranger.UUID), H{"role_uuid": role}).ExpectProblem(http.StatusNotFound, "user not found")
	auth.Post(userRolesPath(company.UUID, uuid.NewString()), H{"role_uuid": role}).ExpectProblem(http.StatusNotFound, "user not found")
	auth.Post(userRolesPath(other.UUID, stranger.UUID), H{"role_uuid": foreignRole}).Expect(http.StatusForbidden)
	auth.Get(userRolesPath(company.UUID, stranger.UUID)).Expect(http.StatusNotFound)

	// Built-in roles: a company admin can make company admins, only general admins can
	// make general admins.
	harness.Create(t, auth, userRolesPath(company.UUID, member.UUID), H{"role_uuid": env.BuiltInRole(t, "COMPANY_ADMIN")})
	if !env.Auth(t, member.Token).Get("/me").Expect(http.StatusOK).Object().Bool("company_admin") {
		t.Fatal("the member is now a company admin")
	}
	auth.Post(userRolesPath(company.UUID, member.UUID), H{"role_uuid": env.BuiltInRole(t, "GENERAL_ADMIN")}).
		ExpectProblem(http.StatusForbidden, "you can only grant permissions you have yourself")

	// Removing a role also applies at once.
	auth.Delete(userRolesPath(company.UUID, member.UUID) + "/" + role).Expect(http.StatusNoContent)
	auth.Delete(userRolesPath(company.UUID, member.UUID)+"/"+role).ExpectProblem(http.StatusNotFound, "user role not found")
	auth.Delete(userRolesPath(company.UUID, member.UUID)+"/"+uuid.NewString()).ExpectProblem(http.StatusNotFound, "role not found")
	auth.Delete(userRolesPath(company.UUID, member.UUID) + "/" + env.BuiltInRole(t, "COMPANY_ADMIN")).Expect(http.StatusNoContent)
	if got := permissionsOf(t, env, member.Token); len(got) != 0 {
		t.Fatalf("the member has no roles left, got %v", got)
	}
	env.CMS(t, member.Token).Get("/cases").Expect(http.StatusForbidden)
}

func TestUserRoleAssignmentNeedsThePermissionsOfTheRole(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	manager := env.NewUser(t, company, harness.WithPermissions(map[string]string{"ROLES": "WRITE", "CASES": "READ"}))
	member := env.NewUser(t, company)
	auth := env.Auth(t, manager.Token)

	weak := env.NewRole(t, env.AdminAuth(t), company.UUID, map[string]string{"CASES": "READ"})
	strong := env.NewRole(t, env.AdminAuth(t), company.UUID, map[string]string{"CASES": "WRITE"})

	harness.Create(t, auth, userRolesPath(company.UUID, member.UUID), H{"role_uuid": weak})
	auth.Post(userRolesPath(company.UUID, member.UUID), H{"role_uuid": strong}).Expect(http.StatusForbidden)
	auth.Post(userRolesPath(company.UUID, member.UUID), H{"role_uuid": env.BuiltInRole(t, "COMPANY_ADMIN")}).Expect(http.StatusForbidden)

	// Nor can the manager take such a role away.
	env.AssignRole(t, company.UUID, member.UUID, strong)
	auth.Delete(userRolesPath(company.UUID, member.UUID) + "/" + strong).Expect(http.StatusForbidden)
	auth.Delete(userRolesPath(company.UUID, member.UUID) + "/" + weak).Expect(http.StatusNoContent)

	// Nobody but a general admin can demote a general admin.
	companyAdmin := env.NewUser(t, company, harness.AsCompanyAdmin())
	generalAdmin := env.NewUser(t, company, harness.AsGeneralAdmin())
	env.Auth(t, companyAdmin.Token).Delete(userRolesPath(company.UUID, generalAdmin.UUID) + "/" + env.BuiltInRole(t, "GENERAL_ADMIN")).
		Expect(http.StatusForbidden)
}

func TestDeletingARoleRevokesItsPermissions(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	member := env.NewUser(t, company, harness.WithPermissions(map[string]string{"MODULES": "READ"}))
	env.CMS(t, member.Token).Get("/modules").Expect(http.StatusOK)

	roles := env.AdminAuth(t).Get(userRolesPath(company.UUID, member.UUID)).Expect(http.StatusOK).Objects()
	env.AdminAuth(t).Delete(rolesPath(company.UUID) + "/" + roles[0].Str("uuid")).Expect(http.StatusNoContent)

	env.CMS(t, member.Token).Get("/modules").Expect(http.StatusForbidden)
	if got := permissionsOf(t, env, member.Token); len(got) != 0 {
		t.Fatalf("the deleted role's permissions must be gone, got %v", got)
	}
}

func TestDefaultRolesAreAssignedToCMSUsers(t *testing.T) {
	t.Parallel()
	env := harness.Get(t)
	company := env.NewCompany(t)
	harness.Create(t, env.AdminAuth(t), rolesPath(company.UUID), H{
		"name": harness.Unique("default"), "is_default": true, "permissions": []H{{"resource": "THEORIES", "access": "READ"}},
	})

	user := env.NewUser(t, company)
	if got := permissionsOf(t, env, user.Token); got["THEORIES"] != "READ" {
		t.Fatalf("a user created in the CMS gets the default roles, got %v", got)
	}
	// Default roles of other companies are not.
	stranger := env.NewUser(t, env.NewCompany(t))
	if got := permissionsOf(t, env, stranger.Token); len(got) != 0 {
		t.Fatalf("expected no permissions, got %v", got)
	}
}
