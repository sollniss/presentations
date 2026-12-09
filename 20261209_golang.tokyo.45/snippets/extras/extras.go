//go:build slides

// Package extras holds the code of the slide about the fake clock and the
// logs of the application.
package extras

import (
	"log/slog"
	"net/http"
	"testing"
	"time"

	"github.com/sollniss/dokime"
	"github.com/sollniss/dokime/httpenv"
)

type contractData struct {
	Years int `json:"years"`
}

func bubble(t *testing.T, env *httpenv.Environment, data contractData) {
	// #region bubble
	env.RunInBubble(t, func(s *httpenv.Session) {
		var contract struct{ ID string }
		s.App.POST("/contracts").JSON(data).
			Expect().Status(http.StatusCreated).
			As(&contract)

		s.Advance(2 * 365 * 24 * time.Hour) // 2年後へ

		s.App.GET("/contracts/" + contract.ID).
			Expect().Status(http.StatusGone)
	})
	// #endregion
}

func logs(factory func(*testing.T, *dokime.FactoryContext) http.Handler) (*httpenv.Environment, error) {
	// #region slog_env
	env, err := httpenv.New(factory,
		dokime.WithSlogDefault())
	// #endregion
	return env, err
}

func handler(_ http.ResponseWriter, r *http.Request) {
	// #region slog_app
	// アプリ側はいつもの slog のまま
	slog.InfoContext(r.Context(), "creating order")
	// #endregion
}
