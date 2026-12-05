package user

import (
	"context"
	"database/sql"
	"log"
	"project-practice/internal/domain"
	"strings"
)

type (
	Repository interface {
		Create(ctx context.Context, user *domain.User) error
		GetAll(ctx context.Context) ([]domain.User, error)
		Get(ctx context.Context, id uint64) (*domain.User, error)
		Update(ctx context.Context, id uint64, firstName, lastName, email *string) error
	}
	repo struct {
		db  *sql.DB
		log *log.Logger
	}
)

func NewRepo(db *sql.DB, l *log.Logger) Repository {
	return &repo{
		db:  db,
		log: l,
	}
}

func (r *repo) Create(ctx context.Context, user *domain.User) error {

	sqlQ := "INSERT INTO users(first_name, last_name, email) VALUES (?,?,?)"
	res, err := r.db.Exec(sqlQ, user.FirstName, user.LastName, user.Email)
	if err != nil {
		r.log.Println("Error insertando datos: ", err.Error())
		return err
	}
	id, err := res.LastInsertId()
	if err != nil {
		r.log.Println("Error obteniendo id insertado: ", err.Error())
		return err
	}
	user.ID = uint64(id)
	r.log.Println("Usuario insertado correctamente con id: ", id)
	return nil
}

func (r *repo) GetAll(ctx context.Context) ([]domain.User, error) {
	var getAllUsers []domain.User
	sqlQ := "SELECT * FROM users"
	rows, err := r.db.Query(sqlQ)
	if err != nil {
		r.log.Println("Error obteniendo los usuarios: ", err.Error())
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var user domain.User
		if err := rows.Scan(&user.ID, &user.FirstName, &user.LastName, &user.Email); err != nil {
			r.log.Println("Error escaneando los datos: ", err.Error())
			return nil, err
		}
		getAllUsers = append(getAllUsers, user)
	}
	if err := rows.Err(); err != nil {
		r.log.Println("Error iterando los usuarios: ", err.Error())
		return nil, err
	}
	r.log.Println("Usuarios obtenidos correctamente: ", len(getAllUsers))
	return getAllUsers, nil
}

func (r *repo) Get(ctx context.Context, id uint64) (*domain.User, error) {
	sqlQ := "SELECT * FROM users WHERE id = ?"
	var getUser domain.User
	if err := r.db.QueryRow(sqlQ, id).Scan(&getUser.ID, &getUser.FirstName, &getUser.LastName, &getUser.Email); err != nil {
		if err == sql.ErrNoRows {
			r.log.Println("Usuario no encontrado: ", id)
			return nil, err
		}
		r.log.Println("Error obteniendo usuario: ", err.Error())
		return nil, err
	}

	r.log.Println("Usuario obtenido correctamente: ", getUser.ID)
	return &getUser, nil
}

func (r *repo) Update(ctx context.Context, id uint64, firstName, lastName, email *string) error {
	var fields []string
	var values []interface{}

	if firstName != nil {
		fields = append(fields, "first_name = ?")
		values = append(values, *firstName)
	}
	if lastName != nil {
		fields = append(fields, "last_name = ?")
		values = append(values, *lastName)
	}
	if email != nil {
		fields = append(fields, "email = ?")
		values = append(values, *email)
	}

	if len(fields) == 0 {
		return nil
	}
	values = append(values, id)

	query := "UPDATE users SET " + strings.Join(fields, ", ") + " WHERE id = ?"
	_, err := r.db.Exec(query, values...)
	if err != nil {
		r.log.Println("Error actualizando usuario: ", err.Error())
		return err
	}
	r.log.Println("Usuario actualizado correctamente con id: ", id)
	return nil
}
