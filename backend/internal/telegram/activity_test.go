package telegram

import (
	"testing"

	"github.com/BnBSolutions/bnb-task-manager/backend/internal/store"
)

func TestWants(t *testing.T) {
	me := store.Recipient{UserID: 1, Categories: []string{CatMoney}}
	if wants(me, 1, CatMoney) {
		t.Fatal("own action sent without notify_own")
	}
	if !wants(me, 2, CatMoney) || wants(me, 2, CatTasks) {
		t.Fatal("category filter wrong")
	}
	me.NotifyOwn = true
	if !wants(me, 1, CatMoney) {
		t.Fatal("own action not sent with notify_own")
	}
}

func TestRender(t *testing.T) {
	planned := "2026-12-18"
	got := render("ro", "task_moved", []any{"Shop <b>", "Logo", (*string)(nil), &planned})
	want := "📅 <b>Task mutat</b> în <b>Shop &lt;b&gt;</b>: Logo\nDe pe — pe <b>18.12.2026</b>"
	if got != want {
		t.Fatalf("got %q", got)
	}
	got = render("en", "payment_added", []any{"P", Money{Cents: 120050, Currency: "EUR"}, Date("2026-12-17")})
	if got != "💰 <b>Payment received</b> in <b>P</b>: <b>1 200.50 EUR</b> (17.12.2026)" {
		t.Fatalf("got %q", got)
	}
	if got := render("ru", "task_status", []any{"P", "T", Word("todo"), Word("done")}); got != "🔄 Задача в <b>P</b>: T\nСтатус: К выполнению → <b>Готово</b>" {
		t.Fatalf("got %q", got)
	}
	for _, lang := range []string{"ro", "ru", "en"} {
		for k := range activityTexts["ro"] {
			if _, ok := activityTexts[lang][k]; !ok {
				t.Errorf("%s misses %s", lang, k)
			}
		}
	}
}
