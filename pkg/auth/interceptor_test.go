package auth

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
)

func TestInterceptorWithConfig(t *testing.T) {
	tests := []struct {
		name       string
		cfg        InterceptorConfig
		path       string
		headers    map[string]string
		paramName  string
		paramValue string
		wantStatus int
	}{
		{
			name:       "missing tenant is rejected",
			cfg:        InterceptorConfig{TenantParam: "orgID"},
			path:       "/accounts/:orgID/:accountID/limits",
			paramName:  "orgID",
			paramValue: "TN-1",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "blank tenant is rejected",
			cfg:        InterceptorConfig{TenantParam: "orgID"},
			path:       "/accounts/:orgID/:accountID/limits",
			headers:    map[string]string{DefaultTenantHeader: "   "},
			paramName:  "orgID",
			paramValue: "TN-1",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "tenant without scoped param is accepted",
			cfg:        InterceptorConfig{},
			path:       "/accounts",
			headers:    map[string]string{DefaultTenantHeader: "TN-1"},
			wantStatus: http.StatusOK,
		},
		{
			name:       "tenant matching the route param is accepted",
			cfg:        InterceptorConfig{TenantParam: "orgID"},
			path:       "/accounts/:orgID/:accountID/limits",
			headers:    map[string]string{DefaultTenantHeader: "TN-1"},
			paramName:  "orgID",
			paramValue: "TN-1",
			wantStatus: http.StatusOK,
		},
		{
			name:       "tenant not matching the route param is forbidden",
			cfg:        InterceptorConfig{TenantParam: "orgID"},
			path:       "/accounts/:orgID/:accountID/limits",
			headers:    map[string]string{DefaultTenantHeader: "TN-1"},
			paramName:  "orgID",
			paramValue: "TN-2",
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "skip path bypasses the check",
			cfg:        InterceptorConfig{SkipPaths: []string{"/health/live"}},
			path:       "/health/live",
			wantStatus: http.StatusOK,
		},
		{
			name:       "allow missing tenant bypasses the check",
			cfg:        InterceptorConfig{AllowMissingTenant: true},
			path:       "/accounts",
			wantStatus: http.StatusOK,
		},
		{
			name:       "custom tenant header is honored",
			cfg:        InterceptorConfig{TenantHeader: "x-org"},
			path:       "/accounts",
			headers:    map[string]string{"x-org": "TN-9"},
			wantStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := echo.New()
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			for k, v := range tt.headers {
				req.Header.Set(k, v)
			}
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)
			c.SetPath(tt.path)
			if tt.paramName != "" {
				c.SetParamNames(tt.paramName)
				c.SetParamValues(tt.paramValue)
			}

			handler := InterceptorWithConfig(tt.cfg)(func(c echo.Context) error {
				return c.NoContent(http.StatusOK)
			})

			if err := handler(c); err != nil {
				e.HTTPErrorHandler(err, c)
			}

			assert.Equal(t, tt.wantStatus, rec.Code)
		})
	}
}

