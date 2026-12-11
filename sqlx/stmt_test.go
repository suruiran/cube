package sqlx

import (
	"context"
	"fmt"
	"log/slog"
	"testing"
)

type _FakeDialect struct{}

func (*_FakeDialect) EnsureTables(ctx context.Context, infos []*ModelInfo) error {
	return nil
}

func (*_FakeDialect) ParamPlaceholder(index int) string {
	return "?"
}

var _ IDialect = (*_FakeDialect)(nil)

func TestStmtPrepare(t *testing.T) {
	slog.SetLogLoggerLevel(slog.LevelDebug)

	ctx := WithDialect(t.Context(), &_FakeDialect{})

	stmt, err := NewStmt(ctx, "SELECT * FROM table WHERE id = ${id}")
	if err != nil {
		t.Fatal(err)
	}

	args := stmt.argspool.Get()

	type Args struct {
		Id int64 `args:"id"`
	}

	err = stmt._FillArgs(args, Args{Id: 344})
	fmt.Println(err, args)
	err = stmt._FillArgs(args, &Args{Id: 122})
	fmt.Println(err, args)
}
