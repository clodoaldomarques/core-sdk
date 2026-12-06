package auth

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
)

const (
	// DefaultTenantHeader é o header confiável injetado pelo gateway.
	DefaultTenantHeader = "x-tenant"
	// DefaultCallerHeader identifica o serviço chamador (chamadas internas).
	DefaultCallerHeader = "x-caller"
	// defaultMaxBodySize limita a inspeção do body pelo interceptor.
	defaultMaxBodySize = 1 << 20 // 1 MiB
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
	// (ex.: "orgID"). Vazio desabilita a verificação de escopo por rota.
	TenantParam string
	// TenantBodyField é o campo JSON de topo do body que precisa bater com o
	// tenant (ex.: "org_id"). Quando o campo está ausente, nulo ou vazio a
	// checagem é ignorada e o handler decide. Vazio desabilita a checagem.
	TenantBodyField string
	// MaxBodySize limita quantos bytes do body são inspecionados. Corpos
	// maiores passam sem checagem (o handler valida o bind). Padrão: 1 MiB.
	MaxBodySize int64
	// SkipPaths libera rotas sem autenticação (ex.: health check e MCP).
	SkipPaths []string
	// AllowMissingTenant permite requisições sem tenant. Use apenas em rollout
	// gradual; em produção mantenha false.
	AllowMissingTenant bool
}

var defaultConfig = InterceptorConfig{
	TenantHeader: DefaultTenantHeader,
	MaxBodySize:  defaultMaxBodySize,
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
// ele corresponde ao recurso acessado (rota e/ou body).
func InterceptorWithConfig(cfg InterceptorConfig) echo.MiddlewareFunc {
	if cfg.TenantHeader == "" {
		cfg.TenantHeader = DefaultTenantHeader
	}
	if cfg.MaxBodySize <= 0 {
		cfg.MaxBodySize = defaultMaxBodySize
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

			if cfg.TenantBodyField != "" {
				if err := checkBodyTenant(c, cfg.TenantBodyField, tenant, cfg.MaxBodySize); err != nil {
					return err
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

// checkBodyTenant compara o campo JSON informado com o tenant confiável. O body
// é sempre restaurado para que o handler consiga lê-lo novamente.
func checkBodyTenant(c echo.Context, field, tenant string, maxBodySize int64) error {
	req := c.Request()
	if req.Body == nil {
		return nil
	}

	switch req.Method {
	case http.MethodPost, http.MethodPut, http.MethodPatch:
	default:
		return nil
	}

	original := req.Body
	body, err := io.ReadAll(io.LimitReader(original, maxBodySize+1))
	if err != nil {
		req.Body = io.NopCloser(io.MultiReader(bytes.NewReader(body), original))
		return nil
	}
	req.Body = io.NopCloser(bytes.NewReader(body))

	if int64(len(body)) > maxBodySize {
		// Corpo grande demais para inspeção: restaura o restante e deixa o
		// handler validar o bind.
		req.Body = io.NopCloser(io.MultiReader(bytes.NewReader(body), original))
		return nil
	}

	var payload map[string]json.RawMessage
	if err := json.Unmarshal(body, &payload); err != nil {
		// JSON inválido: o handler responde 400 no bind.
		return nil
	}

	raw, ok := payload[field]
	if !ok {
		return nil
	}

	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		// Campo não textual: o handler também não conseguiria fazer o bind.
		return nil
	}

	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}

	if value != tenant {
		return echo.NewHTTPError(http.StatusForbidden, "tenant mismatch")
	}

	return nil
}

func shouldSkipPath(path string, skipPaths []string) bool {
	for _, skipPath := range skipPaths {
		if path == skipPath {
			return true
		}
	}

	return false
}
