package models

import (
	"encoding/json"
	"time"

	"github.com/gobuffalo/pop/v6"
	"github.com/gobuffalo/validate/v3"
	"github.com/gobuffalo/validate/v3/validators"
	"github.com/gofrs/uuid"
)

// Zona is used by pop to map your zonas database table to your go code.
type Zona struct {
	ID          uuid.UUID `json:"id" db:"id"`
	Nombre      string    `json:"nombre" db:"nombre"`
	Tipo        string    `json:"tipo" db:"tipo"`
	Descripcion string    `json:"descripcion" db:"descripcion"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// String is not required by pop and may be deleted
func (z Zona) String() string {
	jz, _ := json.Marshal(z)
	return string(jz)
}

// Zonas is not required by pop and may be deleted
type Zonas []Zona

// String is not required by pop and may be deleted
func (z Zonas) String() string {
	jz, _ := json.Marshal(z)
	return string(jz)
}

// Validate gets run every time you call a "pop.Validate*" (pop.ValidateAndSave, pop.ValidateAndCreate, pop.ValidateAndUpdate) method.
// This method is not required and may be deleted.
func (z *Zona) Validate(tx *pop.Connection) (*validate.Errors, error) {
	return validate.Validate(
		&validators.StringIsPresent{Field: z.Nombre, Name: "Nombre"},
		&validators.StringIsPresent{Field: z.Tipo, Name: "Tipo"},
		&validators.StringIsPresent{Field: z.Descripcion, Name: "Descripcion"},
	), nil
}

// ValidateCreate gets run every time you call "pop.ValidateAndCreate" method.
// This method is not required and may be deleted.
func (z *Zona) ValidateCreate(tx *pop.Connection) (*validate.Errors, error) {
	return validate.NewErrors(), nil
}

// ValidateUpdate gets run every time you call "pop.ValidateAndUpdate" method.
// This method is not required and may be deleted.
func (z *Zona) ValidateUpdate(tx *pop.Connection) (*validate.Errors, error) {
	return validate.NewErrors(), nil
}
