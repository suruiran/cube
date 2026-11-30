package sqlx

import (
	"database/sql"
	"iter"
	"strings"
)

func ToMapSeq(rows *sql.Rows, uppercase bool) (iter.Seq2[map[string]any, error], error) {
	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}

	if uppercase {
		for i, n := range cols {
			cols[i] = strings.ToUpper(n)
		}
	}

	return func(yield func(map[string]any, error) bool) {
		ptrs := make([]any, len(cols))
		vals := make([]any, len(cols))
		for idx := range len(cols) {
			var tmp any
			vals[idx] = tmp
			ptrs[idx] = &vals[idx]
		}

		for rows.Next() {
			err := rows.Scan(ptrs...)
			if err != nil {
				yield(nil, err)
				return
			}
			var mapv = map[string]any{}
			for idx := range len(cols) {
				mapv[cols[idx]] = vals[idx]
			}
			if !yield(mapv, nil) {
				return
			}
		}
	}, nil
}
