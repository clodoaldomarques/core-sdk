package auth

import (
	"net/http"
	"net/http/httptest"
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

func TestGetTenant(t *testing.T) {
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("x-custom-tenant", "  TN-7  ")
	c := e.NewContext(req, httptest.NewRecorder())

	assert.Equal(t, "TN-7", GetTenant(c, "x-custom-tenant"))
	assert.Equal(t, "", GetTenant(c, DefaultTenantHeader))
}
