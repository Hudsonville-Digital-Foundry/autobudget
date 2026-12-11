package mcp

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/web"
)

// A second address for MCP clients, AUTOBUDGET_MCP_URL, lets an Autobudget that stays on a private
// network take calls from claude.ai's servers. Only the machine endpoints answer there: MCP, the
// OAuth metadata, client registration and the token endpoint. People still sign in and approve a
// connection at APP_URL, so the sign-in pages never need a public address.

// publicPaths are the only paths that answer at AUTOBUDGET_MCP_URL.
var publicPaths = map[string]bool{
	"/mcp":                                  true,
	"/.well-known/oauth-protected-resource": true,
	"/.well-known/oauth-protected-resource/mcp": true,
	"/.well-known/oauth-authorization-server":   true,
	"/oauth/register":                           true,
	"/oauth/token":                              true,
}

type (
	publicURL       struct{}
	onPublicAddress struct{}
)

// publicAddress is the middleware that keeps AUTOBUDGET_MCP_URL to the machine endpoints.
type publicAddress struct {
	host string
}

func (p publicAddress) Handle(r *web.Request, next web.Next) *web.Response {
	ctx := context.WithValue(r.Context(), publicURL{}, "https://"+p.host)
	if !strings.EqualFold(r.Hostname(), p.host) {
		return next(r.WithContext(ctx))
	}
	if !publicPaths[r.URL.Path] {
		return web.Abort(http.StatusNotFound)
	}

	return next(r.WithContext(context.WithValue(ctx, onPublicAddress{}, true)))
}

// registerPublicAddress trusts AUTOBUDGET_MCP_URL's host beside APP_URL's, and limits what it serves.
func registerPublicAddress(app *laravel.Registrar) error {
	raw := strings.TrimSpace(app.Env().String("AUTOBUDGET_MCP_URL", ""))
	if raw == "" {
		return nil
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" || strings.Trim(parsed.Path, "/") != "" {
		return &invalidMCPURL{raw}
	}
	host := strings.ToLower(parsed.Hostname())

	appHost := ""
	if own, err := url.Parse(app.Config().App.URL); err == nil {
		appHost = strings.ToLower(own.Hostname())
	}
	if host == appHost {
		return &invalidMCPURL{raw + " (the same host as APP_URL)"}
	}

	app.Middleware(func(m *laravel.Middleware) {
		m.Replace(middleware.TrustHosts{Hosts: []string{appHost, "*." + appHost, host}})
		m.Global.Append(publicAddress{host: host})
	})

	return nil
}

type invalidMCPURL struct{ value string }

func (e *invalidMCPURL) Error() string {
	return "AUTOBUDGET_MCP_URL must be an https:// address with no path, such as https://autobudget-mcp.example.com, not " + e.value
}

// publicEndpoint is the MCP endpoint at AUTOBUDGET_MCP_URL, or "" without one.
func publicEndpoint(ctx context.Context) string {
	if base, _ := ctx.Value(publicURL{}).(string); base != "" {
		return base + "/mcp"
	}

	return ""
}

// authorizationBase is where people approve a connection: APP_URL when the client found Autobudget at
// AUTOBUDGET_MCP_URL, and otherwise the address the client used.
func authorizationBase(ctx context.Context) string {
	if public, _ := ctx.Value(onPublicAddress{}).(bool); public {
		return strings.TrimSuffix(config.From(ctx).App.URL, "/")
	}

	return issuer(ctx)
}
