package middleware

import (
	"net/http"

	pgtx "Luna.LMS/server/db/postgres/tx"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func WrapTx(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(g *gin.Context) {
		err := pgx.BeginFunc(g.Request.Context(), pool, func(tx pgx.Tx) error {
			txCtx := pgtx.AsTx(g.Request.Context(), tx)
			g.Request = g.Request.WithContext(txCtx)

			g.Next()

			if g.IsAborted() {
				if err := g.Err(); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			g.AbortWithError(http.StatusInternalServerError, err)
			return
		}
	}
}
