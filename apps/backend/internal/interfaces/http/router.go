package httpapi

import (
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humagin"
	"github.com/gin-gonic/gin"

	"github.com/Mineru98/samsara-toy/apps/backend/internal/application"
)

type Config struct {
	AllowedOrigins []string
	ServerURL      string
	ReleaseMode    bool
	EnableLogger   bool
}

func NewRouter(
	cfg Config,
	boards *application.BoardService,
	columns *application.ColumnService,
	cards *application.CardService,
) (*gin.Engine, huma.API) {
	if cfg.ReleaseMode {
		gin.SetMode(gin.ReleaseMode)
	}

	InstallProblemErrorFactory()

	engine := gin.New()
	engine.Use(gin.Recovery())
	if cfg.EnableLogger {
		engine.Use(gin.Logger())
	}
	engine.Use(corsMiddleware(cfg.AllowedOrigins))

	humaCfg := huma.DefaultConfig("Trello Clone API", "1.0.0")
	humaCfg.Info.Description = "Lightweight Kanban workspace API built with Gin, Huma v2, SQLite (WAL), and clean DDD boundaries. No authentication is required in this local template."
	humaCfg.Tags = []*huma.Tag{
		{Name: "Boards", Description: "Create, list, inspect, update, and delete Kanban boards."},
		{Name: "Columns", Description: "Manage ordered columns inside a board."},
		{Name: "Cards", Description: "Create, update, move, reorder, and delete cards."},
		{Name: "System", Description: "Health and runtime diagnostics."},
	}
	if cfg.ServerURL != "" {
		humaCfg.Servers = []*huma.Server{
			{URL: cfg.ServerURL, Description: "Local development server"},
		}
	}
	humaCfg.DocsRenderer = huma.DocsRendererSwaggerUI
	humaCfg.DocsRendererConfig = map[string]any{
		"tryItOutEnabled":        true,
		"displayRequestDuration": true,
	}

	api := humagin.New(engine, humaCfg)
	api.UseMiddleware(requestPathMiddleware)
	RegisterRoutes(api, boards, columns, cards)

	return engine, api
}

func corsMiddleware(allowedOrigins []string) gin.HandlerFunc {
	allowAll := false
	allowed := make(map[string]struct{}, len(allowedOrigins))
	for _, origin := range allowedOrigins {
		trimmed := strings.TrimSpace(origin)
		if trimmed == "" {
			continue
		}
		if trimmed == "*" {
			allowAll = true
			continue
		}
		allowed[trimmed] = struct{}{}
	}

	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if origin != "" {
			if allowAll {
				c.Header("Access-Control-Allow-Origin", "*")
			} else if _, ok := allowed[origin]; ok {
				c.Header("Access-Control-Allow-Origin", origin)
				c.Header("Vary", "Origin")
			}
			c.Header("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Content-Type, Accept")
		}

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
