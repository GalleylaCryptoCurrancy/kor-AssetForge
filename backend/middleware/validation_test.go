package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/parkerwinner/kor-AssetForge/models"
)

const validStellarAddress = "GCNIPSNVY5VAEAP3YNQWF7ZARHP5FZRE33XJO5CV7RET7XCZX3JGVUPE"

func validationRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(ValidateRequestBody())
	r.POST("/auth/register", ValidateJSON[models.RegisterRequest](), func(c *gin.Context) {
		// The handler can still bind the restored body itself.
		var req models.RegisterRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		validated, ok := ValidatedRequest[models.RegisterRequest](c)
		if !ok || validated.Email != req.Email {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "validated request missing"})
			return
		}
		c.JSON(http.StatusCreated, gin.H{"email": req.Email})
	})
	r.POST("/action", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	return r
}

func postJSON(t *testing.T, r *gin.Engine, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	r.ServeHTTP(w, req)
	return w
}

func TestValidateJSONAcceptsValidRegisterRequest(t *testing.T) {
	body := `{"stellar_address":"` + validStellarAddress + `","email":"a@example.com","username":"alice","password":"correct-horse"}`
	w := postJSON(t, validationRouter(), "/auth/register", body)
	if w.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", w.Code, w.Body.String())
	}
}

func TestValidateJSONRejectsMissingAndInvalidFields(t *testing.T) {
	// Missing password, malformed email, bad-checksum Stellar address.
	body := `{"stellar_address":"GCNIPSNVY5VAEAP3YNQWF7ZARHP5FZRE33XJO5CV7RET7XCZX3JGVUPA","email":"not-an-email","username":"al"}`
	w := postJSON(t, validationRouter(), "/auth/register", body)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", w.Code, w.Body.String())
	}
	for _, want := range []string{`"code":"validation_failed"`, `"field":"stellar_address"`, `"field":"email"`, `"field":"username"`, `"field":"password"`, "password is required"} {
		if !strings.Contains(w.Body.String(), want) {
			t.Fatalf("expected %s in response, got %s", want, w.Body.String())
		}
	}
}

func TestValidateJSONRejectsWrongTypeAndEmptyBody(t *testing.T) {
	r := validationRouter()
	w := postJSON(t, r, "/auth/register", `{"email":123,"password":"correct-horse"}`)
	if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), `"field":"email"`) {
		t.Fatalf("expected 400 naming email, got %d: %s", w.Code, w.Body.String())
	}
	w = postJSON(t, r, "/auth/register", ``)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for empty body, got %d: %s", w.Code, w.Body.String())
	}
}

func TestValidateRequestBodyRejectsMalformedAndScalarJSON(t *testing.T) {
	r := validationRouter()
	for _, body := range []string{`{"email":`, `null`, `"hello"`, `42`} {
		w := postJSON(t, r, "/action", body)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("body %s: expected 400, got %d: %s", body, w.Code, w.Body.String())
		}
	}
}

func TestValidateRequestBodyAllowsEmptyBodyAndGET(t *testing.T) {
	r := validationRouter()
	if w := postJSON(t, r, "/action", ``); w.Code != http.StatusOK {
		t.Fatalf("empty POST body: expected 200, got %d: %s", w.Code, w.Body.String())
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/ping", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("GET: expected 200, got %d", w.Code)
	}
}
