package repository

import (
	"database/sql"

	"github.com/google/uuid"
	"github.com/pkg/errors"

	"user/pkg/domain/model"
)

// userRepository - реализация репозитория пользователей для работы с MySQL
type userRepository struct {
	db *sql.DB
}

// NewUserRepository - создает новый экземпляр репозитория пользователей
func NewUserRepository(db *sql.DB) model.UserRepository {
	return &userRepository{
		db: db,
	}
}

// NextID - генерирует следующий уникальный идентификатор
func (r *userRepository) NextID() (uuid.UUID, error) {
	return uuid.NewRandom()
}

// Store - сохраняет пользователя в базе данных
func (r *userRepository) Store(user *model.User) error {
	// Начинаем транзакцию
	tx, err := r.db.Begin()
	if err != nil {
		return errors.Wrap(err, "failed to begin transaction")
	}
	defer tx.Rollback()

	// Если пользователь новый (не существует в базе), создаем его
	// Иначе обновляем существующего
	exists, err := r.userExists(tx, user.ID)
	if err != nil {
		return errors.Wrap(err, "failed to check if user exists")
	}

	if !exists {
		// Создаем нового пользователя
		err = r.createUser(tx, user)
	} else {
		// Обновляем существующего пользователя
		err = r.updateUser(tx, user)
	}
	if err != nil {
		return errors.Wrap(err, "failed to store user")
	}

	// Фиксируем транзакцию
	err = tx.Commit()
	if err != nil {
		return errors.Wrap(err, "failed to commit transaction")
	}

	return nil
}

// Find - находит пользователя по идентификатору
func (r *userRepository) Find(id uuid.UUID) (*model.User, error) {
	// Получаем пользователя из базы данных
	query := "SELECT id, email, password_hash, first_name, last_name, created_at, updated_at FROM users WHERE id = ?"
	row := r.db.QueryRow(query, id)

	var user model.User
	err := row.Scan(&user.ID, &user.Email, &user.PasswordHash, &user.FirstName, &user.LastName, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, model.ErrUserNotFound
		}
		return nil, errors.Wrap(err, "failed to scan user")
	}

	return &user, nil
}

// FindByEmail - находит пользователя по email
func (r *userRepository) FindByEmail(email string) (*model.User, error) {
	// Получаем пользователя из базы данных по email
	query := "SELECT id, email, password_hash, first_name, last_name, created_at, updated_at FROM users WHERE email = ?"
	row := r.db.QueryRow(query, email)

	var user model.User
	err := row.Scan(&user.ID, &user.Email, &user.PasswordHash, &user.FirstName, &user.LastName, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, model.ErrUserNotFound
		}
		return nil, errors.Wrap(err, "failed to scan user")
	}

	return &user, nil
}

// Delete - удаляет пользователя
func (r *userRepository) Delete(id uuid.UUID) error {
	// Проверяем, существует ли пользователь
	exists, err := r.userExists(nil, id)
	if err != nil {
		return errors.Wrap(err, "failed to check if user exists")
	}
	if !exists {
		return model.ErrUserNotFound
	}

	// Удаляем пользователя
	query := "DELETE FROM users WHERE id = ?"
	_, err = r.db.Exec(query, id)
	if err != nil {
		return errors.Wrap(err, "failed to delete user")
	}

	return nil
}

// userExists - проверяет, существует ли пользователь в базе данных
func (r *userRepository) userExists(tx *sql.Tx, id uuid.UUID) (bool, error) {
	var queryDB interface{ QueryRow(query string, args ...interface{}) *sql.Row }
	if tx != nil {
		queryDB = tx
	} else {
		queryDB = r.db
	}

	query := "SELECT COUNT(*) FROM users WHERE id = ?"
	var count int
	err := queryDB.QueryRow(query, id).Scan(&count)
	if err != nil {
		return false, errors.Wrap(err, "failed to check user existence")
	}

	return count > 0, nil
}

// createUser - создает нового пользователя в базе данных
func (r *userRepository) createUser(tx *sql.Tx, user *model.User) error {
	query := "INSERT INTO users (id, email, password_hash, first_name, last_name, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)"
	_, err := tx.Exec(query, user.ID, user.Email, user.PasswordHash, user.FirstName, user.LastName, user.CreatedAt, user.UpdatedAt)
	if err != nil {
		return errors.Wrap(err, "failed to insert user")
	}

	return nil
}

// updateUser - обновляет существующего пользователя в базе данных
func (r *userRepository) updateUser(tx *sql.Tx, user *model.User) error {
	query := "UPDATE users SET email = ?, first_name = ?, last_name = ?, updated_at = ? WHERE id = ?"
	_, err := tx.Exec(query, user.Email, user.FirstName, user.LastName, user.UpdatedAt, user.ID)
	if err != nil {
		return errors.Wrap(err, "failed to update user")
	}

	return nil
}