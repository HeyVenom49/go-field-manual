package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/you/dukaan/auth"
)

// Real password hashing is slow on purpose. These tests hash many
// passwords, so they use the lowest cost; auth's own test checks the
// real cost is 12.
func TestMain(m *testing.M) {
	auth.Cost = bcrypt.MinCost
	os.Exit(m.Run())
}

// login signs a new customer up and logs them in. It returns the cookie.
func (s *testShop) login(t *testing.T, email, pw string) *http.Cookie {
	t.Helper()
	saved := s.cookie
	s.cookie = nil
	defer func() { s.cookie = saved }()
	if w := s.do(t, "POST", "/v1/signup", `{"email":"`+email+`","password":"`+pw+`"}`); w.Code != http.StatusCreated {
		t.Fatalf("signup = %d %s", w.Code, w.Body)
	}
	w := s.do(t, "POST", "/v1/login", `{"email":"`+email+`","password":"`+pw+`"}`)
	if w.Code != http.StatusNoContent {
		t.Fatalf("login = %d %s", w.Code, w.Body)
	}
	for _, c := range w.Result().Cookies() {
		if c.Name == "dukaan_session" {
			if !c.HttpOnly || !c.Secure || c.SameSite != http.SameSiteLaxMode {
				t.Errorf("cookie must be HttpOnly, Secure and SameSite=Lax: %+v", c)
			}
			return c
		}
	}
	t.Fatal("login set no dukaan_session cookie")
	return nil
}

func TestOrdersNeedLogin(t *testing.T) {
	s := newShop(t)
	s.cookie = nil
	if w := s.do(t, "POST", "/v1/orders", `{"lines":[{"sku":"TEA-01","qty":1}]}`); w.Code != http.StatusUnauthorized {
		t.Errorf("POST /v1/orders without login = %d, want 401", w.Code)
	}
	if w := s.do(t, "GET", "/v1/products/TEA-01", ""); w.Code != http.StatusOK {
		t.Errorf("browsing products must not need login: %d", w.Code)
	}
}

func TestAdminNeedsAdmin(t *testing.T) {
	s := newShop(t)
	if w := s.do(t, "PATCH", "/v1/admin/products/TEA-01", `{"price":26000}`); w.Code != http.StatusForbidden {
		t.Errorf("customer: PATCH admin = %d, want 403", w.Code)
	}
	// Make an admin straight in the store (Part 9's dukaanctl does this for real).
	h, _ := auth.HashPassword("admin password 1")
	s.store.CreateUser(context.Background(), auth.User{ID: "usr_admin", Email: "boss@example.com", PasswordHash: h, Admin: true})
	s.cookie = s.loginExisting(t, "boss@example.com", "admin password 1")
	// PATCH changes only the fields sent: the name and stock stay.
	w := s.do(t, "PATCH", "/v1/admin/products/tea-01", `{"price":26000}`)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), `"price":26000`) || !strings.Contains(w.Body.String(), `"name":"Assam tea"`) {
		t.Fatalf("admin: PATCH = %d %s", w.Code, w.Body)
	}
	if g := s.do(t, "GET", "/v1/products/TEA-01", ""); !strings.Contains(g.Body.String(), `"price":26000`) {
		t.Errorf("new price not served: %s", g.Body)
	}
	if w := s.do(t, "PATCH", "/v1/admin/products/TEA-01", `{"price":-1}`); w.Code != http.StatusBadRequest {
		t.Errorf("negative price = %d, want 400", w.Code)
	}
	if w := s.do(t, "PATCH", "/v1/admin/products/NOPE-9", `{"price":100}`); w.Code != http.StatusNotFound {
		t.Errorf("PATCH missing product = %d, want 404", w.Code)
	}
	// POST adds a new product, and refuses an SKU that exists.
	newProduct := `{"sku":"rice-04","name":"Basmati rice 1kg","category":"Groceries","price":14550,"stock":60}`
	if w := s.do(t, "POST", "/v1/admin/products", newProduct); w.Code != http.StatusCreated || w.Header().Get("Location") != "/v1/products/RICE-04" {
		t.Errorf("POST product = %d %s (Location %q)", w.Code, w.Body, w.Header().Get("Location"))
	}
	if w := s.do(t, "POST", "/v1/admin/products", newProduct); w.Code != http.StatusConflict {
		t.Errorf("POST same SKU again = %d, want 409", w.Code)
	}
	if w := s.do(t, "POST", "/v1/admin/products", `{"sku":"X-1","name":"","price":1,"stock":1}`); w.Code != http.StatusBadRequest {
		t.Errorf("POST without a name = %d, want 400", w.Code)
	}
}

// loginExisting logs in a user that already exists.
func (s *testShop) loginExisting(t *testing.T, email, pw string) *http.Cookie {
	t.Helper()
	s.cookie = nil
	w := s.do(t, "POST", "/v1/login", `{"email":"`+email+`","password":"`+pw+`"}`)
	for _, c := range w.Result().Cookies() {
		if c.Name == "dukaan_session" {
			return c
		}
	}
	t.Fatalf("login = %d %s", w.Code, w.Body)
	return nil
}

