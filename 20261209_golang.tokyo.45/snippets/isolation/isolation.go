//go:build slides

// Package isolation holds the code of the slide about 1 transaction for each
// test.
package isolation

import (
	"fmt"
	"net/http"
	"os"
	"testing"

	"github.com/sollniss/dokime"
	"github.com/sollniss/dokime/examples/tour/userapi"
	"github.com/sollniss/dokime/httpenv"
	"github.com/sollniss/dokime/sqlstore"
)

var env *httpenv.Environment

// #region isolation_env
func TestMain(m *testing.M) {
	db, err := userapi.Open("users.db") // DB は全テストで共有
	// #skip
	if err != nil {
		os.Exit(setupFailed(err))
	}
	// #endskip

	env, err = httpenv.New(
		func(_ *testing.T, s *dokime.FactoryContext) http.Handler {
			// このテスト専用のトランザクションの中の DB
			return userapi.New(sqlstore.DB(s), http.DefaultClient)
		},
		sqlstore.WithDB(db),
	)
	// #skip
	if err != nil {
		os.Exit(setupFailed(err))
	}
	// #endskip
	m.Run()
}

// #endregion

// #region isolation_tests
// 両方とも同じ name="alice"（UNIQUE）を作る
func TestCreateUser(t *testing.T) {
	env.Run(t, func(s *httpenv.Session) {
		s.App.POST("/users").
			JSON(userapi.NewUser{Name: "alice"}).
			Expect().Status(http.StatusCreated)
	})
}

func TestCreateUser_NameIsTaken(t *testing.T) {
	env.Run(t, func(s *httpenv.Session) {
		s.App.POST("/users").
			JSON(userapi.NewUser{Name: "alice"}).
			Expect().Status(http.StatusCreated)
		s.App.POST("/users").
			JSON(userapi.NewUser{Name: "alice"}).
			Expect().Status(http.StatusConflict)
	})
}

// #endregion

func setupFailed(err error) int {
	fmt.Fprintln(os.Stderr, "setup:", err)
	return 1
}
