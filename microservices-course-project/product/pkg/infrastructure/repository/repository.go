package repository

import (
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/pkg/errors"

	"product/pkg/domain/model"
)

// productRepository - реализация репозитория продуктов для работы с MySQL
type productRepository struct {
	db *sql.DB
}

// NewProductRepository - создает новый экземпляр репозитория продуктов
func NewProductRepository(db *sql.DB) model.ProductRepository {
	return &productRepository{
		db: db,
	}
}

// NextID - генерирует следующий уникальный идентификатор
func (r *productRepository) NextID() (uuid.UUID, error) {
	return uuid.NewRandom()
}

// Store - сохраняет продукт в базе данных
func (r *productRepository) Store(product *model.Product) error {
	// Начинаем транзакцию
	tx, err := r.db.Begin()
	if err != nil {
		return errors.Wrap(err, "failed to begin transaction")
	}
	defer tx.Rollback()

	// Если продукт новый (не существует в базе), создаем его
	// Иначе обновляем существующий
	exists, err := r.productExists(tx, product.ID)
	if err != nil {
		return errors.Wrap(err, "failed to check if product exists")
	}

	if !exists {
		// Создаем новый продукт
		err = r.createProduct(tx, product)
	} else {
		// Обновляем существующий продукт
		err = r.updateProduct(tx, product)
	}
	if err != nil {
		return errors.Wrap(err, "failed to store product")
	}

	// Фиксируем транзакцию
	err = tx.Commit()
	if err != nil {
		return errors.Wrap(err, "failed to commit transaction")
	}

	return nil
}

// Find - находит продукт по идентификатору
func (r *productRepository) Find(id uuid.UUID) (*model.Product, error) {
	// Получаем продукт из базы данных
	query := "SELECT id, name, description, price, quantity, created_at, updated_at FROM products WHERE id = ?"
	row := r.db.QueryRow(query, id)

	var product model.Product
	err := row.Scan(&product.ID, &product.Name, &product.Description, &product.Price, &product.Quantity, &product.CreatedAt, &product.UpdatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, model.ErrProductNotFound
		}
		return nil, errors.Wrap(err, "failed to scan product")
	}

	return &product, nil
}

// Delete - удаляет продукт
func (r *productRepository) Delete(id uuid.UUID) error {
	// Проверяем, существует ли продукт
	exists, err := r.productExists(nil, id)
	if err != nil {
		return errors.Wrap(err, "failed to check if product exists")
	}
	if !exists {
		return model.ErrProductNotFound
	}

	// Удаляем продукт
	query := "DELETE FROM products WHERE id = ?"
	_, err = r.db.Exec(query, id)
	if err != nil {
		return errors.Wrap(err, "failed to delete product")
	}

	return nil
}

// List - получает список продуктов с пагинацией
func (r *productRepository) List(page, limit int) ([]*model.Product, int, error) {
	// Получаем общее количество продуктов
	countQuery := "SELECT COUNT(*) FROM products"
	var total int
	err := r.db.QueryRow(countQuery).Scan(&total)
	if err != nil {
		return nil, 0, errors.Wrap(err, "failed to count products")
	}

	// Если нет продуктов, возвращаем пустой список
	if total == 0 {
		return []*model.Product{}, 0, nil
	}

	// Вычисляем смещение
	offset := (page - 1) * limit

	// Получаем список продуктов
	query := "SELECT id, name, description, price, quantity, created_at, updated_at FROM products ORDER BY created_at DESC LIMIT ? OFFSET ?"
	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, 0, errors.Wrap(err, "failed to query products")
	}
	defer rows.Close()

	var products []*model.Product
	for rows.Next() {
		var product model.Product
		err := rows.Scan(&product.ID, &product.Name, &product.Description, &product.Price, &product.Quantity, &product.CreatedAt, &product.UpdatedAt)
		if err != nil {
			return nil, 0, errors.Wrap(err, "failed to scan product")
		}
		products = append(products, &product)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, errors.Wrap(err, "failed to iterate over products")
	}

	return products, total, nil
}

// FindByName - находит продукты по названию
func (r *productRepository) FindByName(name string) ([]*model.Product, error) {
	// Получаем список продуктов по названию
	query := "SELECT id, name, description, price, quantity, created_at, updated_at FROM products WHERE name LIKE ?"
	rows, err := r.db.Query(query, fmt.Sprintf("%%%s%%", name))
	if err != nil {
		return nil, errors.Wrap(err, "failed to query products by name")
	}
	defer rows.Close()

	var products []*model.Product
	for rows.Next() {
		var product model.Product
		err := rows.Scan(&product.ID, &product.Name, &product.Description, &product.Price, &product.Quantity, &product.CreatedAt, &product.UpdatedAt)
		if err != nil {
			return nil, errors.Wrap(err, "failed to scan product")
		}
		products = append(products, &product)
	}

	if err = rows.Err(); err != nil {
		return nil, errors.Wrap(err, "failed to iterate over products")
	}

	return products, nil
}

// productExists - проверяет, существует ли продукт в базе данных
func (r *productRepository) productExists(tx *sql.Tx, id uuid.UUID) (bool, error) {
	var queryDB interface{ QueryRow(query string, args ...interface{}) *sql.Row }
	if tx != nil {
		queryDB = tx
	} else {
		queryDB = r.db
	}

	query := "SELECT COUNT(*) FROM products WHERE id = ?"
	var count int
	err := queryDB.QueryRow(query, id).Scan(&count)
	if err != nil {
		return false, errors.Wrap(err, "failed to check product existence")
	}

	return count > 0, nil
}

// createProduct - создает новый продукт в базе данных
func (r *productRepository) createProduct(tx *sql.Tx, product *model.Product) error {
	query := "INSERT INTO products (id, name, description, price, quantity, created_at, updated_at) VALUES (?, ?, ?, ?, ?, ?, ?)"
	_, err := tx.Exec(query, product.ID, product.Name, product.Description, product.Price, product.Quantity, product.CreatedAt, product.UpdatedAt)
	if err != nil {
		return errors.Wrap(err, "failed to insert product")
	}

	return nil
}

// updateProduct - обновляет существующий продукт в базе данных
func (r *productRepository) updateProduct(tx *sql.Tx, product *model.Product) error {
	query := "UPDATE products SET name = ?, description = ?, price = ?, quantity = ?, updated_at = ? WHERE id = ?"
	_, err := tx.Exec(query, product.Name, product.Description, product.Price, product.Quantity, product.UpdatedAt, product.ID)
	if err != nil {
		return errors.Wrap(err, "failed to update product")
	}

	return nil
}