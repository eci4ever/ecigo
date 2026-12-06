package server

import (
	"bytes"
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestTenantAndSessionFlow(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL required for integration test")
	}
	db, e := pgxpool.New(context.Background(), url)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	app := New(db)
	request := func(method, path string, body any, cookie *http.Cookie, want int) map[string]any {
		t.Helper()
		b, _ := json.Marshal(body)
		req := httptest.NewRequest(method, path, bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		if cookie != nil {
			req.AddCookie(cookie)
		}
		res, e := app.Test(req)
		if e != nil {
			t.Fatal(e)
		}
		defer res.Body.Close()
		var result map[string]any
		json.NewDecoder(res.Body).Decode(&result)
		if res.StatusCode != want {
			t.Fatalf("%s %s: got %d want %d: %v", method, path, res.StatusCode, want, result)
		}
		return result
	}
	create := func(name string) (*http.Cookie, string) {
		t.Helper()
		email := uuid.NewString() + "@example.test"
		b, _ := json.Marshal(map[string]string{"name": name, "email": email, "password": "Strong-test-password-123"})
		req := httptest.NewRequest("POST", "/api/auth/register", bytes.NewReader(b))
		req.Header.Set("Content-Type", "application/json")
		res, e := app.Test(req)
		if e != nil {
			t.Fatal(e)
		}
		defer res.Body.Close()
		if res.StatusCode != 200 {
			t.Fatal(res.StatusCode)
		}
		var out struct {
			User User `json:"user"`
		}
		json.NewDecoder(res.Body).Decode(&out)
		t.Cleanup(func() {
			db.Exec(context.Background(), `DELETE FROM sessions WHERE user_id=$1`, out.User.ID)
			db.Exec(context.Background(), `DELETE FROM users WHERE id=$1`, out.User.ID)
		})
		return res.Cookies()[0], email
	}
	owner, _ := create("Owner")
	member, email := create("Member")
	org := request("POST", "/api/organizations", map[string]string{"name": "Integration test", "slug": "test-" + uuid.NewString()}, owner, 201)
	id := org["id"].(string)
	t.Cleanup(func() {
		ctx := context.Background()
		db.Exec(ctx, `DELETE FROM audit_logs WHERE organization_id=$1`, id)
		db.Exec(ctx, `DELETE FROM students WHERE organization_id=$1`, id)
		db.Exec(ctx, `DELETE FROM organization_invitations WHERE organization_id=$1`, id)
		db.Exec(ctx, `DELETE FROM organizations WHERE id=$1`, id)
	})
	path := "/api/organizations/" + id
	request("GET", path+"/students", nil, nil, 401)
	request("GET", path+"/students", nil, member, 403)
	student := map[string]string{"student_no": "S001", "full_name": "Test Student", "status": "active"}
	created := request("POST", path+"/students", student, owner, 201)
	request("POST", path+"/students", student, owner, 409)
	invite := request("POST", path+"/invitations", map[string]string{"email": email, "role": "member"}, owner, 201)
	request("POST", "/api/invitations/accept", map[string]any{"token": invite["token"]}, member, 200)
	request("POST", "/api/invitations/accept", map[string]any{"token": invite["token"]}, member, 400)
	request("POST", path+"/students", student, member, 403)
	request("POST", path+"/invitations", map[string]string{"email": email, "role": "admin"}, member, 403)
	request("GET", "/api/admin/users", nil, owner, 403)
	request("GET", "/api/admin/organizations", nil, owner, 403)
	request("GET", "/api/admin/audit-logs", nil, member, 403)
	if _, err := db.Exec(context.Background(), `UPDATE users SET role='admin' WHERE email=$1`, email); err != nil {
		t.Fatal(err)
	}
	for _, endpoint := range []string{"organizations", "audit-logs"} {
		req := httptest.NewRequest("GET", "/api/admin/"+endpoint, nil)
		req.AddCookie(member)
		res, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		var records []map[string]any
		err = json.NewDecoder(res.Body).Decode(&records)
		res.Body.Close()
		if err != nil || res.StatusCode != 200 || len(records) == 0 {
			t.Fatalf("admin %s: status=%d error=%v", endpoint, res.StatusCode, err)
		}
	}
	request("DELETE", path+"/students/"+created["id"].(string), nil, owner, 204)
	req := httptest.NewRequest("POST", "/api/auth/logout", bytes.NewBufferString("{}"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Origin", "https://untrusted.example")
	req.AddCookie(owner)
	res, e := app.Test(req)
	if e != nil {
		t.Fatal(e)
	}
	res.Body.Close()
	if res.StatusCode != 403 {
		t.Fatal("cross-origin write allowed")
	}
	request("POST", "/api/auth/logout", nil, owner, 204)
	request("GET", "/api/auth/session", nil, owner, 401)
	request("POST", "/api/auth/change-password", map[string]string{"currentPassword": "wrong-password", "newPassword": "New-test-password-123"}, member, 400)
	request("POST", "/api/auth/change-password", map[string]string{"currentPassword": "Strong-test-password-123", "newPassword": "New-test-password-123"}, member, 204)
	request("GET", "/api/auth/session", nil, member, 401)
	request("POST", "/api/auth/login", map[string]string{"email": email, "password": "Strong-test-password-123"}, nil, 401)
	request("POST", "/api/auth/login", map[string]string{"email": email, "password": "New-test-password-123"}, nil, 200)
}