func TestInterceptorTenantBodyField(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		body       string
		cfg        InterceptorConfig
		wantStatus int
	}{
		{
			name:       "body tenant matching the header is accepted",
			method:     http.MethodPost,
			body:       `{"org_id":"TN-1"}`,
			cfg:        InterceptorConfig{TenantBodyField: "org_id"},
			wantStatus: http.StatusOK,
		},
		{
			name:       "body tenant not matching the header is forbidden",
			method:     http.MethodPost,
			body:       `{"org_id":"TN-2"}`,
			cfg:        InterceptorConfig{TenantBodyField: "org_id"},
			wantStatus: http.StatusForbidden,
		},
		{
			name:       "missing body field is left to the handler",
			method:     http.MethodPost,
			body:       `{"amount":10}`,
			cfg:        InterceptorConfig{TenantBodyField: "org_id"},
			wantStatus: http.StatusOK,
		},
		{
			name:       "empty body field is left to the handler",
			method:     http.MethodPost,
			body:       `{"org_id":"  "}`,
			cfg:        InterceptorConfig{TenantBodyField: "org_id"},
			wantStatus: http.StatusOK,
		},
		{
			name:       "null body field is left to the handler",
			method:     http.MethodPut,
			body:       `{"org_id":null}`,
			cfg:        InterceptorConfig{TenantBodyField: "org_id"},
			wantStatus: http.StatusOK,
		},
		{
			name:       "invalid json is left to the handler",
			method:     http.MethodPost,
			body:       `{"org_id":`,
			cfg:        InterceptorConfig{TenantBodyField: "org_id"},
			wantStatus: http.StatusOK,
		},
		{
			name:       "non textual body field is left to the handler",
			method:     http.MethodPost,
			body:       `{"org_id":123}`,
			cfg:        InterceptorConfig{TenantBodyField: "org_id"},
			wantStatus: http.StatusOK,
		},
		{
			name:       "body field is ignored on get",
			method:     http.MethodGet,
			body:       `{"org_id":"TN-2"}`,
			cfg:        InterceptorConfig{TenantBodyField: "org_id"},
			wantStatus: http.StatusOK,
		},
		{
			name:       "body larger than the limit is not inspected",
			method:     http.MethodPost,
			body:       `{"org_id":"TN-2"}`,
			cfg:        InterceptorConfig{TenantBodyField: "org_id", MaxBodySize: 5},
			wantStatus: http.StatusOK,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := echo.New()
			req := httptest.NewRequest(tt.method, "/accounts", strings.NewReader(tt.body))
			req.Header.Set(DefaultTenantHeader, "TN-1")
			rec := httptest.NewRecorder()
			c := e.NewContext(req, rec)
			c.SetPath("/accounts")

			handler := InterceptorWithConfig(tt.cfg)(func(c echo.Context) error {
				return c.NoContent(http.StatusOK)
			})

			if err := handler(c); err != nil {
				e.HTTPErrorHandler(err, c)
			}

			assert.Equal(t, tt.wantStatus, rec.Code)
		})
	}
}

func TestInterceptorTenantBodyFieldRestoresBody(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/accounts", strings.NewReader(`{"org_id":"TN-1"}`))
	req.Header.Set(DefaultTenantHeader, "TN-1")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPath("/accounts")

	handler := InterceptorWithConfig(InterceptorConfig{TenantBodyField: "org_id"})(func(c echo.Context) error {
		body, err := io.ReadAll(c.Request().Body)
		assert.NoError(t, err)
		assert.JSONEq(t, `{"org_id":"TN-1"}`, string(body))
		return c.NoContent(http.StatusOK)
	})

	assert.NoError(t, handler(c))
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestInterceptorTenantBodyFieldRestoresOversizedBody(t *testing.T) {
	payload := `{"pad":"` + strings.Repeat("x", 32) + `","org_id":"TN-2"}`

	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/accounts", strings.NewReader(payload))
	req.Header.Set(DefaultTenantHeader, "TN-1")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.SetPath("/accounts")

	handler := InterceptorWithConfig(InterceptorConfig{
		TenantBodyField: "org_id",
		MaxBodySize:     10,
	})(func(c echo.Context) error {
		body, err := io.ReadAll(c.Request().Body)
		assert.NoError(t, err)
		assert.Equal(t, payload, string(body))
		return c.NoContent(http.StatusOK)
	})

	assert.NoError(t, handler(c))
	assert.Equal(t, http.StatusOK, rec.Code)
}

func TestGetTenant(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("x-custom-tenant", "  TN-7  ")
	c := e.NewContext(req, httptest.NewRecorder())

	assert.Equal(t, "TN-7", GetTenant(c, "x-custom-tenant"))
	assert.Equal(t, "", GetTenant(c, DefaultTenantHeader))
}
