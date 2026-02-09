package repo

import (
	"github.com/glebarez/sqlite"
	"gorm.io/gorm"

	"yaps-cli/internal/models"
	"yaps-cli/pkg/basepath"
	"yaps-cli/pkg/sqlHelper"
)

// CloseDB closes the database connection
func (r BaseRepo[T]) CloseDB() error {
	if r.db != nil {
		sqlDB, err := r.db.DB()
		if err != nil {
			return err
		}
		return sqlDB.Close()
	}
	return nil
}

// BaseRepo provides common CRUD operations
type BaseRepo[T models.Model] struct {
	db *gorm.DB
}

func CustomSQLite(path string) (*gorm.DB, error) {
	return gorm.Open(sqlite.Open(path), &gorm.Config{})
}

func DefaultSQLite() (*gorm.DB, error) {
	root, err := basepath.RootFolder()
	if err != nil {
		return nil, err
	}
	dbPath := root + "/yaps.db"
	return gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
}

// NewBaseRepo creates a new base repository
func NewBaseRepo[T models.Model](db *gorm.DB) *BaseRepo[T] {
	return &BaseRepo[T]{db: db}
}

func (r *BaseRepo[T]) GetDB() *gorm.DB {
	return r.db
}

// Create inserts a new record
func (r *BaseRepo[T]) Create(entity *T) error {
	return r.db.Create(entity).Error
}

// CreateBatch inserts multiple records
func (r *BaseRepo[T]) CreateBatch(entities ...T) error {
	return r.db.Create(&entities).Error
}

// FindByID retrieves a record by ID
func (r *BaseRepo[T]) FindByID(id any) (*T, error) {
	t := new(T)
	if err := r.db.First(t, id).Error; err != nil {
		return nil, err
	}
	return t, nil
}

// FindByIDString retrieves a record by string ID
func (r *BaseRepo[T]) FindByIDString(id string, entity *T) error {
	return r.db.Where("id = ?", id).First(entity).Error
}

// FindOne finds a single record matching the conditions
func (r *BaseRepo[T]) FindOne(filter *sqlHelper.Filter, entity *T) error {
	query := r.db.Model(new(T))
	if filter != nil {
		query = filter.Apply(query)
	}
	return query.First(entity).Error
}

// FindAll retrieves all records
func (r *BaseRepo[T]) FindAll() ([]T, error) {
	var entities []T
	err := r.db.Find(&entities).Error
	return entities, err
}

// FindAllWithFilter retrieves all records matching the conditions
func (r *BaseRepo[T]) FindAllWithFilter(filter *sqlHelper.Filter) ([]T, error) {
	var entities []T
	query := r.db.Model(new(T))
	if filter != nil {
		query = filter.Apply(query)
	}
	err := query.Find(&entities).Error
	return entities, err
}

// Update updates a record
func (r *BaseRepo[T]) Update(entity *T) error {
	return r.db.Save(entity).Error
}

// UpdateWithUpdates updates a record with specific fields
func (r *BaseRepo[T]) UpdateWithUpdates(entity *T, updates map[string]any) error {
	return r.db.Model(entity).Updates(updates).Error
}

// UpdateWithUpdates updates a record with specific fields
func (r *BaseRepo[T]) UpdateSetWhere(typ T, filter *sqlHelper.Filter, updates map[string]any) error {
	return r.db.Table(typ.Table()).Where(filter.Build()).Updates(updates).Error
}

// Delete deletes a record
func (r *BaseRepo[T]) Delete(entity *T) error {
	return r.db.Delete(entity).Error
}

// DeleteByID deletes a record by ID
func (r *BaseRepo[T]) DeleteByID(id uint) error {
	return r.db.Delete(new(T), id).Error
}

// DeleteByFilter deletes records matching the conditions
func (r *BaseRepo[T]) DeleteByFilter(filter *sqlHelper.Filter) error {
	query := r.db.Model(new(T))
	if filter != nil {
		query = filter.Apply(query)
	}
	return query.Delete(new(T)).Error
}

// Count counts all records
func (r *BaseRepo[T]) Count() (int64, error) {
	var count int64
	err := r.db.Model(new(T)).Count(&count).Error
	return count, err
}

// CountWithFilter counts records matching the conditions
func (r *BaseRepo[T]) CountWithFilter(filter *sqlHelper.Filter) (int64, error) {
	query := r.db.Model(new(T))
	if filter != nil {
		query = filter.Apply(query)
	}
	var count int64
	err := query.Count(&count).Error
	return count, err
}

// Exists checks if a record exists
func (r *BaseRepo[T]) Exists(filter *sqlHelper.Filter) (bool, error) {
	query := r.db.Model(new(T))
	if filter != nil {
		query = filter.Apply(query)
	}
	var count int64
	err := query.Count(&count).Error
	return count > 0, err
}

// Transaction executes operations within a transaction
func (r *BaseRepo[T]) Transaction(fn func(tx *gorm.DB) error) error {
	return r.db.Transaction(fn)
}
