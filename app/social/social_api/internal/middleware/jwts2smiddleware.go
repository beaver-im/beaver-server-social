package middleware

import (
	"net/http"

	"github.com/beaver-im/beaver-server-social/app/social/social_api/internal/config"
	socialjwt "github.com/beaver-im/beaver-server-social/middleware/jwt"
	"github.com/zeromicro/go-zero/rest"
)

// JwtS2sMiddleware 由 .api 的 `@server middleware: JwtS2s` 声明接线。
// 验票中间件在 middleware/jwt（内部走 utils/s2s.Verify），这里只负责用本服务配置装配，不含验签逻辑。
type JwtS2sMiddleware struct {
	mw rest.Middleware
}

func NewJwtS2sMiddleware(c config.Config) *JwtS2sMiddleware {
	return &JwtS2sMiddleware{mw: socialjwt.NewJwtS2s(c.S2S.Secret, "social:internal", socialjwt.MustVerifier(c.Assertion))}
}

func (m *JwtS2sMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return m.mw(next)
}
