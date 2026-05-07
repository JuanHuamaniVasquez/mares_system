package models

import (
	"encoding/json"
	"time"

	"github.com/gobuffalo/pop/v6"
	"github.com/gobuffalo/validate/v3"
	"github.com/gobuffalo/validate/v3/validators"
	"github.com/gofrs/uuid"
)

// Posicion is used by pop to map your posicions database table to your go code.
type Posicion struct {
	ID            uuid.UUID `json:"id" db:"id"`
	EmbarcacionID uuid.UUID `json:"embarcacion_id" db:"embarcacion_id"`
	Latitud       float64   `json:"latitud" db:"latitud"`
	Longitud      float64   `json:"longitud" db:"longitud"`
	Velocidad     float64   `json:"velocidad" db:"velocidad"`
	Rumbo         int       `json:"rumbo" db:"rumbo"`
	Timestamp     time.Time `json:"timestamp" db:"timestamp"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

// String is not required by pop and may be deleted
func (p Posicion) String() string {
	jp, _ := json.Marshal(p)
	return string(jp)
}

// Posicions is not required by pop and may be deleted
type Posicions []Posicion

// String is not required by pop and may be deleted
func (p Posicions) String() string {
	jp, _ := json.Marshal(p)
	return string(jp)
}

// Validate gets run every time you call a "pop.Validate*" (pop.ValidateAndSave, pop.ValidateAndCreate, pop.ValidateAndUpdate) method.
// This method is not required and may be deleted.
func (p *Posicion) Validate(tx *pop.Connection) (*validate.Errors, error) {
	return validate.Validate(
		&validators.IntIsPresent{Field: p.Rumbo, Name: "Rumbo"},
		&validators.TimeIsPresent{Field: p.Timestamp, Name: "Timestamp"},
	), nil
}

// ValidateCreate gets run every time you call "pop.ValidateAndCreate" method.
// This method is not required and may be deleted.
func (p *Posicion) ValidateCreate(tx *pop.Connection) (*validate.Errors, error) {
	return validate.NewErrors(), nil
}

// ValidateUpdate gets run every time you call "pop.ValidateAndUpdate" method.
// This method is not required and may be deleted.
func (p *Posicion) ValidateUpdate(tx *pop.Connection) (*validate.Errors, error) {
	return validate.NewErrors(), nil
}
