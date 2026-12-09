//go:build slides

// Package custom holds the code of the slides about a response type, a
// session, and an assertion mixin of your own.
package custom

import (
	"bytes"
	"fmt"
	"net/http"
	"testing"

	"github.com/sollniss/dokime"
	"github.com/sollniss/dokime/examples/tour/userapi"
	"github.com/sollniss/dokime/ext"
	"github.com/sollniss/dokime/httpenv"
	"github.com/sollniss/dokime/sqlstore"
	"github.com/sollniss/dokime/x/jsonq"
)

// #region resp_type
type Resp struct {
	httpenv.ResponseBase[*Resp] // Status, Header, As, ...
	jsonq.JSONExt[*Resp]        // JSON("path").String(...)
}

// ドメインの言葉でアサーション
func (r *Resp) Verified(name string) *Resp {
	r.Response.T.Helper() // 失敗したら呼び出し元の行を指す
	return r.Status(http.StatusOK).
		JSON("name").String(name).
		JSON("verified").Bool(true)
}

// #endregion

func respEnv(t *testing.T, factory func(*testing.T, *dokime.FactoryContext) http.Handler) {
	// #region resp_env
	env, err := httpenv.NewWithResponse[*Resp](factory)
	// #endregion
	if err != nil {
		t.Fatal(err)
	}
	env.Run(t, func(s *httpenv.ResponseSession[*Resp]) {
		path := "/users/1/verify"
		// #region resp_use
		s.App.POST(path).Expect().Verified("alice")
		// #endregion
	})
}

// #region session_type
type Session struct {
	dokime.SessionBase[*Session]
	httpenv.CallsAs[*Resp] // HTTPUpstream, Egress
	sqlstore.DBMixin       // DB

	App httpenv.AppOf[*httpenv.DefaultRequest[*Resp], *Resp]
}

// ドメインの言葉でヘルパー
func (s *Session) Verify(u userapi.User) *Resp {
	return s.App.POST(fmt.Sprintf("/users/%d/verify", u.ID)).Expect()
}

// #endregion

var env *dokime.EnvironmentOf[*Session]

func sessionEnv() error {
	var err error
	env, err = dokime.NewCustomEnvironment(
		func(_ *testing.T, s *dokime.FactoryContext) *Session {
			app := userapi.New(sqlstore.DB(s), httpenv.EgressClientFor(s))
			return &Session{App: httpenv.NewAppOf[*httpenv.DefaultRequest[*Resp], *Resp](s, app)}
		},
	)
	return err
}

// #region session_use
func TestVerifyUser(t *testing.T) {
	env.Run(t, func(s *Session) {
		alice := s.Fixture[userapi.User]()
		s.Verify(alice).Verified(alice.Name)
	})
}

// #endregion

// #region mixin
type BodyExt[Self any] struct {
	*ext.MixinBase[Self]
}

func (e *BodyExt[Self]) BodyContains(want string) Self {
	e.Payload.T.Helper()
	if e.Chain.Failed() {
		return e.Owner // 最初の失敗だけ報告して、あとは素通り
	}
	if !bytes.Contains(e.Payload.Body, []byte(want)) {
		e.Chain.Derive("BodyContains").Failf("assert", "the body does not contain %q", want)
	}
	return e.Owner
}

// #endregion
