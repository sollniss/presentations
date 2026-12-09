//go:build slides

// Package span holds the code of the slide about the calls and statements of
// 1 request.
package span

import (
	"database/sql"
	"net/http"

	"github.com/sollniss/dokime/examples/showcase"
	"github.com/sollniss/dokime/httpenv"
	"github.com/sollniss/dokime/x/jsonq"
)

type Resp struct {
	httpenv.ResponseBase[*Resp]
	httpenv.SentRequestsAs[*Resp, *SentReq]
	jsonq.JSONExt[*Resp]
}

type SentReq struct {
	httpenv.SentRequestBase[*SentReq]
	jsonq.JSONExt[*SentReq]
}

func (r *Resp) Paid(amountCents int64) *Resp {
	r.Response.T.Helper()
	return r.Status(http.StatusCreated).
		JSON("status").String("paid").
		JSON("amount_cents").Int(amountCents)
}

func checkout(s *httpenv.ResponseSession[*Resp], order showcase.OrderRequest, key string) {
	// #region span
	resp := s.App.POST("/orders").
		Header("Idempotency-Key", key).
		JSON(order).
		Expect().Paid(3600)

	// このリクエストが出した外部呼び出しだけを確認（リトライでも同じキーか）
	charges := resp.Calls("POST /v1/charges").Count(2)
	for _, charge := range charges.All() {
		charge.Sent().JSON("idempotency_key").String(key)
	}

	// このリクエストの SQL だけを数える（N+1 チェック）
	s.Store[*sql.DB]().SpanCalls(resp.Span(), "read products").Count(1)
	// #endregion
}
