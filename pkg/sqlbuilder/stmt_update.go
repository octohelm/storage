package sqlbuilder

import (
	"context"
	"errors"
	"iter"
	"slices"

	"github.com/octohelm/storage/pkg/sqlfrag"
)

// UpdateNeedLimitByWhere 表示 UPDATE 缺少 where 限制时的错误。
var UpdateNeedLimitByWhere = errors.New("no where limit for update")

// Update 创建 UPDATE 语句。
func Update(table Table, modifiers ...string) *StmtUpdate {
	return &StmtUpdate{
		table:     table,
		modifiers: modifiers,
	}
}

// StmtUpdate 表示 UPDATE 语句。
type StmtUpdate struct {
	table     Table
	from      Table
	modifiers []string

	assignments   iter.Seq[Assignment]
	fromAdditions Additions
	additions     Additions
}

func (s *StmtUpdate) IsNil() bool {
	return s == nil || sqlfrag.IsNil(s.table) || s.assignments == nil
}

func (s StmtUpdate) SetBy(assignments iter.Seq[Assignment]) *StmtUpdate {
	s.assignments = assignments
	return &s
}

func (s StmtUpdate) Set(assignments ...Assignment) *StmtUpdate {
	if len(assignments) > 0 {
		s.assignments = slices.Values(assignments)
	}
	return &s
}

func (s StmtUpdate) From(table Table, additions ...Addition) *StmtUpdate {
	s.from = table

	if len(additions) > 0 {
		// 单独记录来源，同时保留 From 和 Where 交替调用时的追加顺序。
		s.fromAdditions = slices.Concat(s.fromAdditions, additions)
		s.additions = slices.Concat(s.additions, additions)
	}
	return &s
}

func (s StmtUpdate) Where(c sqlfrag.Fragment, additions ...Addition) *StmtUpdate {
	if c != nil {
		// 非空条件替换上一次 Where 及其附加项，只保留 From 带来的非 WHERE 子句。
		s.additions = make(Additions, 0, len(s.fromAdditions)+1+len(additions))
		for _, a := range s.fromAdditions {
			if !sqlfrag.IsNil(a) && a.AdditionType() != AdditionWhere {
				s.additions = append(s.additions, a)
			}
		}
		s.additions = append(s.additions, Where(c))
	} else {
		s.additions = slices.Clip(s.additions)
	}
	s.additions = append(s.additions, additions...)
	return &s
}

func (s *StmtUpdate) Frag(ctx context.Context) iter.Seq2[string, []any] {
	if s.from != nil {
		ctx = ContextWithToggles(ctx, Toggles{
			ToggleMultiTable: true,
		})
	}

	return func(yield func(string, []any) bool) {
		if !yield("\nUPDATE", nil) {
			return
		}

		for i := range s.modifiers {
			if !yield(" "+s.modifiers[i], nil) {
				return
			}
		}

		if !yield(" ", nil) {
			return
		}

		for q, args := range s.table.Frag(ctx) {
			if !yield(q, args) {
				return
			}
		}

		if assignments := s.assignments; assignments != nil {
			if !yield("\nSET ", nil) {
				return
			}

			for q, args := range sqlfrag.Join(", ", sqlfrag.NonNil(assignments)).Frag(ctx) {
				if !yield(q, args) {
					return
				}
			}
		}

		if s.from != nil {
			if !yield("\nFROM ", nil) {
				return
			}
			for q, args := range s.from.Frag(ctx) {
				if !yield(q, args) {
					return
				}
			}
		}

		for q, args := range s.additions.Frag(ctx) {
			if !yield(q, args) {
				return
			}
		}
	}
}
