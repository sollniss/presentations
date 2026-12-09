//go:build slides

// Package checkout holds a condensed version of the showcase test.
package checkout

import (
	"net/http"
	"slices"
	"strconv"
	"testing"

	"github.com/sollniss/dokime"
	"github.com/sollniss/dokime/examples/showcase"
	"github.com/sollniss/dokime/httpenv"
	"github.com/sollniss/dokime/x/htmlq"
	"github.com/sollniss/dokime/x/jsonq"
	"github.com/sollniss/dokime/x/mailenv"
)

type Resp struct {
	httpenv.ResponseBase[*Resp]
	jsonq.JSONExt[*Resp]
}

func (r *Resp) Paid(amountCents int64) *Resp {
	r.Response.T.Helper()
	return r.Status(http.StatusCreated).
		JSON("status").String("paid").
		JSON("amount_cents").Int(amountCents)
}

type Receipt struct {
	mailenv.MessageBase[*Receipt]
	mailenv.PartsAs[*Receipt, *ReceiptBody]
}

type ReceiptBody struct {
	mailenv.PartBase[*ReceiptBody]
	htmlq.HTMLExt[*ReceiptBody]
}

type Session struct {
	dokime.SessionBase[*Session]
	httpenv.CallsAs[*Resp]
	mailenv.MessagesAs[*Receipt]

	App httpenv.AppOf[*httpenv.DefaultRequest[*Resp], *Resp]
}

type Customer struct {
	ID    int64
	Email string
}

func checkout(s *Session, alice Customer, order showcase.OrderRequest, limitedID int64) {
	key := "order-1"
	// #region checkout
	// 決済サービスを1回だけ 503 にする
	s.Egress().On("POST https://payments.example/v1/charges").Times(1).
		Respond(http.StatusServiceUnavailable, `{"error":"try again"}`)

	resp := s.App.POST("/orders").Header("Idempotency-Key", key).JSON(order).Expect().Paid(3600)
	resp.Calls("POST /v1/charges").Count(2) // 1回失敗してリトライで成功

	receipt := s.Mail("mail").Await(mailenv.Recipient(alice.Email)).HTML() // メールの HTML パート
	receipt.HTML(".total").Text("36.00")                                   // 中身は CSS セレクターで確認

	s.Run("the last item goes to only 1 of 5 customers", func(t *testing.T, s *Session) {
		buyers := s.FixtureN[Customer](5)
		codes := s.Concurrent(len(buyers), func(_ dokime.TestingT, s *Session, i int) int {
			req := showcase.OrderRequest{CustomerID: buyers[i].ID, Items: []showcase.Item{{ProductID: limitedID, Quantity: 1}}}
			return s.App.POST("/orders").Header("Idempotency-Key", "last-"+strconv.Itoa(i)).
				JSON(req).Expect().Raw().StatusCode
		})
		if n := len(slices.DeleteFunc(codes, func(c int) bool { return c != http.StatusCreated })); n != 1 {
			t.Fatalf("%d orders created, want 1", n)
		}
		// このサブテストの決済だけが見える
		s.HTTPUpstream("payments").Calls("POST /v1/charges").Count(1)
	})
	// #endregion
}
