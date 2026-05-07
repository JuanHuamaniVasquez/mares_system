package models

import (
	"encoding/json"
	"time"

	"github.com/gobuffalo/pop/v6"
	"github.com/gobuffalo/validate/v3"
	"github.com/gobuffalo/validate/v3/validators"
	"github.com/gofrs/uuid"
)

// Alerta is used by pop to map your alertas database table to your go code.
type Alerta struct {
	ID            uuid.UUID `json:"id" db:"id"`
	EmbarcacionID uuid.UUID `json:"embarcacion_id" db:"embarcacion_id"`
	Tipo          string    `json:"tipo" db:"tipo"`
	Descripcion   string    `json:"descripcion" db:"descripcion"`
	Fecha         time.Time `json:"fecha" db:"fecha"`
	Estado        string    `json:"estado" db:"estado"`
	CreatedAt     time.Time `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time `json:"updated_at" db:"updated_at"`
}

// String is not required by pop and may be deleted
func (a Alerta) String() string {
	ja, _ := json.Marshal(a)
	return string(ja)
}

// Alertas is not required by pop and may be deleted
type Alertas []Alerta

// String is not required by pop and may be deleted
func (a Alertas) String() string {
	ja, _ := json.Marshal(a)
	return string(ja)
}

// Validate gets run every time you call a "pop.Validate*" (pop.ValidateAndSave, pop.ValidateAndCreate, pop.ValidateAndUpdate) method.
// This method is not required and may be deleted.
func (a *Alerta) Validate(tx *pop.Connection) (*validate.Errors, error) {
	return validate.Validate(
		&validators.StringIsPresent{Field: a.Tipo, Name: "Tipo"},
		&validators.StringIsPresent{Field: a.Descripcion, Name: "Descripcion"},
		&validators.TimeIsPresent{Field: a.Fecha, Name: "Fecha"},
		&validators.StringIsPresent{Field: a.Estado, Name: "Estado"},
	), nil
}

// ValidateCreate gets run every time you call "pop.ValidateAndCreate" method.
// This method is not required and may be deleted.
func (a *Alerta) ValidateCreate(tx *pop.Connection) (*validate.Errors, error) {
	return validate.NewErrors(), nil
}

// ValidateUpdate gets run every time you call "pop.ValidateAndUpdate" method.
// This method is not required and may be deleted.
func (a *Alerta) ValidateUpdate(tx *pop.Connection) (*validate.Errors, error) {
	return validate.NewErrors(), nil
}
