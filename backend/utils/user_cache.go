package utils

import (
	"fmt"
	"reflect"

	"gorm.io/gorm"
)

// UserCachePrefix scopes cached per-user responses (e.g. GET /profile).
const UserCachePrefix = "kor:user:"

// UserCacheKeyPrefix returns the key prefix for one user's cached entries.
func UserCacheKeyPrefix(userID uint) string {
	return fmt.Sprintf("%s%d", UserCachePrefix, userID)
}

// RegisterUserCacheInvalidation clears cached user entries after any GORM
// update or delete on the users table, so admin changes (KYC, role) are not
// served stale for the profile TTL. When the affected user can't be told from
// the statement, every user entry is cleared.
// ponytail: raw db.Exec on users bypasses these callbacks.
func RegisterUserCacheInvalidation(db *gorm.DB, cm *CacheManager) error {
	invalidate := func(tx *gorm.DB) {
		if tx.Error != nil || tx.Statement.Schema == nil || tx.Statement.Schema.Table != "users" {
			return
		}
		pattern := UserCachePrefix + "*"
		if id, ok := statementUserID(tx); ok {
			pattern = UserCacheKeyPrefix(id) + ":*"
		}
		_ = cm.Invalidate(tx.Statement.Context, pattern)
	}
	if err := db.Callback().Update().After("gorm:update").Register("cache:invalidate_users_update", invalidate); err != nil {
		return err
	}
	return db.Callback().Delete().After("gorm:delete").Register("cache:invalidate_users_delete", invalidate)
}

func statementUserID(tx *gorm.DB) (uint, bool) {
	rv := reflect.Indirect(tx.Statement.ReflectValue)
	field := tx.Statement.Schema.PrioritizedPrimaryField
	if field == nil || rv.Kind() != reflect.Struct {
		return 0, false
	}
	value, zero := field.ValueOf(tx.Statement.Context, rv)
	if zero {
		return 0, false
	}
	id, ok := value.(uint)
	return id, ok && id > 0
}
