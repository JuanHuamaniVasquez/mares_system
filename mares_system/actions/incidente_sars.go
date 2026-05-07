package actions

import (
    "net/http"

    "github.com/gobuffalo/buffalo"
)

type IncidenteSarsResource struct{
    buffalo.Resource
}


// List default implementation.
func (v IncidenteSarsResource) List(c buffalo.Context) error {
    return c.Render(http.StatusOK, r.String("IncidenteSar#List"))
}

// Show default implementation.
func (v IncidenteSarsResource) Show(c buffalo.Context) error {
    return c.Render(http.StatusOK, r.String("IncidenteSar#Show"))
}

// Create default implementation.
func (v IncidenteSarsResource) Create(c buffalo.Context) error {
    return c.Render(http.StatusOK, r.String("IncidenteSar#Create"))
}

// Update default implementation.
func (v IncidenteSarsResource) Update(c buffalo.Context) error {
    return c.Render(http.StatusOK, r.String("IncidenteSar#Update"))
}

// Destroy default implementation.
func (v IncidenteSarsResource) Destroy(c buffalo.Context) error {
    return c.Render(http.StatusOK, r.String("IncidenteSar#Destroy"))
}

// New default implementation.
func (v IncidenteSarsResource) New(c buffalo.Context) error {
    return c.Render(http.StatusOK, r.String("IncidenteSar#New"))
}

// Edit default implementation.
func (v IncidenteSarsResource) Edit(c buffalo.Context) error {
    return c.Render(http.StatusOK, r.String("IncidenteSar#Edit"))
}

