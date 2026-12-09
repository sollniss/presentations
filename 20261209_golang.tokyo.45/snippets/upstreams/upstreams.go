//go:build slides

// Package upstreams holds the code of the slide about fake upstreams.
package upstreams

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/sollniss/dokime"
	"github.com/sollniss/dokime/examples/tour/userapi"
	"github.com/sollniss/dokime/httpenv"
	"github.com/sollniss/dokime/sqlstore"
)

func setup(t *testing.T) {
	// #region upstream_env
	env, err := httpenv.New(
		func(_ *testing.T, s *dokime.FactoryContext) http.Handler {
			// アプリは本番と同じ https://verify.example を呼ぶが、実際はフェイクに届く
			return userapi.New(sqlstore.DB(s), httpenv.EgressClientFor(s))
		},
		httpenv.WithUpstream("verify.example", verifyFake(), dokime.WithName("verify")),
	)
	// #endregion
	if err != nil {
		t.Fatal(err)
	}

	env.Run(t, func(s *httpenv.Session) {
		path := "/users/1/verify"
		// #region upstream_use
		// アプリが実際に送ったものを確認
		s.HTTPUpstream("verify").Calls("POST /v1/checks").Count(1).
			Last().Sent().ContentType("application/json")

		// このテストだけ外部サービスを 503 にする
		s.Egress().On("POST https://verify.example/v1/checks").
			Respond(http.StatusServiceUnavailable, `{"error":"down"}`)
		s.App.POST(path).Expect().Status(http.StatusBadGateway)
		// #endregion
	})
}

func verifyFake() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v1/checks", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]bool{"valid": true})
	})
	return mux
}
