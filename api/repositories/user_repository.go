package repositories

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type UserPermissionOverride struct {
	UserID   int64  `db:"user_id"`
	PermName string `db:"perm_name"`
	Granted  bool   `db:"granted"`
}

type AdminHotelLink struct {
	AdminID int64 `db:"admin_id"`
	HotelID int64 `db:"hotel_id"`
}

type HotelOption struct {
	ID   int64  `json:"id" db:"id"`
	Name string `json:"name" db:"name"`
	City string `json:"city" db:"city"`
}

type UserRepository interface {
	ListAllUsers(ctx context.Context) ([]models.User, error)
	FindUserByID(ctx context.Context, id int64) (*models.User, error)
	FindUserByRoleAndID(ctx context.Context, roleIDs []int64, id int64) (*models.User, error)
	ListHoteliers(ctx context.Context, roleID int64, restricted bool, allowedIDs []int64) ([]models.User, error)
	CountHotelsByHotelier(ctx context.Context, restricted bool, allowedHotelIDs []int64) (map[int64]int64, error)
	CountSuperAdminUsers(ctx context.Context) (int64, error)
	EmailExistsExcept(ctx context.Context, email string, exceptID int64) (bool, error)
	InsertUser(ctx context.Context, name, email, hashed string, roleID int64, scope string) (int64, error)
	CreateHotelier(ctx context.Context, u *models.User, createdBy *int64) (bool, error)
	UpdateUserProfile(ctx context.Context, user *models.User, vals map[string]any) (bool, error)
	UpdateUserAccount(ctx context.Context, id int64, name, email string, hashed *string, roleID int64, scope string) error
	DeleteUserModel(ctx context.Context, u *models.User) error
	ClearUserOverrides(ctx context.Context, userID int64) error
	SyncUserPermissions(ctx context.Context, userID int64, enabledNames []string) error
	SyncAdminHotels(ctx context.Context, adminID int64, scope string, hotelIDs []int64) error
	ListAllUserPermissionOverrides(ctx context.Context) ([]UserPermissionOverride, error)
	ListAllAdminHotelLinks(ctx context.Context) ([]AdminHotelLink, error)
	ListHotelOptions(ctx context.Context) ([]HotelOption, error)
}

type PostgresUserRepo struct{}

func (PostgresUserRepo) ListAllUsers(ctx context.Context) ([]models.User, error) {
	return model.Query[models.User]().OrderBy("id").Get(ctx)
}

func (PostgresUserRepo) FindUserByID(ctx context.Context, id int64) (*models.User, error) {
	u, err := model.Query[models.User]().Find(ctx, id)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return &u, err
}

func (PostgresUserRepo) FindUserByRoleAndID(ctx context.Context, roleIDs []int64, id int64) (*models.User, error) {
	u, err := model.Query[models.User]().WhereIn("role_id", roleIDs).Find(ctx, id)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return &u, err
}

func (PostgresUserRepo) ListHoteliers(ctx context.Context, roleID int64, restricted bool, allowedIDs []int64) ([]models.User, error) {
	q := model.Query[models.User]().WhereEq("role_id", roleID).OrderBy("id")
	if restricted {
		if len(allowedIDs) == 0 {
			q = q.WhereEq("id", -1)
		} else {
			q = q.WhereIn("id", allowedIDs)
		}
	}
	return q.Get(ctx)
}

func (PostgresUserRepo) CountHotelsByHotelier(ctx context.Context, restricted bool, ids []int64) (map[int64]int64, error) {
	out := map[int64]int64{}
	if restricted && len(ids) == 0 {
		return out, nil
	}
	var rows []HotelierCountRow
	var err error
	if restricted {
		rows, err = db.Select[HotelierCountRow](ctx, "SELECT hotelier_id, COUNT(*) AS total FROM hotels WHERE id IN (?) GROUP BY hotelier_id", db.In(ids))
	} else {
		rows, err = db.Select[HotelierCountRow](ctx, "SELECT hotelier_id, COUNT(*) AS total FROM hotels GROUP BY hotelier_id")
	}
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.HotelierID] = row.Total
	}
	return out, nil
}

func (PostgresUserRepo) CountSuperAdminUsers(ctx context.Context) (int64, error) {
	return db.SelectOne[int64](ctx, `
		SELECT COUNT(*)
		FROM users u
		INNER JOIN roles r ON r.id = u.role_id
		WHERE r.is_superadmin = true
	`)
}

func (PostgresUserRepo) EmailExistsExcept(ctx context.Context, email string, exceptID int64) (bool, error) {
	if exceptID <= 0 {
		return db.SelectOne[bool](ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE LOWER(email) = ?)", email)
	}
	return db.SelectOne[bool](ctx, "SELECT EXISTS(SELECT 1 FROM users WHERE LOWER(email) = ? AND id <> ?)", email, exceptID)
}

func (PostgresUserRepo) ListAllUserPermissionOverrides(ctx context.Context) ([]UserPermissionOverride, error) {
	rows, err := db.Select[UserPermissionOverride](ctx, `
		SELECT up.user_id, p.name AS perm_name, up.granted
		FROM user_permissions up
		INNER JOIN permissions p ON p.id = up.permission_id
	`)
	return orEmpty(rows), err
}

func (PostgresUserRepo) ListAllAdminHotelLinks(ctx context.Context) ([]AdminHotelLink, error) {
	rows, err := db.Select[AdminHotelLink](ctx, "SELECT admin_id, hotel_id FROM admin_hotels ORDER BY admin_id, hotel_id")
	return orEmpty(rows), err
}

func (PostgresUserRepo) ListHotelOptions(ctx context.Context) ([]HotelOption, error) {
	rows, err := db.Select[HotelOption](ctx, "SELECT id, name, city FROM hotels ORDER BY name, id")
	return orEmpty(rows), err
}
