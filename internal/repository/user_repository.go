package repository

import (
	"database/sql"
)

type SQLUserRepository struct {
	db *sql.DB
}

func NewSQLUserRepository() UserRepository {
	return &SQLUserRepository{}
}

func (r *SQLUserRepository) Findall() {

}

func (r *SQLUserRepository) FindallByUUID() {

}

func (r *SQLUserRepository) Create() {

}

func (r *SQLUserRepository) Update() {

}
func (r *SQLUserRepository) Delete() {

}

func (r *SQLUserRepository) FindByEmail() {

}
