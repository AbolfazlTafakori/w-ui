// Package operators is the people who run the panel: the owner, the
// administrators and the resellers they sell it on to -- their accounts and
// their ceilings, signing in, and what is done to many of them at once.
//
// A reseller's customers are the customers' service's; what happens to them
// when a reseller is relabelled or deleted goes through internal/membership,
// in the same transaction, and deleting them through Customers.
package operators

import (
	"context"
	"fmt"
	"log/slog"
	"strings"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"github.com/abolfazl/w-ui/internal/capacity"
	"github.com/abolfazl/w-ui/internal/database"
	"github.com/abolfazl/w-ui/internal/database/model"
	"github.com/abolfazl/w-ui/internal/fault"
	"github.com/abolfazl/w-ui/internal/idset"
	"github.com/abolfazl/w-ui/internal/membership"
	"github.com/abolfazl/w-ui/internal/optional"
	"github.com/abolfazl/w-ui/internal/scope"
)

// Selling the panel on.
//
// An operator with more capacity than customers resells it. The people they
// resell to need somewhere to manage their own customers, and must not be
// handed the machine: no interfaces, no nodes, no routing, no settings, and
// no sight of anybody else's customers. That is what this file administers.
//
// The ceiling a reseller is held to -- how many customers, how much traffic
// between them, and until when -- lives on their row rather than in a table
// beside it, because there is no reseller without a login and a login with
// no ceiling is simply one that has none.

// Admins manages panel operators.
type Admins struct {
	db  *gorm.DB
	log *slog.Logger
}

// NewAdmins builds the operator service.
func NewAdmins(db *gorm.DB, log *slog.Logger) *Admins {
	return &Admins{db: db, log: log}
}

// AdminInput is a new operator, or the changes to one.
//
// The pointers are what makes a partial update possible: nil is "leave it",
// which is different from a zero that means "no limit". Create reads the
// same shape and treats nil as the default.
type AdminInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
	// Note is nil to leave the note as it is, "" to clear it. A change
	// that does not send one -- a script moving a reseller's users -- no
	// longer wipes it.
	Note *string `json:"note"`

	Role model.AdminRole `json:"role"`

	Enabled     *bool         `json:"enabled"`
	ClientLimit *int          `json:"clientLimit"`
	QuotaBytes  *uint64       `json:"quotaBytes"`
	ExpiresAt   optional.Time `json:"expiresAt"`

	// InterfaceIDs is which tunnels this reseller may sell. Nil leaves the
	// set alone on an update; an empty list is a deliberate "none", which
	// is a real thing to want -- a reseller kept on the panel with nothing
	// left to sell.
	InterfaceIDs []uint `json:"interfaceIds"`

	// DurationDays puts the term on hold until the reseller first signs in.
	// Above zero it wins over ExpiresAt, which is left empty until then.
	// Nil leaves it alone.
	DurationDays *int `json:"durationDays"`

	// GroupName is the owner's label for this reseller's customers -- what
	// the customer list is filtered by to answer "whose are these". Empty
	// on creation takes the default, reseller:<username>. Nil leaves it
	// alone.
	GroupName *string `json:"groupName"`

	// MenuIDs is the pages an admin may reach, set by the owner. Nil leaves
	// the grants alone on an update, and on creating an admin takes the
	// default of every page; a non-nil list, empty included, is used as
	// given. Only an admin has menu grants -- it is ignored for a reseller,
	// whose menu is fixed, and the owner, who reaches everything.
	MenuIDs []string `json:"menuIds"`

	// An admin's reach, the owner's to widen: every customer on the panel,
	// and every tunnel. Nil leaves each; ignored for any other role. The
	// admin form has always sent them, and they were refused as unknown.
	CanViewAllClients    *bool `json:"canViewAllClients"`
	CanViewAllInterfaces *bool `json:"canViewAllInterfaces"`

	// UserMode is how the operator's users are counted, the owner's to set:
	// "open" (seats held at once, given back when a customer ends) or
	// "consumable" (units spent on each customer made or extended, never
	// given back). Empty leaves it; a reseller under an admin is counted as
	// the admin is.
	UserMode string `json:"userMode"`

	// TokenLimit is how many API tokens an admin may issue, for themselves
	// and their resellers, the owner's to set. Zero or absent on a new admin
	// is none. A reseller has none of their own: their admin issues theirs.
	TokenLimit *int `json:"tokenLimit"`

	// The rules of their sales (saleRules): the longest term and the most
	// traffic one change to a customer may give, zero for no rule, and
	// whether new credentials for a customer are free. Nil leaves each.
	SaleMaxDays  *int    `json:"saleMaxDays"`
	SaleMaxBytes *uint64 `json:"saleMaxBytes"`
	RekeyFree    *bool   `json:"rekeyFree"`
}

// reachFor refuses an admin's reach widened by anyone but the owner: an
// admin cannot let themselves, or a reseller, see past their own tree.
func reachFor(ctx context.Context, role model.AdminRole, in AdminInput) error {
	clients := in.CanViewAllClients != nil && *in.CanViewAllClients
	tunnels := in.CanViewAllInterfaces != nil && *in.CanViewAllInterfaces
	if !clients && !tunnels || role == model.RoleAdmin && scopedTo(ctx) == nil {
		return nil
	}
	// The field asked for, so the form marks that switch and not the other.
	field := "canViewAllClients"
	if !clients {
		field = "canViewAllInterfaces"
	}
	if role != model.RoleAdmin {
		return fault.Field(field, "only an admin can be let see every customer or every server")
	}
	return fault.Field(field, "only the owner lets an admin see past their own customers and servers")
}

