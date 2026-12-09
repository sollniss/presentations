//go:build slides

// Package faults holds the code of the slide about SQL faults and network
// faults.
package faults

import (
	"database/sql"
	"net/http"
	"testing"
	"time"

	"github.com/sollniss/dokime"
	"github.com/sollniss/dokime/httpenv"
	"github.com/sollniss/dokime/netfault"
)

func sqlFaults(s *httpenv.Session) {
	// #region sql_faults
	db := s.Store[*sql.DB]()

	// 最初の INSERT だけ、他のトランザクションと衝突
	db.On("INSERT audit_log").Times(1).
		Fail(dokime.FaultConflict)

	// COMMIT は成功させ、応答だけ切断する
	db.On("COMMIT").AfterEffect().
		Fail(dokime.FaultConnLost)

	// 読み取りは全部2秒待ち
	db.On("read *").Delay(2 * time.Second)
	// #endregion
}

func netFaults(t *testing.T, payments http.Handler) {
	env, err := httpenv.New(
		func(_ *testing.T, s *dokime.FactoryContext) http.Handler {
			return http.NotFoundHandler()
		},
		httpenv.WithUpstream("api.payments.example", payments, dokime.WithName("payments")),
		// #region net_enable
		netfault.WithFaults("payments"),
		// #endregion
	)
	if err != nil {
		t.Fatal(err)
	}
	env.RunInBubble(t, func(s *httpenv.Session) {
		// #region net_faults
		payments := netfault.NetworkFor(s, "payments")

		// レスポンス側の接続をリセットする
		reset := payments.Add(
			netfault.ResetAfter(netfault.Downstream, 0))
		s.App.POST("/checkout").Expect().
			Status(http.StatusBadGateway)
		reset.Remove()

		// 片道 40ms ± 10ms の遅延
		payments.Add(netfault.Latency(
			40*time.Millisecond, 10*time.Millisecond))
		// #endregion
	})
}
