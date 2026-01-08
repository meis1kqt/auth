package postgres

import (
	"database/sql"

	"github.com/meis1kqt/auth/internal/models"
)



type PostgresStorage struct {
	db *sql.DB
}

func New(db *sql.DB) *PostgresStorage {
	return &PostgresStorage{db: db}
}

func (p *PostgresStorage ) CreateUser(user *models.User) error {
	query :=  `INSERT INTO users (email, password_hash, created_at) VALUES ($1, $2, $3)`

	_, err := p.db.Exec(query, user.Email, user.PasswordHash, user.CreatedAt)
	if err != nil {
		return err
	}
	return nil
}

func (p *PostgresStorage) GetUserByEmail(email string) (*models.User, error) {
	query := `SELECT id, email, password_hash, created_at FROM Users WHERE email = $1`


	row := p.db.QueryRow(query, email) 
	
	var user models.User

	err := row.Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt)


	if err != nil {
		return nil, err
	}
	return &user , nil
	
}

