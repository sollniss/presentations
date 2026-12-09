//go:build slides

// Package first holds the code of the slide "your first test".
package first

import (
	"database/sql"
	"fmt"
	"net/http"
	"testing"

	"github.com/sollniss/dokime/examples/tour/userapi"
	"github.com/sollniss/dokime/httpenv"
)

var db *sql.DB

// #region first_test
func TestCreateUser(t *testing.T) {
	httpenv.Run(t, userapi.New(db, http.DefaultClient), func(s *httpenv.Session) {
		var alice userapi.User
		s.App.POST("/users").
			JSON(userapi.NewUser{Name: "alice", Email: "alice@example.com"}).
			Expect(). // ここで送信
			Status(http.StatusCreated).
			As(&alice) // レスポンスの JSON を alice へ

		s.App.GET(fmt.Sprintf("/users/%d", alice.ID)).Expect().Status(http.StatusOK)
		s.App.GET("/users/0").Expect().Status(http.StatusNotFound)
	})
}

// #endregion
