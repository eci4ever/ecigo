package server

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/mail"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type User struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
	Role  string `json:"role"`
}
type Server struct{ db *pgxpool.Pool }

func hash(s string) string { h := sha256.Sum256([]byte(s)); return hex.EncodeToString(h[:]) }
func token() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}
func validEmail(s string) bool { a, e := mail.ParseAddress(s); return e == nil && a.Address == s }
func New(db *pgxpool.Pool) *fiber.App {
	s := &Server{db}
	app := fiber.New(fiber.Config{BodyLimit: 1024 * 1024, ErrorHandler: func(c fiber.Ctx, e error) error {
		code := 500
		message := "Internal server error"
		var fe *fiber.Error
		var pe *pgconn.PgError
		if errors.As(e, &fe) {
			code = fe.Code
			message = fe.Message
		} else if errors.As(e, &pe) && pe.Code == "23505" {
			code = 409
			message = "Record already exists"
		}
		return c.Status(code).JSON(fiber.Map{"error": message})
	}})
	app.Use(recover.New())
	app.Use(func(c fiber.Ctx) error {
		if c.Method() != "GET" && c.Method() != "HEAD" && c.Method() != "OPTIONS" {
			origin := c.Get("Origin")
			expected := os.Getenv("APP_ORIGIN")
			if expected == "" {
				expected = "http://localhost:5173"
			}
			if origin != "" && origin != expected {
				return fiber.ErrForbidden
			}
			if !strings.HasPrefix(c.Get("Content-Type"), "application/json") {
				return fiber.NewError(415, "JSON content type required")
			}
		}
		return c.Next()
	})
	app.Get("/api/health", func(c fiber.Ctx) error {
		started := time.Now()
		if err := db.Ping(c.Context()); err != nil {
			return c.Status(503).JSON(fiber.Map{"api":"ok", "db":"down"})
		}
		return c.JSON(fiber.Map{"status": "ok", "api":"ok", "db":"ok", "db_latency_ms":float64(time.Since(started).Microseconds())/1000})
	})
	auth := app.Group("/api/auth", limiter.New(limiter.Config{Max: 30, Expiration: time.Minute}))
	auth.Post("/register", s.register)
	auth.Post("/login", s.login)
	auth.Post("/change-password", s.require, s.changePassword)
	app.Get("/api/auth/session", s.require, s.me)
	app.Post("/api/auth/logout", s.require, s.logout)
	app.Post("/api/auth/logout-all", s.require, s.logoutAll)
	app.Get("/api/organizations", s.require, s.organizations)
	app.Post("/api/organizations", s.require, s.createOrganization)
	app.Post("/api/invitations/accept", s.require, s.acceptInvitation)
	org := app.Group("/api/organizations/:orgID", s.require, s.membership)
	org.Get("/members", s.members)
	org.Post("/invitations", s.write, s.invite)
	org.Get("/students", s.students)
	org.Post("/students", s.write, s.createStudent)
	org.Put("/students/:studentID", s.write, s.updateStudent)
	org.Delete("/students/:studentID", s.write, s.archiveStudent)
	app.Get("/api/admin/users", s.require, s.admin, s.users)
	app.Get("/api/admin/organizations", s.require, s.admin, s.platformOrganizations)
	app.Get("/api/admin/audit-logs", s.require, s.admin, s.auditLogs)
	app.Patch("/api/admin/users/:userID", s.require, s.admin, s.updateUser)
	return app
}
func user(c fiber.Ctx) User { return c.Locals("user").(User) }
func (s *Server) changePassword(c fiber.Ctx) error {
	var b struct {
		CurrentPassword string `json:"currentPassword"`
		NewPassword     string `json:"newPassword"`
	}
	if c.Bind().Body(&b) != nil || len(b.NewPassword) < 12 || len(b.NewPassword) > 72 {
		return fiber.NewError(400, "New password must be 12–72 bytes")
	}
	var old string
	if e := s.db.QueryRow(c.Context(), `SELECT password_hash FROM users WHERE id=$1`, user(c).ID).Scan(&old); e != nil {
		return e
	}
	if bcrypt.CompareHashAndPassword([]byte(old), []byte(b.CurrentPassword)) != nil {
		return fiber.NewError(400, "Current password is incorrect")
	}
	h, e := bcrypt.GenerateFromPassword([]byte(b.NewPassword), 12)
	if e != nil {
		return e
	}
	tx, e := s.db.Begin(c.Context())
	if e != nil {
		return e
	}
	defer tx.Rollback(context.Background())
	tag, e := tx.Exec(c.Context(), `UPDATE users SET password_hash=$1 WHERE id=$2 AND password_hash=$3`, string(h), user(c).ID, old)
	if e != nil {
		return e
	}
	if tag.RowsAffected() != 1 {
		return fiber.NewError(409, "Password changed; please sign in again")
	}
	if _, e = tx.Exec(c.Context(), `DELETE FROM sessions WHERE user_id=$1`, user(c).ID); e != nil {
		return e
	}
	if _, e = tx.Exec(c.Context(), `INSERT INTO audit_logs(actor_id,action,target_id) VALUES($1,'user.password_change',$2)`, user(c).ID, user(c).ID); e != nil {
		return e
	}
	if e = tx.Commit(c.Context()); e != nil {
		return e
	}
	return s.logout(c)
}
func (s *Server) require(c fiber.Ctx) error {
	var u User
	err := s.db.QueryRow(c.Context(), `SELECT u.id,u.name,u.email,u.role FROM sessions s JOIN users u ON u.id=s.user_id WHERE s.token_hash=$1 AND s.expires_at>now() AND NOT u.banned`, hash(c.Cookies("ecigo_session"))).Scan(&u.ID, &u.Name, &u.Email, &u.Role)
	if errors.Is(err, pgx.ErrNoRows) {
		return fiber.ErrUnauthorized
	}
	if err != nil {
		return err
	}
	c.Locals("user", u)
	return c.Next()
}
func (s *Server) session(c fiber.Ctx, u User) error {
	raw := token()
	expires := time.Now().Add(7 * 24 * time.Hour)
	_, err := s.db.Exec(c.Context(), `INSERT INTO sessions(token_hash,user_id,expires_at) VALUES($1,$2,$3)`, hash(raw), u.ID, expires)
	if err != nil {
		return err
	}
	c.Cookie(&fiber.Cookie{Name: "ecigo_session", Value: raw, HTTPOnly: true, Secure: os.Getenv("COOKIE_SECURE") == "true", SameSite: "Lax", Path: "/", Expires: expires})
	return c.JSON(fiber.Map{"user": u})
}
func (s *Server) register(c fiber.Ctx) error {
	var b struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if c.Bind().Body(&b) != nil {
		return fiber.ErrBadRequest
	}
	b.Email = strings.ToLower(strings.TrimSpace(b.Email))
	b.Name = strings.TrimSpace(b.Name)
	if b.Name == "" || len(b.Name) > 150 || !validEmail(b.Email) || len(b.Password) < 12 || len(b.Password) > 72 {
		return fiber.NewError(400, "Name, valid email and password of 12–72 bytes required")
	}
	h, err := bcrypt.GenerateFromPassword([]byte(b.Password), 12)
	if err != nil {
		return err
	}
	var u User
	err = s.db.QueryRow(c.Context(), `INSERT INTO users(name,email,password_hash) VALUES($1,$2,$3) RETURNING id,name,email,role`, b.Name, b.Email, string(h)).Scan(&u.ID, &u.Name, &u.Email, &u.Role)
	if err != nil {
		return err
	}
	return s.session(c, u)
}

