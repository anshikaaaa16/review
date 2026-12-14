package repositories

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type HotelOption struct {
	ID   int64  `json:"id" db:"id"`
	Name string `json:"name" db:"name"`
	City string `json:"city" db:"city"`
}

type UsersAdminRepository interface {
	UpdateUserProfile(ctx context.Context, user *models.User, vals map[string]any) (bool, error)
	ListHoteliers(ctx context.Context, roleID int64, restricted bool, allowedIDs []int64) ([]models.User, error)
	CountHotelsByHotelier(ctx context.Context, restricted bool, allowedHotelIDs []int64) (map[int64]int64, error)
	FindUserByRoleAndID(ctx context.Context, roleIDs []int64, id int64) (*models.User, error)
	FindUserByID(ctx context.Context, id int64) (*models.User, error)
	FindRoleByName(ctx context.Context, name string) (*models.Role, error)
	CreateHotelier(ctx context.Context, u *models.User, createdBy *int64) (bool, error)
	DeleteUserModel(ctx context.Context, u *models.User) error
	ListAdminsAndSuperAdmins(ctx context.Context, roleIDs []int64) ([]models.User, error)
	ListAllUsers(ctx context.Context) ([]models.User, error)
	ListAllRoles(ctx context.Context) ([]models.Role, error)
	ListAllPermissions(ctx context.Context) ([]models.Permission, error)
	ListAllRoleDefaultPermissions(ctx context.Context) (map[string][]string, error)
	ListAssignablePermissions(ctx context.Context, excluded []string) ([]models.Permission, error)
	ListRolePermissionNames(ctx context.Context, roleID int64) ([]string, error)
	ListHotelOptions(ctx context.Context) ([]HotelOption, error)
	EmailExistsExcept(ctx context.Context, email string, exceptID int64) (bool, error)
	InsertAdminUser(ctx context.Context, name, email, hashed string, roleID int64, scope string) (int64, error)
	UpdateAdminUser(ctx context.Context, id int64, name, email string, hashed *string, roleID int64, scope string) error
	ClearAdminOverrides(ctx context.Context, userID int64) error
	SyncUserPermissions(ctx context.Context, userID int64, enabledNames []string) error
	SyncAdminHotels(ctx context.Context, adminID int64, scope string, hotelIDs []int64) error
}

type PostgresUsersAdminRepo struct{}

func (PostgresUsersAdminRepo) UpdateUserProfile(ctx context.Context, user *models.User, vals map[string]any) (bool, error) {
	err := model.Update(ctx, user, db.Values(vals))
	if db.IsUniqueViolation(err) {
		return true, nil
	}
	return false, err
}

func (PostgresUsersAdminRepo) ListHoteliers(ctx context.Context, roleID int64, restricted bool, allowedIDs []int64) ([]models.User, error) {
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

func (PostgresUsersAdminRepo) CountHotelsByHotelier(ctx context.Context, restricted bool, ids []int64) (map[int64]int64, error) {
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

func (PostgresUsersAdminRepo) FindUserByRoleAndID(ctx context.Context, roleIDs []int64, id int64) (*models.User, error) {
	u, err := model.Query[models.User]().WhereIn("role_id", roleIDs).Find(ctx, id)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return &u, err
}

func (PostgresUsersAdminRepo) FindUserByID(ctx context.Context, id int64) (*models.User, error) {
	u, err := model.Query[models.User]().Find(ctx, id)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return &u, err
}

func (PostgresUsersAdminRepo) FindRoleByName(ctx context.Context, name string) (*models.Role, error) {
	r, err := db.SelectOne[models.Role](ctx, "SELECT * FROM roles WHERE LOWER(name) = LOWER(?)", name)
	if db.IsNotFound(err) {
		return nil, nil
	}
	return &r, err
}

func (PostgresUsersAdminRepo) CreateHotelier(ctx context.Context, u *models.User, createdBy *int64) (bool, error) {
	if err := model.Create(ctx, u); err != nil {
		if db.IsUniqueViolation(err) {
			return true, nil
		}
		return false, err
	}
	if createdBy != nil {
		_, _ = db.Exec(ctx, "UPDATE users SET created_by = ? WHERE id = ?", *createdBy, u.ID)
	}
	return false, nil
}

func (PostgresUsersAdminRepo) DeleteUserModel(ctx context.Context, u *models.User) error {
	return model.Delete(ctx, u)
}
