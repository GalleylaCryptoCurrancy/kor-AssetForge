package database

import "gorm.io/gorm"

// ApplyPagination adds deterministic offset pagination to a GORM query.
// Callers should count the unpaginated query before applying this helper.
func ApplyPagination(query *gorm.DB, page, limit int) *gorm.DB {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	return query.Offset((page - 1) * limit).Limit(limit)
}

// CountAndPaginate counts the filtered result set and applies pagination.
func CountAndPaginate(query *gorm.DB, page, limit int, destination interface{}) (int64, error) {
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return 0, err
	}
	if err := ApplyPagination(query, page, limit).Find(destination).Error; err != nil {
		return 0, err
	}
	return total, nil
}