// MaxTermDays bounds a term on hold. Ten years is past any plan anybody
// sells, and low enough that the date it turns into is one a database of
// either kind stores without complaint.
const MaxTermDays = 3650

// Create adds an operator.
func (s *Admins) Create(ctx context.Context, in AdminInput) (*model.Admin, error) {
	username, err := s.checkUsername(ctx, 0, in.Username)
	if err != nil {
		return nil, err
	}
	if len(in.Password) < 8 {
		return nil, fault.Field("password", "a password of at least 8 characters")
	}
	if in.Role == "" {
		in.Role = model.RoleReseller
	}
	if !in.Role.Valid() {
		return nil, fault.Field("role", "%q is not a role this panel has", in.Role)
	}
	// One owner, set up when the panel was installed. A second would be a
	// second person who can remove the first.
	if in.Role == model.RoleOwner {
		return nil, fault.Field("role", "the panel has one owner and it cannot be handed over from here")
	}
	// An admin may create resellers only, under themselves, and may not hand
	// down a tunnel or an allowance larger than their own.
	parentAdmin := uint(0)
	if caller := scopedTo(ctx); caller != nil {
		if in.Role != model.RoleReseller {
			return nil, fault.Field("role", "an admin may create resellers only")
		}
		parentAdmin = caller.ID
		if err := s.checkHandDown(ctx, nil, in.InterfaceIDs, in.QuotaBytes); err != nil {
			return nil, err
		}
	}
	if err := s.checkInterfaces(ctx, 0, in.Role, in.InterfaceIDs); err != nil {
		return nil, err
	}

	// An admin's pages: the set the owner checked, or every page when none
	// was said. Settled before the row is written so a bad page is refused
	// before anything is created.
	var menus []string
	switch {
	case in.Role == model.RoleAdmin && in.MenuIDs == nil:
		menus = model.DefaultAdminMenus()
	case in.Role == model.RoleAdmin || in.Role == model.RoleReseller && in.MenuIDs != nil:
		// A reseller's one grantable page, sharing, only when it is asked for.
		clean, err := cleanMenus(in.Role, in.MenuIDs)
		if err != nil {
			return nil, err
		}
		menus = clean
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("service: hash password: %w", err)
	}

	admin := model.Admin{
		Username:      username,
		PasswordHash:  string(hash),
		Note:          strings.TrimSpace(deref(in.Note)),
		Role:          in.Role,
		ParentAdminID: parentAdmin,
		Locale:        "en",
		Enabled:       in.Enabled == nil || *in.Enabled,
		SessionEpoch:  1,
	}
	if err := reachFor(ctx, in.Role, in); err != nil {
		return nil, err
	}
	if in.Role == model.RoleAdmin {
		admin.CanViewAllClients = in.CanViewAllClients != nil && *in.CanViewAllClients
		admin.CanViewAllInterfaces = in.CanViewAllInterfaces != nil && *in.CanViewAllInterfaces
	}
	if in.Role.Capped() {
		if in.ClientLimit != nil {
			admin.ClientLimit = max(*in.ClientLimit, 0)
		}
		if in.QuotaBytes != nil {
			admin.QuotaBytes = *in.QuotaBytes
		}
		if in.ExpiresAt.Set {
			admin.ExpiresAt = in.ExpiresAt.Value
		}
		if in.DurationDays != nil {
			if *in.DurationDays < 0 || *in.DurationDays > MaxTermDays {
				return nil, fault.Field("durationDays", "a term of 1 to %d days", MaxTermDays)
			}
			if *in.DurationDays > 0 {
				admin.DurationDays = *in.DurationDays
				admin.ExpiresAt = nil
			}
		}
	}

	// A reseller an admin makes starts on the admin's own rules, unless
	// the admin asked for tighter ones.
	ruleIn := in
	if caller := scopedTo(ctx); caller != nil {
		if ruleIn.SaleMaxDays == nil {
			ruleIn.SaleMaxDays = &caller.SaleMaxDays
		}
		if ruleIn.SaleMaxBytes == nil {
			ruleIn.SaleMaxBytes = &caller.SaleMaxBytes
		}
	}
	rules, err := saleRules(ctx, in.Role, model.Admin{}, ruleIn)
	if err != nil {
		return nil, err
	}
	if rules != nil {
		admin.SaleMaxDays = rules["sale_max_days"].(int)
		admin.SaleMaxBytes = rules["sale_max_bytes"].(uint64)
		admin.RekeyFree = rules["rekey_free"].(bool)
	}

	wantGroup := ""
	// The hidden owner-label is a reseller mechanism: an admin's tree is
	// traced by admin_id, not by a group the owner hides from them.
	if in.Role == model.RoleReseller && in.GroupName != nil {
		wantGroup = strings.TrimSpace(*in.GroupName)
		if wantGroup != "" {
			if err := s.checkOwnerGroup(ctx, 0, wantGroup); err != nil {
				return nil, err
			}
		}
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		enabled := admin.Enabled
		if err := database.CreateKeepingSwitch(tx, &admin, enabled); err != nil {
			return fmt.Errorf("create operator: %w", err)
		}
		admin.Enabled = enabled
		if admin.Role == model.RoleReseller {
			var (
				name string
				err  error
			)
			if wantGroup != "" {
				name, err = ensureOwnerGroup(tx, wantGroup, admin.Username)
			} else {
				name, err = s.makeOwnerGroup(tx, &admin)
			}
			if err != nil {
				return err
			}
			if err := tx.Model(&admin).Update("group_name", name).Error; err != nil {
				return fmt.Errorf("record the operator's own group: %w", err)
			}
			admin.GroupName = name
		}
		if err := s.setInterfaces(tx, admin.ID, in.InterfaceIDs); err != nil {
			return err
		}
		// Their users, as an account: the owner's grant, or a hand-down from
		// the admin making them, which can never be more than the admin has
		// free. A reseller of an admin with a ceiling is always given one.
		if admin.Role == model.RoleAdmin && in.TokenLimit != nil && scopedTo(ctx) == nil {
			if err := setTokens(tx, scope.Of(ctx).AdminID, &admin, int64(*in.TokenLimit)); err != nil {
				return err
			}
		}
		if admin.Role.Capped() {
			limit := int64(0)
			if in.ClientLimit != nil {
				limit = int64(*in.ClientLimit)
			}
			if err := setUsers(tx, scope.Of(ctx).AdminID, &admin, limit, in.UserMode, scopedTo(ctx) == nil); err != nil {
				return err
			}
		}
		if admin.Role == model.RoleAdmin || len(menus) > 0 {
			return setMenus(tx, admin.ID, menus)
		}
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("service: %w", err)
	}

	admin.InterfaceIDs = idset.Unique(in.InterfaceIDs)
	admin.MenuIDs = menus
	s.log.Info("operator created", "username", admin.Username, "role", admin.Role)
	return &admin, nil
}

