package actions

import (
    "net/http"

    "github.com/gobuffalo/buffalo"
)

type PosicionsResource struct{
    buffalo.Resource
}


// List default implementation.
func (v PosicionsResource) List(c buffalo.Context) error {
    return c.Render(http.StatusOK, r.String("Posicion#List"))
}

// Show default implementation.
func (v PosicionsResource) Show(c buffalo.Context) error {
    return c.Render(http.StatusOK, r.String("Posicion#Show"))
}

// Create default implementation.
func (v PosicionsResource) Create(c buffalo.Context) error {
    return c.Render(http.StatusOK, r.String("Posicion#Create"))
}

// Update default implementation.
func (v PosicionsResource) Update(c buffalo.Context) error {
    return c.Render(http.StatusOK, r.String("Posicion#Update"))
}

// Destroy default implementation.
func (v PosicionsResource) Destroy(c buffalo.Context) error {
    return c.Render(http.StatusOK, r.String("Posicion#Destroy"))
}

// New default implementation.
func (v PosicionsResource) New(c buffalo.Context) error {
    return c.Render(http.StatusOK, r.String("Posicion#New"))
}

// Edit default implementation.
func (v PosicionsResource) Edit(c buffalo.Context) error {
    return c.Render(http.StatusOK, r.String("Posicion#Edit"))
}

