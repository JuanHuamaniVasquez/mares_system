package actions

import (
    "net/http"

    "github.com/gobuffalo/buffalo"
)

type AlertasResource struct{
    buffalo.Resource
}


// List default implementation.
func (v AlertasResource) List(c buffalo.Context) error {
    return c.Render(http.StatusOK, r.String("Alerta#List"))
}

// Show default implementation.
func (v AlertasResource) Show(c buffalo.Context) error {
    return c.Render(http.StatusOK, r.String("Alerta#Show"))
}

// Create default implementation.
func (v AlertasResource) Create(c buffalo.Context) error {
    return c.Render(http.StatusOK, r.String("Alerta#Create"))
}

// Update default implementation.
func (v AlertasResource) Update(c buffalo.Context) error {
    return c.Render(http.StatusOK, r.String("Alerta#Update"))
}

// Destroy default implementation.
func (v AlertasResource) Destroy(c buffalo.Context) error {
    return c.Render(http.StatusOK, r.String("Alerta#Destroy"))
}

// New default implementation.
func (v AlertasResource) New(c buffalo.Context) error {
    return c.Render(http.StatusOK, r.String("Alerta#New"))
}

// Edit default implementation.
func (v AlertasResource) Edit(c buffalo.Context) error {
    return c.Render(http.StatusOK, r.String("Alerta#Edit"))
}