// makeOwnerGroup creates the label every customer this reseller makes is
// put in.
//
// It is the owner's group, not the reseller's: it is never shown to them,
// never listed among theirs, and cannot be renamed, deleted or taken off a
// customer from their side. What it buys the owner is the one question a
// shared panel always raises -- whose customer is this -- answered by a
// filter on the customer list rather than by asking.
func (s *Admins) makeOwnerGroup(tx *gorm.DB, admin *model.Admin) (string, error) {
	base := "reseller:" + admin.Username
	name := base
	for n := 2; ; n++ {
		var clash int64
		err := tx.Model(&model.Group{}).
			Where("owner_id = 0 AND LOWER(name) = LOWER(?)", name).
			Count(&clash).Error
		if err != nil {
			return "", fmt.Errorf("check the operator's own group: %w", err)
		}
		if clash == 0 {
			break
		}
		name = fmt.Sprintf("%s-%d", base, n)
		if n > 50 {
			return "", fmt.Errorf("could not find a free name for the operator's own group")
		}
	}

	// Owned by the owner (zero), which is what keeps it off the reseller's
	// groups page while the customers in it are theirs.
	g := model.Group{
		OwnerID: 0,
		Name:    name,
		Note:    "Customers of " + admin.Username,
	}
	if err := tx.Create(&g).Error; err != nil {
		return "", fmt.Errorf("create the operator's own group: %w", err)
	}
	return name, nil
}

// checkOwnerGroup refuses a label that would mislead or hide something.
//
// Two resellers under one label would make "whose customers are these" a
// question the list can no longer answer. And a label that is one of this
// reseller's own group names would be hidden from them along with the
// owner's -- the group they made would vanish from their own page.
func (s *Admins) checkOwnerGroup(ctx context.Context, self uint, name string) error {
	if len(name) > 64 {
		return fault.Field("groupName", "group names are limited to 64 characters")
	}
	db := s.db.WithContext(ctx)
	var clash int64
	if err := db.Model(&model.Admin{}).
		Where("id <> ? AND LOWER(group_name) = LOWER(?)", self, name).
		Count(&clash).Error; err != nil {
		return fmt.Errorf("service: check the label: %w", err)
	}
	if clash > 0 {
		return fault.Field("groupName", "another reseller's customers are already filed under %q", name)
	}
	if self != 0 {
		if err := db.Model(&model.Group{}).
			Where("owner_id = ? AND LOWER(name) = LOWER(?)", self, name).
			Count(&clash).Error; err != nil {
			return fmt.Errorf("service: check the label: %w", err)
		}
		if clash > 0 {
			return fault.Field("groupName", "%q is one of this reseller's own groups", name)
		}
	}
	return nil
}