func TestSessionExpiredAndLoggedOut(t *testing.T) {
	s := newShop(t)
	order := `{"lines":[{"sku":"JAR-03","qty":1}]}`
	if w := s.do(t, "POST", "/v1/orders", order); w.Code != http.StatusCreated {
		t.Fatalf("logged in: %d", w.Code)
	}
	if w := s.do(t, "POST", "/v1/logout", ""); w.Code != http.StatusNoContent {
		t.Fatalf("logout = %d", w.Code)
	}
	// The browser may still send the old cookie: it must no longer work.
	if w := s.do(t, "POST", "/v1/orders", order); w.Code != http.StatusUnauthorized {
		t.Errorf("after logout = %d, want 401", w.Code)
	}

	// An expired session, put straight into the store.
	u, _ := s.store.UserByEmail(context.Background(), "test@example.com")
	tok, hash := auth.NewToken()
	s.store.CreateSession(context.Background(), u.ID, hash, time.Now().Add(-time.Minute))
	s.cookie = &http.Cookie{Name: "dukaan_session", Value: tok}
	if w := s.do(t, "POST", "/v1/orders", order); w.Code != http.StatusUnauthorized {
		t.Errorf("expired session = %d, want 401", w.Code)
	}
	s.cookie = &http.Cookie{Name: "dukaan_session", Value: "made-up"}
	if w := s.do(t, "POST", "/v1/orders", order); w.Code != http.StatusUnauthorized {
		t.Errorf("made-up token = %d, want 401", w.Code)
	}
}

func TestLoginWrongPasswordSameError(t *testing.T) {
	s := newShop(t)
	s.cookie = nil
	wrongPw := s.do(t, "POST", "/v1/login", `{"email":"test@example.com","password":"not the password"}`)
	noUser := s.do(t, "POST", "/v1/login", `{"email":"nobody@example.com","password":"not the password"}`)
	// The same answer both ways, so nobody can find out which emails have accounts.
	if wrongPw.Code != http.StatusUnauthorized || noUser.Code != wrongPw.Code || noUser.Body.String() != wrongPw.Body.String() {
		t.Errorf("wrong password: %d %s; unknown email: %d %s", wrongPw.Code, wrongPw.Body, noUser.Code, noUser.Body)
	}
}

func TestSignupRules(t *testing.T) {
	s := newShop(t)
	s.cookie = nil
	if w := s.do(t, "POST", "/v1/signup", `{"email":"TEST@example.com","password":"another password"}`); w.Code != http.StatusConflict {
		t.Errorf("same email, other case = %d, want 409", w.Code)
	}
	if w := s.do(t, "POST", "/v1/signup", `{"email":"new@example.com","password":"9 chars!!"}`); w.Code != http.StatusBadRequest {
		t.Errorf("9-character password = %d, want 400", w.Code)
	}
	if w := s.do(t, "POST", "/v1/signup", `{"email":"not-an-email","password":"long enough pw"}`); w.Code != http.StatusBadRequest {
		t.Errorf("bad email = %d, want 400", w.Code)
	}
}

func TestOtherCustomersOrderIs404(t *testing.T) {
	s := newShop(t)
	w := s.do(t, "POST", "/v1/orders", `{"lines":[{"sku":"JAR-03","qty":1}]}`)
	loc := w.Header().Get("Location")
	s.cookie = s.login(t, "ravi@example.com", "ravi's password")
	if g := s.do(t, "GET", loc, ""); g.Code != http.StatusNotFound {
		t.Errorf("another customer's order = %d, want 404", g.Code)
	}
}

func TestListMyOrders(t *testing.T) {
	s := newShop(t)
	s.do(t, "POST", "/v1/orders", `{"lines":[{"sku":"JAR-03","qty":1}]}`)
	s.do(t, "POST", "/v1/orders", `{"lines":[{"sku":"TEA-01","qty":1}]}`)
	mine := s.cookie
	s.cookie = s.login(t, "ravi@example.com", "ravi's password")
	s.do(t, "POST", "/v1/orders", `{"lines":[{"sku":"MUG-02","qty":1}]}`)

	s.cookie = mine
	w := s.do(t, "GET", "/v1/orders", "")
	var got struct{ Items []map[string]any }
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("%d %s", w.Code, w.Body)
	}
	if len(got.Items) != 2 || got.Items[0]["total"] != 25000.0 || got.Items[1]["total"] != 1250.0 {
		t.Errorf("my orders = %v, want my 2 orders, newest (tea) first", got.Items)
	}
	s.cookie = nil
	if w := s.do(t, "GET", "/v1/orders", ""); w.Code != http.StatusUnauthorized {
		t.Errorf("without login = %d, want 401", w.Code)
	}
}
