package models

import (
	"encoding/json"
	"time"

	"github.com/gobuffalo/pop/v6"
	"github.com/gobuffalo/validate/v3"
	"github.com/gobuffalo/validate/v3/validators"
	"github.com/gofrs/uuid"
)

// Embarcacion is used by pop to map your embarcacions database table to your go code.
type Embarcacion struct {
	ID        uuid.UUID `json:"id" db:"id"`
	Nombre    string    `json:"nombre" db:"nombre"`
	Tipo      string    `json:"tipo" db:"tipo"`
	Bandera   string    `json:"bandera" db:"bandera"`
	Estado    string    `json:"estado" db:"estado"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// String is not required by pop and may be deleted
func (e Embarcacion) String() string {
	je, _ := json.Marshal(e)
	return string(je)
}

// Embarcacions is not required by pop and may be deleted
type Embarcacions []Embarcacion

// String is not required by pop and may be deleted
func (e Embarcacions) String() string {
	je, _ := json.Marshal(e)
	return string(je)
}

// Validate gets run every time you call a "pop.Validate*" (pop.ValidateAndSave, pop.ValidateAndCreate, pop.ValidateAndUpdate) method.
// This method is not required and may be deleted.
func (e *Embarcacion) Validate(tx *pop.Connection) (*validate.Errors, error) {
	return validate.Validate(
		&validators.StringIsPresent{Field: e.Nombre, Name: "Nombre"},
		&validators.StringIsPresent{Field: e.Tipo, Name: "Tipo"},
		&validators.StringIsPresent{Field: e.Bandera, Name: "Bandera"},
		&validators.StringIsPresent{Field: e.Estado, Name: "Estado"},
	), nil
}

// ValidateCreate gets run every time you call "pop.ValidateAndCreate" method.
// This method is not required and may be deleted.
func (e *Embarcacion) ValidateCreate(tx *pop.Connection) (*validate.Errors, error) {
	return validate.NewErrors(), nil
}

// ValidateUpdate gets run every time you call "pop.ValidateAndUpdate" method.
// This method is not required and may be deleted.
func (e *Embarcacion) ValidateUpdate(tx *pop.Connection) (*validate.Errors, error) {
	return validate.NewErrors(), nil
}
