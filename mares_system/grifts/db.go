package grifts

import (
	"mares_system/models"
	"time"

	"github.com/gobuffalo/grift/grift"
	"github.com/gobuffalo/nulls"
)

var _ = grift.Namespace("db", func() {

	grift.Desc("seed", "Seeds a database")
	grift.Add("seed", func(c *grift.Context) error {
		// Obtener conexión a la base de datos
		tx := models.DB

		// Limpiar datos existentes
		tx.TruncateAll()

		// Crear embarcaciones
		embarcaciones := []models.Embarcacion{
			{
				Nombre:  "Humboldt Explorer",
				Tipo:    "Pesquero",
				Bandera: "Peru",
				Estado:  "Activo",
			},
			{
				Nombre:  "Pacifico Star",
				Tipo:    "Carga",
				Bandera: "Peru",
				Estado:  "Activo",
			},
			{
				Nombre:  "Turistico Sol",
				Tipo:    "Pasajeros",
				Bandera: "Peru",
				Estado:  "Activo",
			},
			{
				Nombre:  "Guardian Maritimo",
				Tipo:    "Naval",
				Bandera: "Peru",
				Estado:  "Activo",
			},
			{
				Nombre:  "Costa Verde",
				Tipo:    "Pesquero",
				Bandera: "Peru",
				Estado:  "Mantenimiento",
			},
		}

		for i := range embarcaciones {
			if err := tx.Create(&embarcaciones[i]); err != nil {
				return err
			}
		}

		// Crear posiciones
		posiciones := []models.Posicion{
			{
				EmbarcacionID: embarcaciones[0].ID,
				Latitud:       -12.0464,
				Longitud:      -77.0428,
				Velocidad:     8.5,
				Rumbo:         145,
				Timestamp:     time.Now(),
			},
			{
				EmbarcacionID: embarcaciones[1].ID,
				Latitud:       -12.1234,
				Longitud:      -77.1234,
				Velocidad:     12.3,
				Rumbo:         90,
				Timestamp:     time.Now(),
			},
			{
				EmbarcacionID: embarcaciones[2].ID,
				Latitud:       -12.0567,
				Longitud:      -77.0890,
				Velocidad:     15.2,
				Rumbo:         270,
				Timestamp:     time.Now(),
			},
		}

		for i := range posiciones {
			if err := tx.Create(&posiciones[i]); err != nil {
				return err
			}
		}

		// Crear zonas
		zonas := []models.Zona{
			{
				Nombre:      "Reserva Marina de Paracas",
				Tipo:        "Reserva",
				Descripcion: "Area protegida para conservacion marina",
			},
			{
				Nombre:      "Zona de Pesca Artesanal",
				Tipo:        "Pesca",
				Descripcion: "Area designada para pesca artesanal",
			},
			{
				Nombre:      "Canal de Navegacion Principal",
				Tipo:        "Navegacion",
				Descripcion: "Ruta principal para embarcaciones comerciales",
			},
		}

		for i := range zonas {
			if err := tx.Create(&zonas[i]); err != nil {
				return err
			}
		}

		// Crear alertas
		alertas := []models.Alerta{
			{
				EmbarcacionID: embarcaciones[0].ID,
				Tipo:          "Clima",
				Descripcion:   "Alerta de tormenta tropical aproximandose",
				Fecha:         time.Now(),
				Estado:        "Activa",
			},
			{
				EmbarcacionID: embarcaciones[1].ID,
				Tipo:          "Zona",
				Descripcion:   "Aproximacion a zona restringida",
				Fecha:         time.Now(),
				Estado:        "Activa",
			},
		}

		for i := range alertas {
			if err := tx.Create(&alertas[i]); err != nil {
				return err
			}
		}

		// Crear incidentes SAR
		incidentesSar := []models.IncidenteSar{
			{
				EmbarcacionID: nulls.NewUUID(embarcaciones[4].ID),
				TipoIncidente: "Averia mecanica",
				Descripcion:   "Falla total del motor principal",
				FechaInicio:   time.Now().Add(-24 * time.Hour),
				Estado:        "Resuelto",
				Latitud:       -12.5678,
				Longitud:      -77.4321,
			},
			{
				TipoIncidente: "Incendio",
				Descripcion:   "Incendio en sala de maquinas",
				FechaInicio:   time.Now(),
				Estado:        "En curso",
				Latitud:       -12.0464,
				Longitud:      -77.0428,
			},
		}

		for i := range incidentesSar {
			if err := tx.Create(&incidentesSar[i]); err != nil {
				return err
			}
		}

		return nil
	})

})
