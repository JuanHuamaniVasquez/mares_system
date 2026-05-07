package actions

import (
	"errors"

	"mares_system/models"

	"github.com/gobuffalo/buffalo"
	"github.com/gobuffalo/pop/v6"
)

func HomeHandler(c buffalo.Context) error {
	tx, ok := c.Value("tx").(*pop.Connection)
	if !ok {
		return errors.New("no hay conexión a la base de datos")
	}

	totalEmbarcaciones, _ := tx.Count(&models.Embarcacion{})
	totalZonas, _ := tx.Count(&models.Zona{})
	alertasActivas, _ := tx.Where("estado = ?", "Activa").Count(&models.Alerta{})
	incidentesEnCurso, _ := tx.Where("estado = ?", "En curso").Count(&models.IncidenteSar{})

	c.Set("totalEmbarcaciones", totalEmbarcaciones)
	c.Set("totalZonas", totalZonas)
	c.Set("alertasActivas", alertasActivas)
	c.Set("incidentesEnCurso", incidentesEnCurso)

	return c.Render(200, r.HTML("home/index.plush.html"))
}