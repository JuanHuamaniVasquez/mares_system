package actions

import (
    "net/http"

    "github.com/gobuffalo/buffalo"
)

type ZonasResource struct{
    buffalo.Resource
}


// List default implementation.
func (v ZonasResource) List(c buffalo.Context) error {
    return c.Render(http.StatusOK, r.String("Zona#List"))
}

// Show default implementation.
func (v ZonasResource) Show(c buffalo.Context) error {
    return c.Render(http.StatusOK, r.String("Zona#Show"))
}

// Create default implementation.
func (v ZonasResource) Create(c buffalo.Context) error {
    return c.Render(http.StatusOK, r.String("Zona#Create"))
}

// Update default implementation.
func (v ZonasResource) Update(c buffalo.Context) error {
    return c.Render(http.StatusOK, r.String("Zona#Update"))
}

// Destroy default implementation.
func (v ZonasResource) Destroy(c buffalo.Context) error {
    return c.Render(http.StatusOK, r.String("Zona#Destroy"))
}

// New default implementation.
func (v ZonasResource) New(c buffalo.Context) error {
    return c.Render(http.StatusOK, r.String("Zona#New"))
}

// Edit default implementation.
func (v ZonasResource) Edit(c buffalo.Context) error {
    return c.Render(http.StatusOK, r.String("Zona#Edit"))
}

