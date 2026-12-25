// Package scope carries who a request is being served for, and makes the
// database narrow itself to them.
//
// A reseller must never read, change or delete a customer that is not
// theirs. Getting that right by remembering to add a condition at every call
// site is not a strategy: this package has one place that decides whether a
// statement must be narrowed and one that narrows it, registered on the
// database handle the whole panel shares. A query that forgets is narrowed
// anyway, and so is one written next year by somebody who never read this.
//
// It sits below both the database and the service layer so that neither has
// to import the other to use it.
package scope

import (
	"context"
	"errors"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type key struct{}

// Scope is the operator a request is being served for.
//
// The zero value is unrestricted, which is what every internal caller gets:
// the reconciler, the subscription service, the Telegram bot and the CLI all
// work across the whole panel and none of them is acting for an operator.
type Scope struct {
	// AdminID is the operator this request is served for -- their own id.
	// It is what a new row is stamped with as its owner, and what the
	// per-operator state keyed by operator (the subscription-clash cooldown,
	// the barred message) is filed under. Zero with Restricted set is the
	// owner's own customers, which is a real and different thing from "no
	// restriction" -- hence the separate flag rather than a sentinel.
	AdminID uint

	// Owners is the set of operator ids whose customers this request may
	// reach, and the set the automatic narrowing matches owner_id against.
	//
	// A reseller's set is their own id alone, so they behave exactly as
	// before this field existed. An admin's is their own id and every
	// reseller they created, so one admin reads the whole of their tree
	// through the same single mechanism. Empty falls back to AdminID, so a
	// scope built the old way -- AdminID with Restricted and no Owners --
	// still narrows to that one id.
	Owners []uint

	// AdminStamp is the admin_id to write on a customer this request creates:
	// the admin at the top of the creator's chain. An admin stamps their own
	// id; a reseller stamps the admin above them; the owner stamps zero. Kept
	// apart from AdminID because a reseller's owner_id is their own id while
	// the admin_id they stamp is their parent's.
	AdminStamp uint

	// Restricted narrows every customer and group query to Owners.
	Restricted bool

	// Machine marks a request let in on a wui_ machine token rather than a
	// signed-in person. The token is the owner's, so it reaches what the owner
	// reaches for managing the machine as a node; but it travels in every
	// request and can be read out of a log or a backup, so it must not reach
	// what would let a leak keep the door open. The route gates
	// (requireOperator, refuseOperatorToken) keep it off the owner-only routes;
	// this flag lets a service refuse a single field for the same reason -- a
	// WireGuard PostUp/PostDown, which runs a shell on the server.
	Machine bool

	// Capped is an admin or a reseller: someone held to the users and
	// tokens they were given, to the tunnels they were given, and stopped
	// while paused -- narrowed to their tree or not. An admin the owner
	// lets see every customer is not narrowed (Restricted is false) and is
	// capped all the same: seeing everyone is not selling without limit.
	Capped bool

	// Actor is who is making the request, the owner included: the name on
	// each line of the capacity ledger. Zero is the panel itself.
	Actor uint

	// Hidden is the group the owner puts this operator's customers in and
	// never shows them.
	//
	// It is carried here because it has to be stripped on the way out of
	// every list and put back on the way in to every write, and passing it
	// down as an argument would mean a path that forgot it would leak the
	// label the owner uses to tell whose customers are whose -- or, worse,
	// let the operator take a customer out of it.
	Hidden string

	// Interfaces is which tunnels this operator may put a customer on. Nil
	// is no restriction, which is what the owner and a panel administrator
	// get; an empty map is a reseller who has been given none, and is a
	// real state -- one kept on the panel with nothing left to sell.
	Interfaces map[uint]bool

	// ClientLimit is how many customers this operator may hold at once.
	// Zero is no limit.
	ClientLimit int

	// Barred, when set, says why this operator may not create anything
	// right now: switched off, term ended, or allowance gone. Their
	// existing customers are stopped by the same facts, computed where
	// service is decided; this is the half that has to be said out loud,
	// because an operator whose form silently failed would open a support
	// ticket rather than pay for more.
	Barred string
}

// OwnerList is the operator ids this scope narrows to: Owners when it is
// set, and the one AdminID otherwise. Everything that narrows -- the
// automatic callback and the hand-written aggregates alike -- reads the set
// through here, so a reseller (one id) and an admin (their tree) are the
// same query with a longer list.
func (s Scope) OwnerList() []uint {
	if len(s.Owners) > 0 {
		return s.Owners
	}
	return []uint{s.AdminID}
}

// Allows reports whether this operator may sell the given tunnel.
func (s Scope) Allows(interfaceID uint) bool {
	if s.Interfaces == nil {
		return true
	}
	return s.Interfaces[interfaceID]
}

// Hides reports whether a group name is the one kept from this operator.
func (s Scope) Hides(name string) bool {
	return s.Restricted && s.Hidden != "" && strings.EqualFold(name, s.Hidden)
}

// Visible drops the hidden group from a list of names.
func (s Scope) Visible(names []string) []string {
	if !s.Restricted || s.Hidden == "" {
		return names
	}
	out := names[:0]
	for _, n := range names {
		if !s.Hides(n) {
			out = append(out, n)
		}
	}
	return out
}

// With attaches a scope to a context. Everything below reads it from there
// rather than taking it as an argument, so a call site cannot silently skip
// it by not being updated.
func With(ctx context.Context, s Scope) context.Context {
	return context.WithValue(ctx, key{}, s)
}

// Of reads the scope back. An unscoped context is unrestricted.
func Of(ctx context.Context) Scope {
	s, _ := ctx.Value(key{}).(Scope)
	return s
}

// OwnerOf is the id to stamp on something this request creates.
func OwnerOf(ctx context.Context) uint { return Of(ctx).AdminID }

// AdminStampOf is the admin_id to stamp on a customer this request creates:
// the admin at the top of the creator's chain, or zero when there is none.
func AdminStampOf(ctx context.Context) uint { return Of(ctx).AdminStamp }

// Narrow applies the caller's own-customers condition to a query builder.
//
// Used where the table is not the one Register can see -- a count over
// accounts, a group aggregate -- with the column spelled out. Register and
// this apply the same condition, and applying it twice is harmless.
func Narrow(ctx context.Context, q *gorm.DB, column string) *gorm.DB {
	s := Of(ctx)
	if !s.Restricted {
		return q
	}
	return q.Where(column+" IN ?", s.OwnerList())
}

// Register makes the narrowing automatic for the customers table.
//
// Every query, update and delete that names it gets "owner_id = ?" appended
// when the context carries a restricted scope. This is the backstop: a
// handler that forgets, a helper added later, a path nobody thought about --
// all narrowed anyway, and the only way to reach another operator's
// customers is to run with no scope at all, which no request from a browser
// ever does.
func Register(db *gorm.DB) error {
	narrow := func(tx *gorm.DB) {
		if tx.Statement == nil || tx.Statement.Context == nil {
			return
		}
		s := Of(tx.Statement.Context)
		if !s.Restricted {
			return
		}
		if tx.Statement.Table != "clients" &&
			(tx.Statement.Schema == nil || tx.Statement.Schema.Table != "clients") {
			return
		}
		ids := s.OwnerList()
		values := make([]any, len(ids))
		for i, id := range ids {
			values[i] = id
		}
		tx.Statement.AddClause(clause.Where{Exprs: []clause.Expression{
			clause.IN{
				Column: clause.Column{Table: "clients", Name: "owner_id"},
				Values: values,
			},
		}})
	}

	if err := db.Callback().Query().Before("gorm:query").
		Register("wui:scope_query", narrow); err != nil {
		return err
	}
	// A Select(...).Scan(...) -- a SUM, a scanned count -- runs through the
	// row callback, not the query one. Without this a reseller's user
	// ceiling summed every customer on the panel.
	if err := db.Callback().Row().Before("gorm:row").
		Register("wui:scope_row", narrow); err != nil {
		return err
	}
	if err := db.Callback().Update().Before("gorm:update").
		Register("wui:scope_update", narrow); err != nil {
		return err
	}
	if err := db.Callback().Delete().Before("gorm:delete").
		Register("wui:scope_delete", narrow); err != nil {
		return err
	}

	// SQL written by hand is past narrowing: the condition above is a clause,
	// and a statement already written has no clauses to add it to. For an
	// operator who is restricted, such a statement on the customers' tables
	// is refused unless the code says it narrows itself (Vouch). One added
	// later that forgets fails, in its tests and in use, instead of handing
	// a reseller another reseller's customers.
	guard := func(tx *gorm.DB) {
		if tx.Statement == nil || tx.Statement.Context == nil || tx.Statement.SQL.Len() == 0 {
			return
		}
		if s := Of(tx.Statement.Context); !s.Restricted || vouched(tx.Statement.Context) {
			return
		}
		if namesTenantTable(tx.Statement.SQL.String()) {
			// AddError returns the error it was given; it is already on the statement.
			_ = tx.AddError(ErrUnscopedSQL)
		}
	}
	if err := db.Callback().Query().Before("gorm:query").
		Register("wui:scope_guard_query", guard); err != nil {
		return err
	}
	if err := db.Callback().Row().Before("gorm:row").
		Register("wui:scope_guard_row", guard); err != nil {
		return err
	}
	if err := db.Callback().Raw().Before("gorm:raw").
		Register("wui:scope_guard_raw", guard); err != nil {
		return err
	}
	return nil
}

// ErrUnscopedSQL is SQL written by hand on the customers' tables, run for a
// restricted operator without saying it narrows itself.
var ErrUnscopedSQL = errors.New("scope: SQL on customers' tables for a restricted operator must narrow itself (scope.Vouch)")

type vouchKey struct{}

// Vouch marks a context whose hand-written SQL narrows itself to the
// operator -- with Narrow's condition, or by ids already narrowed. Used at
// the one statement that does, never passed further down.
func Vouch(ctx context.Context) context.Context {
	return context.WithValue(ctx, vouchKey{}, true)
}

func vouched(ctx context.Context) bool {
	v, _ := ctx.Value(vouchKey{}).(bool)
	return v
}

// tenantTables are the tables whose rows belong to an operator's customers.
var tenantTables = []string{"clients", "accounts", "client_groups"}

// namesTenantTable reports whether sql names one of them as a word.
func namesTenantTable(sql string) bool {
	lower := strings.ToLower(sql)
	for _, t := range tenantTables {
		for i := 0; ; {
			j := strings.Index(lower[i:], t)
			if j < 0 {
				break
			}
			at := i + j
			before := at == 0 || !isWordByte(lower[at-1])
			after := at+len(t) == len(lower) || !isWordByte(lower[at+len(t)])
			if before && after {
				return true
			}
			i = at + len(t)
		}
	}
	return false
}

func isWordByte(b byte) bool {
	return b == '_' || b >= 'a' && b <= 'z' || b >= '0' && b <= '9'
}
