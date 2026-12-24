package operators

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/abolfazl/w-ui/internal/capacity"
	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/fault"
	"github.com/abolfazl/w-ui/internal/membership"
	"github.com/abolfazl/w-ui/internal/scope"
)

// Moving a reseller, with every customer they hold, under another admin or
// back to being directly the owner's.
//
// Who may: the owner alone. An admin moving a reseller would be giving away,
// or taking, another admin's business.
//
// What does not change: the reseller's sign-in, customers, groups, servers,
// ceilings and term, and everything the customers hold -- links,
// credentials, configurations, plans. The customers stay the reseller's; only
// the admin at the top of their chain changes. So nobody is cut off by a
// move, and one that would cut them off -- to a paused admin -- is refused.
//
// Users: what the reseller was given is handed down by the new admin, who
// must have that many free, and goes back to the old one: all of it when
// counted as seats at once, and only what was not yet spent when consumable,
// since a spent unit never comes back. A reseller is counted the way their
// admin is, so one counted differently is switched, as switchMode does.
//
// Traffic: use is counted to the admin above a customer at the moment it is
// used, so from the move on it is the new admin's. CarryUsage counts what
// the reseller has used so far to the new admin as well. The old admin keeps
// what was counted to them, as they do when a customer is handed on.

// MoveInput is where a reseller goes.
type MoveInput struct {
	// To is the admin to move them under; zero is the owner.
	To uint `json:"to"`
	// CarryUsage counts the reseller's traffic so far to the new admin.
	CarryUsage bool `json:"carryUsage"`
	// DryRun says what would happen, and does nothing.
	DryRun bool `json:"dryRun"`
}

// MoveResult is what a move did, or would do.
type MoveResult struct {
	// Customers is how many went with the reseller.
	Customers int64 `json:"customers"`
	// UnitsTaken is the users taken from the new admin, and UnitsReturned
	// those given back to the old one.
	UnitsTaken    int64 `json:"unitsTaken"`
	UnitsReturned int64 `json:"unitsReturned"`
	// CarriedBytes is the past traffic counted to the new admin.
	CarriedBytes uint64 `json:"carriedBytes"`
	// UserMode is the way the reseller's users are counted from now on, when
	// the move changes it, and empty when it does not.
	UserMode string `json:"userMode,omitempty"`
	// ServersOutside is how many of the reseller's servers the new admin does
	// not have. The reseller keeps them.
	ServersOutside int64 `json:"serversOutside"`
}

// errMoveDryRun rolls a preview's transaction back.
var errMoveDryRun = errors.New("dry run")

// Move puts a reseller under another admin, or under the owner. All of it
// happens or none does.
func (s *Admins) Move(ctx context.Context, id uint, in MoveInput) (*MoveResult, error) {
	if c := CallerOf(ctx); c != nil && !c.Role.ManagesAdmins() {
		return nil, fmt.Errorf("%w: only the panel's owner moves a reseller to another admin", fault.ErrInvalid)
	}
	var (
		out     *MoveResult
		who, to string
	)
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := membership.HoldForMove(tx, id); err != nil {
			return err
		}
		target, err := movable(tx, id, in.To)
		if err != nil {
			return err
		}
		receiver, err := moveReceiver(tx, target, in)
		if err != nil {
			return err
		}
		who, to = target.Username, "the owner"
		if receiver != nil {
			to = receiver.Username
		}
		if out, err = moveUnder(tx, scope.Of(ctx).Actor, target, receiver, in.CarryUsage); err != nil {
			return err
		}
		if in.DryRun {
			return errMoveDryRun
		}
		return nil
	})
	if errors.Is(err, errMoveDryRun) {
		return out, nil
	}
	if err != nil {
		if errors.Is(err, fault.ErrInvalid) || errors.Is(err, fault.ErrNotFound) {
			return nil, err
		}
		return nil, fmt.Errorf("service: move the reseller: %w", err)
	}
	s.log.Info("reseller moved", "username", who, "to", to, "customers", out.Customers,
		"unitsTaken", out.UnitsTaken, "unitsReturned", out.UnitsReturned, "carriedBytes", out.CarriedBytes)
	return out, nil
}

// movable reads the reseller to move, refusing any other operator and a move
// to where they already are.
func movable(tx *gorm.DB, id, to uint) (*model.Admin, error) {
	var a model.Admin
	if err := tx.First(&a, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("%w: no operator %d", fault.ErrNotFound, id)
		}
		return nil, err
	}
	if a.Role != model.RoleReseller {
		return nil, fmt.Errorf("%w: only a reseller is moved under an admin", fault.ErrInvalid)
	}
	if a.ParentAdminID == to {
		return nil, fault.Field("to", "the reseller is already there")
	}
	return &a, nil
}

