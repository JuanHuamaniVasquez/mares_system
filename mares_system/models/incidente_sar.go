package models

import (
	"encoding/json"
	"time"

	"github.com/gobuffalo/nulls"
	"github.com/gobuffalo/pop/v6"
	"github.com/gobuffalo/validate/v3"
	"github.com/gobuffalo/validate/v3/validators"
	"github.com/gofrs/uuid"
)

// IncidenteSar is used by pop to map your incidente_sars database table to your go code.
type IncidenteSar struct {
	ID            uuid.UUID  `json:"id" db:"id"`
	EmbarcacionID nulls.UUID `json:"embarcacion_id" db:"embarcacion_id"`
	TipoIncidente string     `json:"tipo_incidente" db:"tipo_incidente"`
	Descripcion   string     `json:"descripcion" db:"descripcion"`
	FechaInicio   time.Time  `json:"fecha_inicio" db:"fecha_inicio"`
	FechaFin      nulls.Time `json:"fecha_fin" db:"fecha_fin"`
	Estado        string     `json:"estado" db:"estado"`
	Latitud       float64    `json:"latitud" db:"latitud"`
	Longitud      float64    `json:"longitud" db:"longitud"`
	CreatedAt     time.Time  `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at" db:"updated_at"`
}

// String is not required by pop and may be deleted
func (i IncidenteSar) String() string {
	ji, _ := json.Marshal(i)
	return string(ji)
}

// IncidenteSars is not required by pop and may be deleted
type IncidenteSars []IncidenteSar

// String is not required by pop and may be deleted
func (i IncidenteSars) String() string {
	ji, _ := json.Marshal(i)
	return string(ji)
}

// Validate gets run every time you call a "pop.Validate*" (pop.ValidateAndSave, pop.ValidateAndCreate, pop.ValidateAndUpdate) method.
// This method is not required and may be deleted.
func (i *IncidenteSar) Validate(tx *pop.Connection) (*validate.Errors, error) {
	return validate.Validate(
		&validators.StringIsPresent{Field: i.TipoIncidente, Name: "TipoIncidente"},
		&validators.StringIsPresent{Field: i.Descripcion, Name: "Descripcion"},
		&validators.TimeIsPresent{Field: i.FechaInicio, Name: "FechaInicio"},
		&validators.StringIsPresent{Field: i.Estado, Name: "Estado"},
	), nil
}

// ValidateCreate gets run every time you call "pop.ValidateAndCreate" method.
// This method is not required and may be deleted.
func (i *IncidenteSar) ValidateCreate(tx *pop.Connection) (*validate.Errors, error) {
	return validate.NewErrors(), nil
}

// ValidateUpdate gets run every time you call "pop.ValidateAndUpdate" method.
// This method is not required and may be deleted.
func (i *IncidenteSar) ValidateUpdate(tx *pop.Connection) (*validate.Errors, error) {
	return validate.NewErrors(), nil
}