// ensureOwnerGroup makes sure the owner has a group of that name, creating
// it when there is none, and returns the name as the group spells it. An
// existing one is used as it is -- the owner may file a reseller's
// customers beside customers of their own on purpose -- and in its own
// spelling, so "vip" typed against an existing "VIP" does not leave the
// customers under one name and the group under another.
func ensureOwnerGroup(tx *gorm.DB, name, username string) (string, error) {
	var existing []string
	if err := tx.Model(&model.Group{}).
		Where("owner_id = 0 AND LOWER(name) = LOWER(?)", name).
		Limit(1).Pluck("name", &existing).Error; err != nil {
		return "", fmt.Errorf("check the operator's own group: %w", err)
	}
	if len(existing) > 0 {
		return existing[0], nil
	}
	// A group can exist only as the customers filed under it, never having
	// been made on the groups page. Its spelling is theirs.
	if err := tx.Model(&model.ClientGroup{}).
		Where("LOWER(name) = LOWER(?)", name).
		Limit(1).Pluck("name", &existing).Error; err != nil {
		return "", fmt.Errorf("check the operator's own group: %w", err)
	}
	if len(existing) > 0 {
		name = existing[0]
	}
	g := model.Group{OwnerID: 0, Name: name, Note: "Customers of " + username}
	if err := tx.Create(&g).Error; err != nil {
		return "", fmt.Errorf("create the operator's own group: %w", err)
	}
	return name, nil
}

// dropOwnerGroupIfUnused removes the owner's group of that name once nothing
// is filed under it and no reseller is labelled with it. A label shared with
// the owner's own customers stays where it is.
func dropOwnerGroupIfUnused(tx *gorm.DB, name string, except uint) error {
	var members, labels int64
	if err := tx.Model(&model.ClientGroup{}).Where("name = ?", name).Count(&members).Error; err != nil {
		return fmt.Errorf("check the old label: %w", err)
	}
	if err := tx.Model(&model.Admin{}).
		Where("id <> ? AND group_name = ?", except, name).Count(&labels).Error; err != nil {
		return fmt.Errorf("check the old label: %w", err)
	}
	if members > 0 || labels > 0 {
		return nil
	}
	if err := tx.Where("owner_id = 0 AND name = ?", name).Delete(&model.Group{}).Error; err != nil {
		return fmt.Errorf("remove the old label: %w", err)
	}
	return nil
}

// Update changes an operator.
//
// Everything asked is checked first, in a fixed order, so a request with
// two mistakes is told the same one every time; then it is written in one
// transaction, with the users and tokens it moves.
func (s *Admins) Update(ctx context.Context, id uint, in AdminInput) (*model.Admin, error) {
	// For an admin this refuses anything but their own resellers -- their own
	// row among them, an admin being no reseller of theirs -- so an admin can
	// neither reach another operator nor raise their own ceiling here.
	adminPtr, err := s.ownedReseller(ctx, id)
	if err != nil {
		return nil, err
	}
	admin := *adminPtr

	// An admin may not promote a reseller out of being one.
	if caller := scopedTo(ctx); caller != nil {
		if in.Role != "" && in.Role != model.RoleReseller {
			return nil, fault.Field("role", "an admin cannot change a reseller's role")
		}
		if err := s.checkHandDown(ctx, &admin, in.InterfaceIDs, in.QuotaBytes); err != nil {
			return nil, err
		}
	}

	fields := map[string]any{}
	role, err := s.identityChange(ctx, admin, in, fields)
	if err != nil {
		return nil, err
	}
	if err := ceilingChange(admin, role, in, fields); err != nil {
		return nil, err
	}
	rules, err := saleRules(ctx, role, admin, in)
	if err != nil {
		return nil, err
	}
	for k, v := range rules {
		fields[k] = v
	}
	if err := reachFor(ctx, role, in); err != nil {
		return nil, err
	}
	if role == model.RoleAdmin {
		if in.CanViewAllClients != nil {
			fields["can_view_all_clients"] = *in.CanViewAllClients
		}
		if in.CanViewAllInterfaces != nil {
			fields["can_view_all_interfaces"] = *in.CanViewAllInterfaces
		}
	}
	newGroup, err := s.labelChange(ctx, admin, role, in)
	if err != nil {
		return nil, err
	}
	if err := s.checkInterfaces(ctx, admin.ID, role, in.InterfaceIDs); err != nil {
		return nil, err
	}
	menus, setMenusToo, err := pagesChange(admin, in)
	if err != nil {
		return nil, err
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return s.writeUpdate(ctx, tx, admin, role, in, fields, newGroup, menus, setMenusToo)
	})
	if err != nil {
		return nil, fmt.Errorf("service: %w", err)
	}

	s.log.Info("operator changed", "username", admin.Username, "fields", len(fields))
	return s.Get(ctx, admin.ID)
}

