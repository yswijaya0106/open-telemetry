package employee

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("employee not found")

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

const baseColumns = `id, company, last_name, first_name, email_address, job_title,
	business_phone, home_phone, mobile_phone, fax_number, address, city,
	state_province, zip_postal_code, country_region, web_page, notes`

func scanEmployee(row interface{ Scan(dest ...any) error }) (*Employee, error) {
	var e Employee
	err := row.Scan(
		&e.ID, &e.Company, &e.LastName, &e.FirstName, &e.EmailAddress, &e.JobTitle,
		&e.BusinessPhone, &e.HomePhone, &e.MobilePhone, &e.FaxNumber, &e.Address, &e.City,
		&e.StateProvince, &e.ZipPostalCode, &e.CountryRegion, &e.WebPage, &e.Notes,
	)
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func (r *Repository) List(ctx context.Context) ([]Employee, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT `+baseColumns+` FROM employees ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("list employees: %w", err)
	}
	defer rows.Close()

	var result []Employee
	for rows.Next() {
		e, err := scanEmployee(rows)
		if err != nil {
			return nil, fmt.Errorf("scan employee: %w", err)
		}
		result = append(result, *e)
	}
	return result, rows.Err()
}

func (r *Repository) Get(ctx context.Context, id int64) (*Employee, error) {
	row := r.db.QueryRowContext(ctx, `SELECT `+baseColumns+` FROM employees WHERE id = ?`, id)
	e, err := scanEmployee(row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get employee: %w", err)
	}
	return e, nil
}

func (r *Repository) Create(ctx context.Context, e *Employee) (*Employee, error) {
	res, err := r.db.ExecContext(ctx, `
		INSERT INTO employees (
			company, last_name, first_name, email_address, job_title,
			business_phone, home_phone, mobile_phone, fax_number, address, city,
			state_province, zip_postal_code, country_region, web_page, notes
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		e.Company, e.LastName, e.FirstName, e.EmailAddress, e.JobTitle,
		e.BusinessPhone, e.HomePhone, e.MobilePhone, e.FaxNumber, e.Address, e.City,
		e.StateProvince, e.ZipPostalCode, e.CountryRegion, e.WebPage, e.Notes,
	)
	if err != nil {
		return nil, fmt.Errorf("create employee: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, fmt.Errorf("create employee: %w", err)
	}
	return r.Get(ctx, id)
}

func (r *Repository) Update(ctx context.Context, id int64, e *Employee) (*Employee, error) {
	res, err := r.db.ExecContext(ctx, `
		UPDATE employees SET
			company = ?, last_name = ?, first_name = ?, email_address = ?, job_title = ?,
			business_phone = ?, home_phone = ?, mobile_phone = ?, fax_number = ?, address = ?, city = ?,
			state_province = ?, zip_postal_code = ?, country_region = ?, web_page = ?, notes = ?
		WHERE id = ?`,
		e.Company, e.LastName, e.FirstName, e.EmailAddress, e.JobTitle,
		e.BusinessPhone, e.HomePhone, e.MobilePhone, e.FaxNumber, e.Address, e.City,
		e.StateProvince, e.ZipPostalCode, e.CountryRegion, e.WebPage, e.Notes,
		id,
	)
	if err != nil {
		return nil, fmt.Errorf("update employee: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return nil, fmt.Errorf("update employee: %w", err)
	}
	if affected == 0 {
		return nil, ErrNotFound
	}
	return r.Get(ctx, id)
}

func (r *Repository) Delete(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM employees WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("delete employee: %w", err)
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete employee: %w", err)
	}
	if affected == 0 {
		return ErrNotFound
	}
	return nil
}
