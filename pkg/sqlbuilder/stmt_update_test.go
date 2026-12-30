package sqlbuilder_test

import (
	"testing"

	testingx "github.com/octohelm/x/testing"

	. "github.com/octohelm/storage/pkg/sqlbuilder"
	"github.com/octohelm/storage/pkg/sqlfrag"
	"github.com/octohelm/storage/pkg/sqlfrag/testutil"
)

func TestStmtUpdate(t *testing.T) {
	t0 := T(
		"t_0",
		Col("f_a"),
		Col("f_b"),
	)
	t1 := T(
		"t_1",
		Col("f_a"),
	)

	t.Run("update", func(t *testing.T) {
		fa := CastColumn[int](t0.F("f_a"))
		fb := CastColumn[int](t0.F("f_b"))

		testingx.Expect[sqlfrag.Fragment](t,
			Update(t0).
				Set(
					fa.By(Value(1)),
					fb.By(AsValue(CastColumn[int](t1.F("f_a")))),
				).
				From(t1).
				Where(
					fa.V(Eq(1)),
					Comment("Comment"),
				),
			testutil.BeFragment(`
UPDATE t_0
SET f_a = ?, f_b = t_1.f_a
FROM t_1
WHERE t_0.f_a = ?
/* Comment */`, 1, 1))
	})
}

func TestStmtUpdateFromWhere(t *testing.T) {
	t0 := T("t_0", Col("f_a"))
	t1 := T("t_1", Col("f_a"))
	t2 := T("t_2", Col("f_a"))
	fa := TypedColOf[int](t0, "f_a")
	update := Update(t0).Set(fa.By(Value(10)))
	join := Join(t2).On(sqlfrag.Pair("? = ?", t1.F("f_a"), t2.F("f_a")))

	const joined = `UPDATE t_0
SET f_a = ?
FROM t_1
JOIN t_2 ON t_1.f_a = t_2.f_a`
	const filtered = joined + "\nWHERE t_0.f_a = ?"

	check := func(t *testing.T, stmt *StmtUpdate, want string, wantArgs ...any) {
		t.Helper()
		q, args := sqlfrag.Collect(t.Context(), stmt)
		testingx.Expect(t, q, testingx.Equal(want))
		testingx.Expect(t, args, testingx.Equal(wantArgs))
	}

	t.Run("非空条件保留From中的JOIN", func(t *testing.T) {
		check(t, update.From(t1, join).Where(fa.V(Eq(20))), filtered, 10, 20)
	})

	t.Run("按SET、JOIN、WHERE的顺序绑定参数", func(t *testing.T) {
		withArg := Join(t2).On(sqlfrag.Pair("? = ? AND ? > ?", t1.F("f_a"), t2.F("f_a"), t2.F("f_a"), 15))
		stmt := update.From(t1, withArg, Comment("来源")).Where(fa.V(Eq(20)), Returning(fa))
		check(t, stmt, joined+" AND t_2.f_a > ?\nWHERE t_0.f_a = ?\nRETURNING t_0.f_a\n/* 来源 */", 10, 15, 20)
	})

	t.Run("重复设置条件只替换上次Where并保留原语句", func(t *testing.T) {
		first := update.From(t1, join).Where(fa.V(Eq(20)), Comment("旧"))
		second := first.Where(fa.V(Eq(30)), Comment("新"))
		check(t, second, filtered+"\n/* 新 */", 10, 30)
		check(t, first, filtered+"\n/* 旧 */", 10, 20)
	})

	t.Run("空条件仍可追加显式WHERE和其他子句", func(t *testing.T) {
		stmt := update.From(t1, join).Where(nil, Where(fa.V(Eq(20))))
		check(t, stmt.Where(nil, Comment("追加")), filtered+"\n/* 追加 */", 10, 20)
		check(t, stmt, filtered, 10, 20)
	})

	t.Run("先设置条件再追加From也能替换条件", func(t *testing.T) {
		stmt := update.Where(fa.V(Eq(20))).From(t1, join).Where(fa.V(Eq(30)))
		check(t, stmt, filtered, 10, 30)
	})

	t.Run("替换From中已有的WHERE不影响原语句", func(t *testing.T) {
		first := update.From(t1, Where(fa.V(Eq(20))), join)
		check(t, first.Where(fa.V(Eq(30))), filtered, 10, 30)
		check(t, first, filtered, 10, 20)
	})
}
