package auth

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
)

const (
	// DefaultTenantHeader é o header confiável injetado pelo gateway.
	DefaultTenantHeader = "x-tenant"
	// DefaultCallerHeader identifica o serviço chamador (chamadas internas).
	DefaultCallerHeader = "x-caller"
)

// InterceptorConfig configura o interceptor de autenticação.
//
// A validação do token (JWT/OIDC) continua sendo responsabilidade do gateway.
// Este interceptor é a defesa em profundidade do serviço: ele garante que a
// requisição chegou com um tenant confiável e que esse tenant corresponde ao
// recurso acessado, impedindo que um chamador direto forje o header.
type InterceptorConfig struct {
	// TenantHeader é o header que carrega o tenant confiável. Padrão: x-tenant.
	TenantHeader string
	// TenantParam é o parâmetro de rota que precisa bater com o tenant
	// (ex.: "orgID"). Vazio desabilita a verificação de escopo.
	TenantParam string
	// SkipPaths libera rotas sem autenticação (ex.: health check e MCP).
	SkipPaths []string
	// AllowMissingTenant permite requisições sem tenant. Use apenas em rollout
	// gradual; em produção mantenha false.
	AllowMissingTenant bool
}

var defaultConfig = InterceptorConfig{
	TenantHeader: DefaultTenantHeader,
	SkipPaths: []string{
		"/",
		"/health/live",
		"/health/ready",
	},
}

// Interceptor aplica a configuração padrão.
func Interceptor() echo.MiddlewareFunc {
	return InterceptorWithConfig(defaultConfig)
}

// InterceptorWithConfig garante que a requisição traz um tenant confiável e que
// ele corresponde ao recurso acessado.
func InterceptorWithConfig(cfg InterceptorConfig) echo.MiddlewareFunc {
	if cfg.TenantHeader == "" {
		cfg.TenantHeader = DefaultTenantHeader
	}

	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			if shouldSkipPath(c.Path(), cfg.SkipPaths) {
				return next(c)
			}

			tenant := GetTenant(c, cfg.TenantHeader)
			if tenant == "" {
				if cfg.AllowMissingTenant {
					return next(c)
				}
				return echo.NewHTTPError(http.StatusUnauthorized, "missing tenant")
			}

			if cfg.TenantParam != "" {
				if resourceTenant := c.Param(cfg.TenantParam); resourceTenant != "" && resourceTenant != tenant {
					return echo.NewHTTPError(http.StatusForbidden, "tenant mismatch")
				}
			}

			return next(c)
		}
	}
}

// GetTenant lê o tenant do header confiável, sem espaços nas pontas.
func GetTenant(c echo.Context, header string) string {
	if header == "" {
		header = DefaultTenantHeader
	}
	return strings.TrimSpace(c.Request().Header.Get(header))
}

func shouldSkipPath(path string, skipPaths []string) bool {
	for _, skipPath := range skipPaths {
		if path == skipPath {
			return true
		}
	}

	return false
}