// identityChange checks and notes who the operator is: their name, note,
// role, password and whether they are on. It gives back the role they will
// have.
func (s *Admins) identityChange(ctx context.Context, admin model.Admin, in AdminInput, fields map[string]any) (model.AdminRole, error) {
	if strings.TrimSpace(in.Username) != "" && !strings.EqualFold(in.Username, admin.Username) {
		username, err := s.checkUsername(ctx, admin.ID, in.Username)
		if err != nil {
			return "", err
		}
		fields["username"] = username
	}
	if in.Note != nil && strings.TrimSpace(*in.Note) != admin.Note {
		fields["note"] = strings.TrimSpace(*in.Note)
	}

	role := admin.Role
	if in.Role != "" && in.Role != admin.Role {
		if !in.Role.Valid() {
			return "", fault.Field("role", "%q is not a role this panel has", in.Role)
		}
		if admin.Role == model.RoleOwner {
			return "", fault.Field("role", "the owner's role cannot be changed")
		}
		if in.Role == model.RoleOwner {
			return "", fault.Field("role", "the panel has one owner and it cannot be handed over from here")
		}
		role = in.Role
		fields["role"] = role
	}
	if admin.Role == model.RoleOwner && in.Enabled != nil && !*in.Enabled {
		return "", fault.Field("enabled", "the owner cannot be switched off")
	}

	// A password change ends whatever sessions this operator has open. That
	// is the point of changing it from here: an owner shutting a reseller
	// out should not have to wait for a token to expire.
	if in.Password != "" {
		if len(in.Password) < 8 {
			return "", fault.Field("password", "a password of at least 8 characters")
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
		if err != nil {
			return "", fmt.Errorf("service: hash password: %w", err)
		}
		fields["password_hash"] = string(hash)
		fields["session_epoch"] = admin.SessionEpoch + 1
	}

	if in.Enabled != nil && *in.Enabled != admin.Enabled {
		fields["enabled"] = *in.Enabled
		// Switched off means out, not "out once the token expires". Their
		// customers stop either way -- that is computed, not stored -- but
		// leaving the operator signed in to watch it happen is not what an
		// owner who clicked this meant.
		if !*in.Enabled {
			fields["session_epoch"] = admin.SessionEpoch + 1
		}
	}
	return role, nil
}

// ceilingChange checks and notes an operator's ceilings: their users,
// traffic and term. They mean something for an admin and a reseller alike
// (Capped). An operator who stops being capped has them cleared rather than
// left as numbers nothing reads -- which no role a change may give does
// today, the owner's being refused -- so that branch waits for a role that
// will.
func ceilingChange(admin model.Admin, role model.AdminRole, in AdminInput, fields map[string]any) error {
	switch {
	case role.Capped():
		if in.ClientLimit != nil {
			fields["client_limit"] = max(*in.ClientLimit, 0)
		}
		if in.QuotaBytes != nil {
			fields["quota_bytes"] = *in.QuotaBytes
		}
		if in.ExpiresAt.Set {
			fields["expires_at"] = in.ExpiresAt.Value
			if in.ExpiresAt.Value != nil {
				fields["duration_days"] = 0
			}
		}
		if in.DurationDays != nil {
			d := *in.DurationDays
			if d < 0 || d > MaxTermDays {
				return fault.Field("durationDays", "a term of 1 to %d days", MaxTermDays)
			}
			fields["duration_days"] = d
			if d > 0 {
				fields["expires_at"] = nil
			}
		}
	case admin.Role.Capped():
		fields["client_limit"] = 0
		fields["quota_bytes"] = uint64(0)
		fields["expires_at"] = nil
		fields["duration_days"] = 0
	}
	return nil
}

// labelChange checks the label a reseller's customers are filed under, and
// gives back the new one when it changes, "" when it does not. It is a
// reseller mechanism: an admin's tree is traced by admin_id, not a label.
func (s *Admins) labelChange(ctx context.Context, admin model.Admin, role model.AdminRole, in AdminInput) (string, error) {
	if role != model.RoleReseller || admin.Role != model.RoleReseller || in.GroupName == nil {
		return "", nil
	}
	want := strings.TrimSpace(*in.GroupName)
	if want == "" {
		return "", fault.Field("groupName", "a reseller's customers have to be filed under something")
	}
	if want == admin.GroupName {
		return "", nil
	}
	if err := s.checkOwnerGroup(ctx, admin.ID, want); err != nil {
		return "", err
	}
	return want, nil
}

// pagesChange checks the pages an operator may reach. They change only when
// the owner sends a list; nil leaves them. An empty list is the owner
// unchecking every page, which is a real thing to want.
func pagesChange(admin model.Admin, in AdminInput) (menus []string, set bool, err error) {
	if (admin.Role != model.RoleAdmin && admin.Role != model.RoleReseller) || in.MenuIDs == nil {
		return nil, false, nil
	}
	clean, err := cleanMenus(admin.Role, in.MenuIDs)
	if err != nil {
		return nil, false, err
	}
	return clean, true, nil
}

// writeUpdate writes a checked change, inside its transaction: the tokens
// and users it moves, the label it refiles under, the row, the tunnels and
// the pages.
func (s *Admins) writeUpdate(ctx context.Context, tx *gorm.DB, admin model.Admin, role model.AdminRole, in AdminInput,
	fields map[string]any, newGroup string, menus []string, setMenusToo bool) error {
	if in.TokenLimit != nil {
		if scopedTo(ctx) != nil {
			return fault.Field("tokenLimit", "only the owner sets how many tokens an admin has")
		}
		if err := setTokens(tx, scope.Of(ctx).AdminID, &admin, int64(*in.TokenLimit)); err != nil {
			return err
		}
	}
	// Their users moved to the new figure, or counted the new way, in
	// this same transaction (setUsers). Only the owner switches a mode.
	if role.Capped() && (in.ClientLimit != nil || (in.UserMode != "" && scopedTo(ctx) == nil)) {
		limit := int64(admin.ClientLimit)
		if acc, err := capacity.Account(tx, admin.ID, model.CapacityUsers); err != nil {
			return err
		} else if acc != nil {
			limit = acc.Granted
		}
		if in.ClientLimit != nil {
			limit = int64(*in.ClientLimit)
		}
		mode := in.UserMode
		if scopedTo(ctx) != nil {
			mode = ""
		}
		if err := setUsers(tx, scope.Of(ctx).AdminID, &admin, limit, mode, scopedTo(ctx) == nil); err != nil {
			return err
		}
	}
	if newGroup != "" {
		canonical, err := ensureOwnerGroup(tx, newGroup, admin.Username)
		if err != nil {
			return err
		}
		newGroup = canonical
		if admin.GroupName != "" {
			if err := membership.Refile(tx, admin.ID, admin.GroupName, newGroup); err != nil {
				return err
			}
		}
		fields["group_name"] = newGroup
	}
	if len(fields) > 0 {
		if err := tx.Model(&model.Admin{}).Where("id = ?", admin.ID).Updates(fields).Error; err != nil {
			return fmt.Errorf("update operator: %w", err)
		}
	}
	if newGroup != "" && admin.GroupName != "" {
		if err := dropOwnerGroupIfUnused(tx, admin.GroupName, admin.ID); err != nil {
			return err
		}
	}
	if in.InterfaceIDs != nil {
		if err := s.setInterfaces(tx, admin.ID, in.InterfaceIDs); err != nil {
			return err
		}
	}
	if setMenusToo {
		return setMenus(tx, admin.ID, menus)
	}
	return nil
}

// DeleteMode says what becomes of a departing operator's customers.
type DeleteMode string

const (
	// DeleteKeepClients hands them to the owner. The plans stay live and
	// the configurations people are holding keep working; only who
	// administers them changes.
	DeleteKeepClients DeleteMode = "keep"

	// DeleteWithClients removes them. What the reseller sold stops.
	DeleteWithClients DeleteMode = "delete"
)

// Delete removes an operator.
//
// There is no default for what happens to their customers, and this refuses
// rather than choosing: one answer quietly stops people paying for a
// service and the other quietly leaves an owner administering customers
// they did not know they had. The caller says which.
// Customers is what deleting an operator asks of the customers' service:
// their customers removed the way any customer is -- addresses back to
// their pools, the tunnels told -- rather than by a DELETE.
type Customers interface {
	DeleteCustomers(ctx context.Context, ids []uint) error
}

func (s *Admins) Delete(ctx context.Context, id uint, mode DeleteMode, clients Customers) error {
	adminPtr, err := s.ownedReseller(ctx, id)
	if err != nil {
		return err
	}
	admin := *adminPtr
	if admin.Role == model.RoleOwner {
		return fmt.Errorf("%w: the panel's owner cannot be deleted", fault.ErrInvalid)
	}

	var held int64
	err = s.db.WithContext(ctx).Model(&model.Client{}).
		Where("owner_id = ?", admin.ID).Count(&held).Error
	if err != nil {
		return fmt.Errorf("service: count the operator's customers: %w", err)
	}
	if held > 0 && mode != DeleteKeepClients && mode != DeleteWithClients {
		return fault.Field("clients",
			"%s has %d customers: say whether to keep them under your own account or delete them with the operator",
			admin.Username, held)
	}

	if held > 0 && mode == DeleteWithClients {
		// Through the customer service rather than a DELETE, so addresses
		// go back to their pools and the tunnels are told.
		var ids []uint
		if err := s.db.WithContext(ctx).Model(&model.Client{}).
			Where("owner_id = ?", admin.ID).Pluck("id", &ids).Error; err != nil {
			return fmt.Errorf("service: list the operator's customers: %w", err)
		}
		if err := clients.DeleteCustomers(ctx, ids); err != nil {
			return err
		}
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Anything left is kept, and the owner administers it; the
		// operator's own groups go, and their customers leave the label.
		if err := membership.HandOver(tx, admin.ID, admin.GroupName); err != nil {
			return err
		}
		if admin.GroupName != "" {
			if err := dropOwnerGroupIfUnused(tx, admin.GroupName, admin.ID); err != nil {
				return err
			}
		}
		if err := tx.Where("admin_id = ?", admin.ID).Delete(&model.AdminInterface{}).Error; err != nil {
			return fmt.Errorf("clear the operator's tunnels: %w", err)
		}
		// A node bought for one reseller goes back to the pool rather than
		// being deleted: the machine is still there and still costs money.
		if err := tx.Model(&model.Node{}).Where("owner_id = ?", admin.ID).
			Update("owner_id", 0).Error; err != nil {
			return fmt.Errorf("release the operator's nodes: %w", err)
		}
		if err := releaseUsers(tx, scope.Of(ctx).AdminID, &admin); err != nil {
			return err
		}
		if err := DropTokensOf(tx, admin.ID); err != nil {
			return fmt.Errorf("revoke the operator's tokens: %w", err)
		}
		if err := tx.Delete(&model.Admin{}, admin.ID).Error; err != nil {
			return fmt.Errorf("delete operator: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("service: %w", err)
	}

	s.log.Warn("operator deleted", "username", admin.Username, "customers", held, "mode", mode)
	return nil
}

// Get returns one operator with their tunnels and customer count filled in.
func (s *Admins) Get(ctx context.Context, id uint) (*model.Admin, error) {
	admin, err := s.ownedReseller(ctx, id)
	if err != nil {
		return nil, err
	}
	if err := s.fill(ctx, []*model.Admin{admin}); err != nil {
		return nil, err
	}
	return admin, nil
}

// List returns every operator, the owner first and the rest by name.
func (s *Admins) List(ctx context.Context) ([]model.Admin, error) {
	q := s.db.WithContext(ctx)
	// An admin sees only the resellers they created -- never another admin,
	// never the owner, so the admins page itself is empty of anyone but their
	// own resellers however they reach it.
	if caller := scopedTo(ctx); caller != nil {
		q = q.Where("role = ? AND parent_admin_id = ?", model.RoleReseller, caller.ID)
	}
	var admins []model.Admin
	err := q.
		Order("CASE role WHEN 'owner' THEN 0 WHEN 'admin' THEN 1 ELSE 2 END, username ASC").
		Find(&admins).Error
	if err != nil {
		return nil, fmt.Errorf("service: list operators: %w", err)
	}
	ptrs := make([]*model.Admin, len(admins))
	for i := range admins {
		ptrs[i] = &admins[i]
	}
	if err := s.fill(ctx, ptrs); err != nil {
		return nil, err
	}
	return admins, nil
}

// fill adds what is not on the row: the tunnels each may sell, and how many
// customers they hold. Two queries for the whole list rather than two per
// operator.
func (s *Admins) fill(ctx context.Context, admins []*model.Admin) error {
	if len(admins) == 0 {
		return nil
	}
	ids := make([]uint, len(admins))
	byID := make(map[uint]*model.Admin, len(admins))
	for i, a := range admins {
		ids[i] = a.ID
		byID[a.ID] = a
		a.InterfaceIDs = []uint{}
	}

	var links []model.AdminInterface
	if err := s.db.WithContext(ctx).Where("admin_id IN ?", ids).Find(&links).Error; err != nil {
		return fmt.Errorf("service: load operator tunnels: %w", err)
	}
	for _, l := range links {
		if a := byID[l.AdminID]; a != nil {
			a.InterfaceIDs = append(a.InterfaceIDs, l.InterfaceID)
		}
	}

	// An admin's granted pages, in menu order, for the form that edits them.
	var grants []model.AdminMenuPermission
	if err := s.db.WithContext(ctx).Where("admin_id IN ?", ids).Find(&grants).Error; err != nil {
		return fmt.Errorf("service: load operator pages: %w", err)
	}
	has := map[uint]map[string]bool{}
	for _, g := range grants {
		if has[g.AdminID] == nil {
			has[g.AdminID] = map[string]bool{}
		}
		has[g.AdminID][g.Menu] = true
	}
	for _, a := range admins {
		switch {
		case a.Role == model.RoleAdmin:
			a.MenuIDs = []string{}
		case a.Role == model.RoleReseller && len(has[a.ID]) > 0:
			// A reseller granted sharing. One granted nothing keeps the
			// answer they always had, with no list at all.
			a.MenuIDs = []string{}
		default:
			continue
		}
		for _, m := range model.GrantableMenus() {
			if has[a.ID][m] {
				a.MenuIDs = append(a.MenuIDs, m)
			}
		}
	}

	type row struct {
		OwnerID uint
		N       int64
		Users   int64
	}
	var counts []row
	err := s.db.WithContext(ctx).Model(&model.Client{}).
		Select("owner_id, COUNT(*) AS n, COALESCE(SUM(device_limit), 0) AS users").
		Where("owner_id IN ?", ids).
		Group("owner_id").Scan(&counts).Error
	if err != nil {
		return fmt.Errorf("service: count operators' customers: %w", err)
	}
	for _, c := range counts {
		if a := byID[c.OwnerID]; a != nil {
			a.Clients = c.N
			a.Users = c.Users
		}
	}

	// Each one's capacity, in one read of the accounts for the lot.
	var accounts []model.CapacityAccount
	if err := s.db.WithContext(ctx).Where("admin_id IN ?", ids).Find(&accounts).Error; err != nil {
		return fmt.Errorf("service: load operators' capacity: %w", err)
	}
	for _, a := range admins {
		if a.Role != model.RoleOwner {
			a.Capacity = &model.OperatorCapacity{}
		}
	}
	for _, acc := range accounts {
		a := byID[acc.AdminID]
		if a == nil || a.Capacity == nil {
			continue
		}
		switch acc.Kind {
		case model.CapacityUsers:
			a.Capacity.UserMode = acc.Mode
			a.Capacity.UsersGiven, a.Capacity.UsersUsed, a.Capacity.UsersHanded = acc.Granted, acc.Used, acc.Handed
		case model.CapacityTokens:
			a.Capacity.TokensGiven, a.Capacity.TokensUsed = acc.Granted, acc.Used
		}
	}
	return nil
}

// CheckUsername is the same test, for an operator renaming themselves.
func (s *Admins) CheckUsername(ctx context.Context, self uint, name string) (string, error) {
	return s.checkUsername(ctx, self, name)
}

// checkUsername validates a name and refuses one already taken.
func (s *Admins) checkUsername(ctx context.Context, self uint, name string) (string, error) {
	name = strings.TrimSpace(name)
	if len(name) < 3 {
		return "", fault.Field("username", "a username of at least 3 characters")
	}
	if len(name) > 64 {
		return "", fault.Field("username", "that username is too long")
	}
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9',
			r == '_', r == '-', r == '.':
		default:
			return "", fault.Field("username",
				"a username uses letters, digits, and - _ . only")
		}
	}
	// Case-insensitively: two operators whose names differ only in
	// capitalisation are two nobody can tell apart on a list, and sign-in
	// would be a guess at which one they meant.
	var clash int64
	err := s.db.WithContext(ctx).Model(&model.Admin{}).
		Where("LOWER(username) = LOWER(?) AND id <> ?", name, self).
		Count(&clash).Error
	if err != nil {
		return "", fmt.Errorf("service: check username: %w", err)
	}
	if clash > 0 {
		return "", fault.Field("username", "%q is taken", name)
	}
	return name, nil
}

// checkInterfaces refuses tunnels that do not exist.
func (s *Admins) checkInterfaces(ctx context.Context, adminID uint, role model.AdminRole, ids []uint) error {
	if !role.Capped() || len(ids) == 0 {
		return nil
	}
	ids = idset.Unique(ids)
	var found int64
	if err := s.db.WithContext(ctx).Model(&model.Interface{}).
		Where("id IN ?", ids).Count(&found).Error; err != nil {
		return fmt.Errorf("service: check tunnels: %w", err)
	}
	if int(found) != len(ids) {
		return fault.Field("interfaceIds", "one of those servers no longer exists")
	}

	// A machine reserved for one reseller carries nobody else. Allowing a
	// tunnel on it to a second would put that reseller's customers on
	// hardware somebody else is paying for.
	var taken int64
	err := s.db.WithContext(ctx).Model(&model.Interface{}).
		Where("id IN ? AND node_id IN (SELECT id FROM nodes WHERE owner_id <> 0 AND owner_id <> ?)",
			ids, adminID).
		Count(&taken).Error
	if err != nil {
		return fmt.Errorf("service: check reserved machines: %w", err)
	}
	if taken > 0 {
		return fault.Field("interfaceIds",
			"one of those servers is on a machine reserved for another operator")
	}
	return nil
}

// setInterfaces replaces which tunnels an operator may sell.
func (s *Admins) setInterfaces(tx *gorm.DB, adminID uint, ids []uint) error {
	if err := tx.Where("admin_id = ?", adminID).Delete(&model.AdminInterface{}).Error; err != nil {
		return fmt.Errorf("clear the operator's tunnels: %w", err)
	}
	ids = idset.Unique(ids)
	if len(ids) == 0 {
		return nil
	}
	rows := make([]model.AdminInterface, 0, len(ids))
	for _, id := range ids {
		rows = append(rows, model.AdminInterface{AdminID: adminID, InterfaceID: id})
	}
	if err := tx.Create(&rows).Error; err != nil {
		return fmt.Errorf("record the operator's tunnels: %w", err)
	}
	return nil
}

// AllowedInterfaces is the set of tunnels an operator may put a customer on,
// or nil when they are not held to a set.
func (s *Admins) AllowedInterfaces(ctx context.Context, admin *model.Admin) (map[uint]bool, error) {
	if admin == nil || !admin.Role.Capped() {
		return nil, nil
	}
	// An admin the owner has let sell every tunnel is held to no set, the
	// same as the owner: nil, not the assigned rows.
	if admin.Role == model.RoleAdmin && admin.CanViewAllInterfaces {
		return nil, nil
	}
	var ids []uint
	err := s.db.WithContext(ctx).Model(&model.AdminInterface{}).
		Where("admin_id = ?", admin.ID).Pluck("interface_id", &ids).Error
	if err != nil {
		return nil, fmt.Errorf("service: load the operator's tunnels: %w", err)
	}
	// Non-nil even when empty: an empty set means none allowed, and a nil
	// one means no restriction. The difference decides whether a reseller
	// with no tunnels can sell every tunnel.
	out := make(map[uint]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out, nil
}

// ResellerIDs is the ids of the resellers an admin created, for narrowing a
// request to the admin's whole tree. Empty for anyone but an admin.
//
// Read per request rather than denormalised onto the admin: the set changes
// as the admin makes and removes resellers, and it is a single indexed read
// on parent_admin_id, the kind the sign-in path already does for interfaces.
func (s *Admins) ResellerIDs(ctx context.Context, adminID uint) ([]uint, error) {
	if adminID == 0 {
		return nil, nil
	}
	var ids []uint
	err := s.db.WithContext(ctx).Model(&model.Admin{}).
		Where("parent_admin_id = ? AND role = ?", adminID, model.RoleReseller).
		Pluck("id", &ids).Error
	if err != nil {
		return nil, fmt.Errorf("service: load an admin's resellers: %w", err)
	}
	return ids, nil
}

// ResetUsage puts one reseller's counter back to zero -- the owner topping
// them up for another month. Their customers' own counters are left alone:
// each customer's plan is theirs, and a reseller renewing their allowance with
// the owner does not renew every plan they sold.
func (s *Admins) ResetUsage(ctx context.Context, id uint) error {
	if _, err := s.ownedReseller(ctx, id); err != nil {
		return err
	}
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&model.Admin{}).Where("id = ?", id).
			Update("used_bytes", 0).Error; err != nil {
			return fmt.Errorf("reset operator usage: %w", err)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("service: %w", err)
	}
	s.log.Info("operator allowance reset", "admin", id)
	return nil
}

// deref is a string field's value, "" when it was not sent.
func deref(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}