var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("invalid-login-placeholder"), 12)

func (s *Server) login(c fiber.Ctx) error {
	var b struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if c.Bind().Body(&b) != nil {
		return fiber.ErrBadRequest
	}
	var u User
	var h string
	var banned bool
	err := s.db.QueryRow(c.Context(), `SELECT id,name,email,role,password_hash,banned FROM users WHERE email=$1`, strings.ToLower(strings.TrimSpace(b.Email))).Scan(&u.ID, &u.Name, &u.Email, &u.Role, &h, &banned)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if err != nil {
		h = string(dummyHash)
	}
	match := bcrypt.CompareHashAndPassword([]byte(h), []byte(b.Password))
	if err != nil || match != nil || banned {
		return fiber.NewError(401, "Invalid credentials")
	}
	return s.session(c, u)
}
func (s *Server) me(c fiber.Ctx) error { return c.JSON(fiber.Map{"user": user(c)}) }
func (s *Server) logout(c fiber.Ctx) error {
	_, e := s.db.Exec(c.Context(), `DELETE FROM sessions WHERE token_hash=$1`, hash(c.Cookies("ecigo_session")))
	if e != nil {
		return e
	}
	c.Cookie(&fiber.Cookie{Name: "ecigo_session", Value: "", Path: "/", HTTPOnly: true, Secure: os.Getenv("COOKIE_SECURE") == "true", SameSite: "Lax", Expires: time.Unix(1, 0)})
	return c.SendStatus(204)
}
func (s *Server) logoutAll(c fiber.Ctx) error {
	_, e := s.db.Exec(c.Context(), `DELETE FROM sessions WHERE user_id=$1`, user(c).ID)
	if e != nil {
		return e
	}
	return s.logout(c)
}
func (s *Server) membership(c fiber.Ctx) error {
	if _, e := uuid.Parse(c.Params("orgID")); e != nil {
		return fiber.ErrNotFound
	}
	var role string
	e := s.db.QueryRow(c.Context(), `SELECT role FROM organization_members WHERE organization_id=$1 AND user_id=$2`, c.Params("orgID"), user(c).ID).Scan(&role)
	if errors.Is(e, pgx.ErrNoRows) {
		return fiber.ErrForbidden
	}
	if e != nil {
		return e
	}
	c.Locals("orgRole", role)
	return c.Next()
}
func (s *Server) write(c fiber.Ctx) error {
	r := c.Locals("orgRole").(string)
	if r != "owner" && r != "admin" {
		return fiber.ErrForbidden
	}
	return c.Next()
}
func (s *Server) admin(c fiber.Ctx) error {
	if user(c).Role != "admin" {
		return fiber.ErrForbidden
	}
	return c.Next()
}
func rowsJSON(c fiber.Ctx, rows pgx.Rows) error {
	defer rows.Close()
	out := []map[string]any{}
	for rows.Next() {
		v, e := rows.Values()
		if e != nil {
			return e
		}
		m := map[string]any{}
		for i, f := range rows.FieldDescriptions() {
			if f.DataTypeOID == 2950 {
				switch id := v[i].(type) {
				case [16]byte:
					v[i] = uuid.UUID(id).String()
				}
			}
			m[f.Name] = v[i]
		}
		out = append(out, m)
	}
	if e := rows.Err(); e != nil {
		return e
	}
	return c.JSON(out)
}
func (s *Server) organizations(c fiber.Ctx) error {
	r, e := s.db.Query(c.Context(), `SELECT o.id::text,o.name,o.slug,m.role FROM organizations o JOIN organization_members m ON m.organization_id=o.id WHERE m.user_id=$1 ORDER BY o.name`, user(c).ID)
	if e != nil {
		return e
	}
	return rowsJSON(c, r)
}

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

