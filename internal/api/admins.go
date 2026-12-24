package api

import (
	"net/http"
	"strings"

	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/operators"
)

// The operator list: who signs in to this panel, and how much of it they get.
//
// Everything here is the owner's, enforced by requireAdminManager on the
// route. An administrator who could add administrators would be an owner
// with extra steps, and a reseller who could see the list would know who
// else is selling on the same machine.

func (s *Server) handleListAdmins(w http.ResponseWriter, r *http.Request) {
	admins, err := s.admins.List(r.Context())
	if err != nil {
		fail(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": admins})
}

func (s *Server) handleGetAdmin(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	admin, err := s.admins.Get(r.Context(), id)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, admin)
}

func (s *Server) handleCreateAdmin(w http.ResponseWriter, r *http.Request) {
	var in operators.AdminInput
	if !decode(w, r, &in) {
		return
	}
	if !s.mayGrantPages(w, r, in) {
		return
	}
	admin, err := s.admins.Create(r.Context(), in)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	s.log.Warn("operator added", "username", admin.Username, "role", admin.Role,
		"by", adminName(r), "ip", clientIP(r))
	writeJSON(w, http.StatusCreated, admin)
}

func (s *Server) handleUpdateAdmin(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in operators.AdminInput
	if !decode(w, r, &in) {
		return
	}
	// The owner is the account this request is being made from, and an
	// owner who could edit themselves here could take away their own
	// access with no way back in.
	if me := adminFrom(r.Context()); me != nil && me.ID == id {
		writeError(w, http.StatusBadRequest,
			"change your own account from the security settings, not from here")
		return
	}
	if !s.mayGrantPages(w, r, in) {
		return
	}
	admin, err := s.admins.Update(r.Context(), id, in)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	// Switching a reseller off, moving their date or their allowance decides
	// whether every one of their customers is served. That is applied now --
	// peers removed or restored, sessions cut -- rather than on the next
	// tick, because the owner who flipped the switch is watching for it.
	s.reconcileNow()
	writeJSON(w, http.StatusOK, admin)
}

func (s *Server) handleDeleteAdmin(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if me := adminFrom(r.Context()); me != nil && me.ID == id {
		writeError(w, http.StatusBadRequest, "you cannot delete the account you are signed in with")
		return
	}
	mode := operators.DeleteMode(strings.TrimSpace(r.URL.Query().Get("clients")))
	if err := s.admins.Delete(r.Context(), id, mode, s.clients); err != nil {
		fail(w, s.log, err)
		return
	}
	s.reconcileNow()
	writeJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

// handleBulkAdmins changes a selection of resellers at once. The answer says
// how many changed and names every one that did not, and why.
func (s *Server) handleBulkAdmins(w http.ResponseWriter, r *http.Request) {
	var in operators.AdminBulkInput
	if !decode(w, r, &in) {
		return
	}
	// The owner's own row is refused inside, with the rest of the rules;
	// this only keeps the request from reaching the account making it.
	if me := adminFrom(r.Context()); me != nil {
		for _, id := range in.IDs {
			if id == me.ID {
				writeError(w, http.StatusBadRequest,
					"your own account cannot be part of a selection; change it from the security settings")
				return
			}
		}
	}
	res, err := s.admins.Bulk(r.Context(), in, s.clients)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	if res.Changed > 0 {
		s.log.Warn("resellers changed in bulk", "action", in.Action, "changed", res.Changed,
			"by", adminName(r), "ip", clientIP(r))
		s.reconcileNow()
	}
	writeJSON(w, http.StatusOK, res)
}

// handleResetAdminUsage starts a reseller's allowance again -- the owner
// taking another month's payment.
func (s *Server) handleResetAdminUsage(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := s.admins.ResetUsage(r.Context(), id); err != nil {
		fail(w, s.log, err)
		return
	}
	// Their customers were stopped by a computed fact, so they come back
	// as soon as the fact changes; the sweep is nudged rather than waited
	// for, because the operator who just took the payment is watching.
	s.reconcileNow()
	admin, err := s.admins.Get(r.Context(), id)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	writeJSON(w, http.StatusOK, admin)
}

// handleMoveAdmin puts a reseller, with their customers, under another admin
// or directly under the owner.
func (s *Server) handleMoveAdmin(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var in operators.MoveInput
	if !decode(w, r, &in) {
		return
	}
	if in.DryRun {
		changedNothing(w)
	}
	res, err := s.admins.Move(r.Context(), id, in)
	if err != nil {
		fail(w, s.log, err)
		return
	}
	if !in.DryRun {
		s.log.Warn("reseller moved", "reseller", id, "to", in.To, "customers", res.Customers,
			"unitsTaken", res.UnitsTaken, "unitsReturned", res.UnitsReturned,
			"carryUsage", in.CarryUsage, "by", adminName(r), "ip", clientIP(r))
		// At once: customers whose old admin was paused are back on now.
		s.reconcileNow()
	}
	writeJSON(w, http.StatusOK, res)
}

// reconcileNow asks the sweep to run rather than waiting for its next tick.
// A change an owner just made to an operator must show on the customers'
// tunnels now, not in a minute.
func (s *Server) reconcileNow() {
	s.tickNow()
	s.subHub.Broadcast()
}

// mayGrantPages refuses a list of pages from anyone but the owner. An admin
// manages their own resellers through these routes, and a reseller's pages
// -- sharing -- are the owner's to grant: an admin who could tick it for
// their reseller would be handing out a page they may not have themselves.
// Before a reseller could hold a page the list was simply not read for one;
// it is refused now rather than quietly dropped, so the form says why.
func (s *Server) mayGrantPages(w http.ResponseWriter, r *http.Request, in operators.AdminInput) bool {
	me := adminFrom(r.Context())
	if in.MenuIDs == nil || me == nil || me.Role == model.RoleOwner {
		return true
	}
	writeError(w, http.StatusForbidden, "only the owner grants pages")
	return false
}
