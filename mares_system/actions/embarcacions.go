package actions

import (
	"net/http"

	"mares_system/models"

	"github.com/gobuffalo/buffalo"
	"github.com/gobuffalo/pop/v6"
)

type EmbarcacionsResource struct {
	buffalo.Resource
}

// List
func (v EmbarcacionsResource) List(c buffalo.Context) error {
	tx := c.Value("tx").(*pop.Connection)

	embarcacions := &models.Embarcacions{}

	if err := tx.All(embarcacions); err != nil {
		return err
	}

	c.Set("embarcacions", embarcacions)

	return c.Render(http.StatusOK, r.HTML("embarcacions/index.plush.html"))
}

// Show
func (v EmbarcacionsResource) Show(c buffalo.Context) error {
	return c.Render(http.StatusOK, r.String("Embarcacion#Show"))
}

// Create
func (v EmbarcacionsResource) Create(c buffalo.Context) error {
	return c.Render(http.StatusOK, r.String("Embarcacion#Create"))
}

// Update
func (v EmbarcacionsResource) Update(c buffalo.Context) error {
	return c.Render(http.StatusOK, r.String("Embarcacion#Update"))
}

// Destroy
func (v EmbarcacionsResource) Destroy(c buffalo.Context) error {
	return c.Render(http.StatusOK, r.String("Embarcacion#Destroy"))
}

// New
func (v EmbarcacionsResource) New(c buffalo.Context) error {
	return c.Render(http.StatusOK, r.String("Embarcacion#New"))
}

// Edit
func (v EmbarcacionsResource) Edit(c buffalo.Context) error {
	return c.Render(http.StatusOK, r.String("Embarcacion#Edit"))
}