func (s *Server) createOrganization(c fiber.Ctx) error {
	var b struct {
		Name string `json:"name"`
		Slug string `json:"slug"`
	}
	if c.Bind().Body(&b) != nil {
		return fiber.ErrBadRequest
	}
	b.Name = strings.TrimSpace(b.Name)
	if b.Name == "" || len(b.Name) > 150 || !slugPattern.MatchString(b.Slug) || len(b.Slug) > 80 {
		return fiber.NewError(400, "Valid name and lowercase slug required")
	}
	tx, e := s.db.Begin(c.Context())
	if e != nil {
		return e
	}
	defer tx.Rollback(context.Background())
	var id string
	if e = tx.QueryRow(c.Context(), `INSERT INTO organizations(name,slug) VALUES($1,$2) RETURNING id`, b.Name, b.Slug).Scan(&id); e != nil {
		return e
	}
	if _, e = tx.Exec(c.Context(), `INSERT INTO organization_members VALUES($1,$2,'owner')`, id, user(c).ID); e != nil {
		return e
	}
	if e = tx.Commit(c.Context()); e != nil {
		return e
	}
	return c.Status(201).JSON(fiber.Map{"id": id, "name": b.Name, "slug": b.Slug, "role": "owner"})
}
func (s *Server) members(c fiber.Ctx) error {
	r, e := s.db.Query(c.Context(), `SELECT u.id::text,u.name,u.email,m.role FROM organization_members m JOIN users u ON u.id=m.user_id WHERE m.organization_id=$1 ORDER BY u.name`, c.Params("orgID"))
	if e != nil {
		return e
	}
	return rowsJSON(c, r)
}
func (s *Server) invite(c fiber.Ctx) error {
	var b struct {
		Email string `json:"email"`
		Role  string `json:"role"`
	}
	if c.Bind().Body(&b) != nil {
		return fiber.ErrBadRequest
	}
	b.Email = strings.ToLower(strings.TrimSpace(b.Email))
	if !validEmail(b.Email) || (b.Role != "admin" && b.Role != "member") {
		return fiber.ErrBadRequest
	}
	if b.Role == "admin" && c.Locals("orgRole") != "owner" {
		return fiber.ErrForbidden
	}
	raw := token()
	_, e := s.db.Exec(c.Context(), `INSERT INTO organization_invitations(organization_id,email,role,token_hash,expires_at) VALUES($1,$2,$3,$4,now()+interval '48 hours')`, c.Params("orgID"), b.Email, b.Role, hash(raw))
	if e != nil {
		return e
	}
	return c.Status(201).JSON(fiber.Map{"token": raw, "expiresInHours": 48, "delivery": "manual"})
}
func (s *Server) acceptInvitation(c fiber.Ctx) error {
	var b struct {
		Token string `json:"token"`
	}
	if c.Bind().Body(&b) != nil {
		return fiber.ErrBadRequest
	}
	tx, e := s.db.Begin(c.Context())
	if e != nil {
		return e
	}
	defer tx.Rollback(context.Background())
	var org, role string
	e = tx.QueryRow(c.Context(), `UPDATE organization_invitations SET accepted_at=now() WHERE token_hash=$1 AND email=$2 AND accepted_at IS NULL AND expires_at>now() RETURNING organization_id,role`, hash(b.Token), user(c).Email).Scan(&org, &role)
	if errors.Is(e, pgx.ErrNoRows) {
		return fiber.NewError(400, "Invalid or expired invitation")
	}
	if e != nil {
		return e
	}
	_, e = tx.Exec(c.Context(), `INSERT INTO organization_members VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, org, user(c).ID, role)
	if e != nil {
		return e
	}
	if e = tx.Commit(c.Context()); e != nil {
		return e
	}
	return c.JSON(fiber.Map{"organizationId": org})
}

type Student struct {
	StudentNo string `json:"student_no"`
	FullName  string `json:"full_name"`
	Email     string `json:"email"`
	Phone     string `json:"phone"`
	Status    string `json:"status"`
}

func bindStudent(c fiber.Ctx) (Student, error) {
	var b Student
	if c.Bind().Body(&b) != nil {
		return b, fiber.ErrBadRequest
	}
	b.FullName = strings.TrimSpace(b.FullName)
	b.StudentNo = strings.TrimSpace(b.StudentNo)
	if b.Status == "" {
		b.Status = "active"
	}
	if b.FullName == "" || len(b.FullName) > 200 || b.StudentNo == "" || len(b.StudentNo) > 50 || len(b.Phone) > 40 || (b.Email != "" && !validEmail(b.Email)) || (b.Status != "active" && b.Status != "inactive" && b.Status != "graduated" && b.Status != "archived") {
		return b, fiber.NewError(400, "Invalid student fields")
	}
	return b, nil
}
func (s *Server) students(c fiber.Ctx) error {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	if page < 1 {
		page = 1
	}
	limit, _ := strconv.Atoi(c.Query("limit", "20"))
	if limit < 1 || limit > 100 {
		limit = 20
	}
	q := c.Query("q")
	status := c.Query("status")
	r, e := s.db.Query(c.Context(), `SELECT id::text,student_no,full_name,email,phone,status,count(*) OVER() AS total FROM students WHERE organization_id=$1 AND ($2='' OR full_name ILIKE '%'||$2||'%' OR student_no ILIKE '%'||$2||'%') AND ($3='' OR status=$3) ORDER BY created_at DESC,id LIMIT $4 OFFSET $5`, c.Params("orgID"), q, status, limit, (page-1)*limit)
	if e != nil {
		return e
	}
	return rowsJSON(c, r)
}
func (s *Server) saveStudent(c fiber.Ctx, update bool) error {
	b, e := bindStudent(c)
	if e != nil {
		return e
	}
	tx, e := s.db.Begin(c.Context())
	if e != nil {
		return e
	}
	defer tx.Rollback(context.Background())
	var id string
	action := "student.create"
	if update {
		if _, e = uuid.Parse(c.Params("studentID")); e != nil {
			return fiber.ErrNotFound
		}
		action = "student.update"
		e = tx.QueryRow(c.Context(), `UPDATE students SET student_no=$1,full_name=$2,email=$3,phone=$4,status=$5,updated_at=now() WHERE id=$6 AND organization_id=$7 RETURNING id`, b.StudentNo, b.FullName, b.Email, b.Phone, b.Status, c.Params("studentID"), c.Params("orgID")).Scan(&id)
	} else {
		e = tx.QueryRow(c.Context(), `INSERT INTO students(organization_id,student_no,full_name,email,phone,status) VALUES($1,$2,$3,$4,$5,$6) RETURNING id`, c.Params("orgID"), b.StudentNo, b.FullName, b.Email, b.Phone, b.Status).Scan(&id)
	}
	if errors.Is(e, pgx.ErrNoRows) {
		return fiber.ErrNotFound
	}
	if e != nil {
		return e
	}
	_, e = tx.Exec(c.Context(), `INSERT INTO audit_logs(actor_id,organization_id,action,target_id) VALUES($1,$2,$3,$4)`, user(c).ID, c.Params("orgID"), action, id)
	if e != nil {
		return e
	}
	if e = tx.Commit(c.Context()); e != nil {
		return e
	}
	if !update {
		c.Status(201)
	}
	return c.JSON(fiber.Map{"id": id})
}
func (s *Server) createStudent(c fiber.Ctx) error { return s.saveStudent(c, false) }
func (s *Server) updateStudent(c fiber.Ctx) error { return s.saveStudent(c, true) }
func (s *Server) archiveStudent(c fiber.Ctx) error {
	if _, e := uuid.Parse(c.Params("studentID")); e != nil {
		return fiber.ErrNotFound
	}
	tx, e := s.db.Begin(c.Context())
	if e != nil {
		return e
	}
	defer tx.Rollback(context.Background())
	tag, e := tx.Exec(c.Context(), `UPDATE students SET status='archived',updated_at=now() WHERE id=$1 AND organization_id=$2`, c.Params("studentID"), c.Params("orgID"))
	if e != nil {
		return e
	}
	if tag.RowsAffected() == 0 {
		return fiber.ErrNotFound
	}
	_, e = tx.Exec(c.Context(), `INSERT INTO audit_logs(actor_id,organization_id,action,target_id) VALUES($1,$2,'student.archive',$3)`, user(c).ID, c.Params("orgID"), c.Params("studentID"))
	if e != nil {
		return e
	}
	if e = tx.Commit(c.Context()); e != nil {
		return e
	}
	return c.SendStatus(204)
}
func (s *Server) users(c fiber.Ctx) error {
	r, e := s.db.Query(c.Context(), `SELECT id::text,name,email,role,banned FROM users ORDER BY created_at DESC LIMIT 100`)
	if e != nil {
		return e
	}
	return rowsJSON(c, r)
}
func adminPage(c fiber.Ctx) int {
	page, _ := strconv.Atoi(c.Query("page", "1"))
	if page < 1 {
		page = 1
	}
	if page > 100000 {
		page = 100000
	}
	return (page - 1) * 50
}
func (s *Server) platformOrganizations(c fiber.Ctx) error {
	r, e := s.db.Query(c.Context(), `SELECT o.id::text,o.name,o.slug,o.created_at,(SELECT count(*) FROM organization_members m WHERE m.organization_id=o.id) AS member_count,(SELECT count(*) FROM students st WHERE st.organization_id=o.id) AS student_count FROM organizations o ORDER BY o.created_at DESC,o.id LIMIT 51 OFFSET $1`, adminPage(c))
	if e != nil {
		return e
	}
	return rowsJSON(c, r)
}
func (s *Server) auditLogs(c fiber.Ctx) error {
	r, e := s.db.Query(c.Context(), `SELECT a.id::text,a.action,a.target_id,a.created_at,coalesce(u.email,'System') AS actor_email,coalesce(o.name,'Platform') AS organization_name FROM audit_logs a LEFT JOIN users u ON u.id=a.actor_id LEFT JOIN organizations o ON o.id=a.organization_id ORDER BY a.created_at DESC,a.id DESC LIMIT 51 OFFSET $1`, adminPage(c))
	if e != nil {
		return e
	}
	return rowsJSON(c, r)
}
func (s *Server) updateUser(c fiber.Ctx) error {
	if _, e := uuid.Parse(c.Params("userID")); e != nil {
		return fiber.ErrNotFound
	}
	if c.Params("userID") == user(c).ID {
		return fiber.NewError(400, "Cannot change your own admin access")
	}
	var b struct {
		Role   string `json:"role"`
		Banned bool   `json:"banned"`
	}
	if c.Bind().Body(&b) != nil || (b.Role != "admin" && b.Role != "user") {
		return fiber.ErrBadRequest
	}
	tx, e := s.db.Begin(c.Context())
	if e != nil {
		return e
	}
	defer tx.Rollback(context.Background())
	tag, e := tx.Exec(c.Context(), `UPDATE users SET role=$1,banned=$2 WHERE id=$3`, b.Role, b.Banned, c.Params("userID"))
	if e != nil {
		return e
	}
	if tag.RowsAffected() == 0 {
		return fiber.ErrNotFound
	}
	if b.Banned {
		if _, e = tx.Exec(c.Context(), `DELETE FROM sessions WHERE user_id=$1`, c.Params("userID")); e != nil {
			return e
		}
	}
	_, e = tx.Exec(c.Context(), `INSERT INTO audit_logs(actor_id,action,target_id) VALUES($1,'user.update',$2)`, user(c).ID, c.Params("userID"))
	if e != nil {
		return e
	}
	if e = tx.Commit(c.Context()); e != nil {
		return e
	}
	return c.SendStatus(204)
}