// moveReceiver reads the admin receiving the reseller, nil for the owner. A
// paused one is refused, and so is one the traffic carried over would pause:
// every customer of the reseller would go off with them.
func moveReceiver(tx *gorm.DB, target *model.Admin, in MoveInput) (*model.Admin, error) {
	if in.To == 0 {
		return nil, nil
	}
	var a model.Admin
	if err := tx.First(&a, in.To).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fault.Field("to", "that admin no longer exists")
		}
		return nil, err
	}
	if a.Role != model.RoleAdmin {
		return nil, fault.Field("to", "a reseller goes under an admin, or back to you")
	}
	if a.Suspended(time.Now().UTC()) {
		return nil, fault.Field("to", "that admin is paused, and every customer of %s would go off with them", target.Username)
	}
	if in.CarryUsage && a.QuotaBytes > 0 && target.UsedBytes >= a.QuotaBytes-a.UsedBytes {
		return nil, fault.Field("carryUsage", "counting the past usage would use up the traffic of %s and pause them", a.Username)
	}
	return &a, nil
}

// moveUnder writes the move, inside its transaction.
func moveUnder(tx *gorm.DB, actor uint, target, receiver *model.Admin, carry bool) (*MoveResult, error) {
	from, to := target.ParentAdminID, uint(0)
	if receiver != nil {
		to = receiver.ID
	}
	// First, and only from where they were read to be: of two moves at once
	// the second finds them gone and does nothing.
	res := tx.Model(&model.Admin{}).Where("id = ? AND parent_admin_id = ?", target.ID, from).
		Update("parent_admin_id", to)
	if res.Error != nil {
		return nil, fmt.Errorf("record the reseller's admin: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, fmt.Errorf("%w: the reseller was moved by someone else just now; try again", fault.ErrInvalid)
	}

	out := &MoveResult{}
	var err error
	if out.Customers, err = membership.StampAdmin(tx, target.ID, to); err != nil {
		return nil, err
	}
	if err := moveUsers(tx, actor, target, receiver, out); err != nil {
		return nil, err
	}
	if receiver == nil {
		return out, nil
	}
	if carry && target.UsedBytes > 0 {
		if err := tx.Model(&model.Admin{}).Where("id = ?", to).
			UpdateColumn("used_bytes", gorm.Expr("used_bytes + ?", target.UsedBytes)).Error; err != nil {
			return nil, fmt.Errorf("count the reseller's past traffic: %w", err)
		}
		out.CarriedBytes = target.UsedBytes
	}
	if !receiver.CanViewAllInterfaces {
		if err := tx.Model(&model.AdminInterface{}).
			Where("admin_id = ? AND interface_id NOT IN (SELECT interface_id FROM admin_interfaces WHERE admin_id = ?)", target.ID, to).
			Count(&out.ServersOutside).Error; err != nil {
			return nil, fmt.Errorf("compare the servers: %w", err)
		}
	}
	return out, nil
}

// moveUsers gives the reseller's users back to the admin they leave and
// takes them from the one they join.
func moveUsers(tx *gorm.DB, actor uint, target, receiver *model.Admin, out *MoveResult) error {
	acc, err := capacity.Account(tx, target.ID, model.CapacityUsers)
	if err != nil {
		return err
	}
	if acc != nil && target.ParentAdminID != 0 {
		old, err := capacity.Account(tx, target.ParentAdminID, model.CapacityUsers)
		if err != nil {
			return err
		}
		if old != nil {
			back := acc.Granted
			if acc.Mode == model.CapacityConsumable {
				back = max(capacity.Free(acc), 0)
			}
			// Never more than they are recorded as having handed down: a
			// reseller given users before their admin had a ceiling was not
			// given them out of it.
			back = min(back, old.Handed)
			if err := capacity.Withdraw(tx, old, back, capacity.Entry{Reason: model.CapacityHandBack, ActorID: actor}); err != nil {
				return err
			}
			out.UnitsReturned = back
		}
	}
	if receiver == nil {
		return nil
	}
	parent, err := capacity.Account(tx, receiver.ID, model.CapacityUsers)
	if err != nil || parent == nil {
		return err
	}
	if acc == nil {
		return fault.Field("to", "that admin has a user ceiling and %s has none; give the reseller a number of users first",
			target.Username)
	}
	if acc.Mode != parent.Mode {
		if err := switchMode(tx, acc, parent.Mode, capacity.Entry{ActorID: actor}); err != nil {
			return err
		}
		out.UserMode = parent.Mode
	}
	err = capacity.Adopt(tx, parent, acc.Granted, capacity.Entry{ActorID: actor})
	if errors.Is(err, capacity.ErrFull) {
		return fault.Field("to", "that admin has %d users free, and %s was given %d",
			max(capacity.Free(parent), 0), target.Username, acc.Granted)
	}
	out.UnitsTaken = acc.Granted
	return err
}
