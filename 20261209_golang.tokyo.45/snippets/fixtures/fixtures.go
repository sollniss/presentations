//go:build slides

// Package fixtures holds the code of the slides about fixtures, sub-sessions,
// and links between fixtures.
package fixtures

import (
	"context"
	"database/sql"
	"fmt"
	"net/http"
	"testing"

	"github.com/sollniss/dokime"
	"github.com/sollniss/dokime/examples/tour/userapi"
	"github.com/sollniss/dokime/fixture"
	"github.com/sollniss/dokime/httpenv"
	"github.com/sollniss/dokime/sqlstore"
)

var env *httpenv.Environment

// #region fixture_func
// デフォルト値でユーザーを作り、mod でテストに必要な項目だけ上書きする
func insertUser(ctx context.Context, db *sql.DB, mod func(*userapi.User)) (userapi.User, error) {
	s, _ := dokime.SessionFromContext(ctx)
	name := "user-" + dokime.CoreOf(s).Rand().String(6) // シード固定なので毎回同じ名前
	u := userapi.User{Name: name, Email: name + "@example.com"}
	mod(&u)
	res, err := db.ExecContext(ctx,
		"INSERT INTO users (name, email) VALUES (?, ?)", u.Name, u.Email)
	// #skip
	if err != nil {
		return u, err
	}
	// #endskip
	u.ID, err = res.LastInsertId()
	return u, err
}

// #endregion

func register(db *sql.DB) error {
	var err error
	// #region fixture_register
	env, err = httpenv.New(factory,
		// これで s.Fixture[userapi.User] が使える
		sqlstore.WithDB(db, dokime.WithFixture(insertUser)),
	)
	// #endregion
	return err
}

func factory(_ *testing.T, s *dokime.FactoryContext) http.Handler {
	return userapi.New(sqlstore.DB(s), http.DefaultClient)
}

// #region fixture_use
func TestDeleteUser(t *testing.T) {
	env.Run(t, func(s *httpenv.Session) {
		alice := s.Fixture[userapi.User](fixture.Set(func(u *userapi.User) {
			u.Name = "alice" // このテストで指定したい項目だけ上書き
		}))
		path := fmt.Sprintf("/users/%d", alice.ID)

		// サブセッションはセーブポイントの中で動く。
		// alice は見えるけど、隣のサブセッションでの削除は見えない
		s.Run("deletes the user", func(_ *testing.T, s *httpenv.Session) {
			s.App.DELETE(path).Expect().Status(http.StatusNoContent)
		})
		s.Run("still finds the user", func(_ *testing.T, s *httpenv.Session) {
			s.App.GET(path).Expect().Status(http.StatusOK)
		})
	})
}

// #endregion

type (
	Merchant struct {
		ID   int64
		Name string
	}
	Product struct {
		ID, MerchantID int64
	}
	Account struct {
		ID, Balance int64
	}
	Transfer struct {
		ID, FromID, ToID int64
	}
)

// #region links_def
var (
	productMerchant = fixture.NewLink( // 商品にはお店が必須
		func(p *Product, m Merchant) { p.MerchantID = m.ID }, fixture.Required())

	// 送金には口座が2つ。同じ型へのリンクが2本あるときはロールで呼び分ける
	transferFrom = fixture.NewLink(
		func(t *Transfer, a Account) { t.FromID = a.ID }, fixture.Required(), fixture.Role("from"))
	transferTo = fixture.NewLink(
		func(t *Transfer, a Account) { t.ToID = a.ID }, fixture.Required(), fixture.Role("to"))
)

// #endregion

func TestLinks(t *testing.T) {
	env.Run(t, func(s *httpenv.Session) {
		// #region links_use
		var merchant Merchant // お店は勝手に作られて、ここに入る
		products := s.FixtureN[Product](3, fixture.Into(&merchant))

		alice := s.Fixture[Account]()
		transfer := s.Fixture[Transfer](
			fixture.For(alice).OnRole("from"),                            // 送金元は alice
			fixture.Set(func(a *Account) { a.Balance = 0 }).OnRole("to"), // 送金先は残高0の新しい口座
		)
		// #endregion
		_, _, _, _, _ = products, transfer, productMerchant, transferFrom, transferTo
	})
}
