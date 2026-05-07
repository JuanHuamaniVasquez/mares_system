# Exposición - Buffalo Framework de Go: Sistema de Gestión de Embarcaciones

**Universidad La Salle**  
Facultad de Ingenierías y Arquitectura  
Departamento Académico de Ingeniería y Matemáticas  
Carrera Profesional de Ingeniería de Software  
Ingeniería Web

---

## Integrantes del Grupo

| Estudiantes                  | Correo                     |
| ---------------------------- | -------------------------- |
| Juan Jose Huamani Vásquez    | jhuamaniv@ulasalle.edu.pe  |
| Roger Nolly Chacalla Herrera | rchacallah@ulasalle.edu.pe |
| Melvin Yabar Carazas         | myabarc@ulasalle.edu.pe    |
| Gabriel Frank Zela Flores    | gzelaf@ulasalle.edu.pe     |

## Índice

1. [Equipos, materiales y temas](#1-equipos-materiales-y-temas)
2. [Directorio de trabajo](#2-directorio-de-trabajo)
3. [Marco teórico](#3-marco-teórico)
4. [Ejercicios](#4-ejercicios)
5. [Ejemplo de una WebApp: Buffalo Administrador](#5-ejemplo-de-una-webapp-buffalo-administrador)

---

## 1. Equipos, materiales y temas

- Sistema Operativo (GNU/Linux de preferencia)
- Editor de texto (VS Code, Vim, Sublime, etc.)
- Go (Golang) versión 1.21 o superior
- Buffalo Framework versión 0.18.14 o superior
- Git
- Cuenta en GitHub con el correo institucional
- PostgreSQL 14 o superior (como base de datos principal)
- Node.js y npm (para assets frontend)

---

## 2. Directorio de trabajo

Cree su directorio de trabajo.

Luego, diríjase a este directorio, para clonar o sincronizar su repositorio y continuar sus prácticas.

```bash
# Creando directorio de trabajo local
$ mkdir -p $HOME/JuanHuamaniVasquez/
```

```bash
# Dirigiéndonos al directorio de trabajo local
$ cd $HOME/JuanHuamaniVasquez/
```

### Clonando

```bash
# Clonando repositorio GitHub
$ git clone https://github.com/JuanHuamaniVasquez/iw.git
```

### Sincronizando

```bash
# Sincronizando repositorio local con repositorio GitHub
$ cd $HOME/JuanHuamaniVasquez/iw
$ git pull
```

```bash
# Creando directorio para este laboratorio
$ mkdir -p $HOME/JuanHuamaniVasquez/iw/lab04/exercises/
```

Siempre evalúe utilizar el archivo `.gitignore` para no considerar algunos archivos innecesarios sobre todo para el repositorio GitHub.

Pueden haber varios de estos archivos y estar ubicados estratégicamente; por ejemplo sólo para un laboratorio en particular.

```bash
# Creando .gitignore
$ vim $HOME/JuanHuamaniVasquez/iw/lab04/.gitignore
```

**Ejemplo de .gitignore:**

```
# Buffalo
node_modules/
assets/
.buffalo.dev.yml
*.log
*.sqlite
bin/
vendor/

# Database
database.yml

# Build
tmp/
public/assets/

# IDE
.vscode/
.idea/
*.swp
*.swo
*~
```

Estudie el archivo `.gitignore` del proyecto Buffalo:

- https://github.com/gobuffalo/buffalo/blob/main/.gitignore

---

## 3. Marco teórico

### 3.1. Buffalo

Buffalo es un framework web para Go que facilita el desarrollo rápido de aplicaciones web. Está inspirado en frameworks como Ruby on Rails y Django, proporcionando una experiencia de desarrollo productiva con convenciones sobre configuración.

Buffalo se ocupa de gran parte de las molestias del desarrollo web, por lo que puede concentrarse en escribir su aplicación sin necesidad de reinventar la rueda.

Es software libre, tiene una comunidad activa, excelente documentación y muchas opciones de soporte.

**Características principales:**

- **Hot Reloading**: Recarga automática durante el desarrollo
- **Asset Pipeline**: Gestión integrada de assets (CSS, JS, imágenes)
- **Routing**: Sistema de enrutamiento flexible
- **Middleware**: Soporte para middleware personalizado
- **ORM Pop/Soda**: ORM integrado para gestión de base de datos
- **Templates Plush**: Motor de plantillas potente y rápido
- **Generadores**: CLI para generar código automáticamente
- **Testing**: Soporte integrado para pruebas
- **Background Jobs**: Sistema de trabajos en segundo plano

### 3.2. Instalación de Go

Buffalo requiere Go instalado en su sistema.

#### 3.2.1. Instalación en GNU/Linux

```bash
# Descargar Go
$ wget https://go.dev/dl/go1.21.5.linux-amd64.tar.gz

# Extraer en /usr/local
$ sudo tar -C /usr/local -xzf go1.21.5.linux-amd64.tar.gz

# Agregar al PATH
$ echo 'export PATH=$PATH:/usr/local/go/bin' >> ~/.bashrc
$ echo 'export PATH=$PATH:$HOME/go/bin' >> ~/.bashrc
$ source ~/.bashrc
```

#### 3.2.2. Verificar instalación de Go

```bash
$ go version
```

### 3.3. Instalación de Buffalo

#### 3.3.1. Instalación en GNU/Linux

```bash
# Instalar Buffalo usando go install
$ go install github.com/gobuffalo/cli/cmd/buffalo@latest
```

#### 3.3.2. Instalación en MacOS

```bash
# Usando Homebrew
$ brew install gobuffalo/tap/buffalo
```

#### 3.3.3. Instalación en Windows

```bash
# Usando Scoop
C:\> scoop install buffalo
```

#### 3.3.4. Verificar instalación de Buffalo

```bash
$ buffalo version
```

### 3.4. Instalación de PostgreSQL

Buffalo trabaja mejor con PostgreSQL como base de datos.

#### 3.4.1. Instalación en GNU/Linux (Ubuntu/Debian)

```bash
$ sudo apt update
$ sudo apt install postgresql postgresql-contrib
```

#### 3.4.2. Iniciar servicio PostgreSQL

```bash
$ sudo systemctl start postgresql
$ sudo systemctl enable postgresql
```

#### 3.4.3. Crear usuario de base de datos

```bash
$ sudo -u postgres createuser --interactive --pwprompt
```

### 3.5. Instalación de Node.js y npm

Buffalo utiliza Node.js para la gestión de assets frontend.

```bash
# Instalación en Ubuntu/Debian
$ curl -fsSL https://deb.nodesource.com/setup_18.x | sudo -E bash -
$ sudo apt-get install -y nodejs
```

### 3.6. Conceptos básicos de Buffalo

#### 3.6.1. Estructura de directorios

Un proyecto Buffalo tiene la siguiente estructura:

```
mi-app/
├── actions/          # Controladores y rutas
├── assets/           # Archivos frontend (CSS, JS, imágenes)
├── grifts/           # Tareas personalizadas
├── locales/          # Archivos de internacionalización
├── models/           # Modelos de base de datos
├── public/           # Archivos públicos estáticos
├── templates/        # Plantillas HTML
├── migrations/       # Migraciones de base de datos
├── main.go           # Punto de entrada
├── database.yml      # Configuración de base de datos
└── go.mod            # Dependencias de Go
```

#### 3.6.2. MVC en Buffalo

Buffalo sigue el patrón Modelo-Vista-Controlador:

- **Modelos** (`models/`): Representan la estructura de datos y lógica de negocio
- **Vistas** (`templates/`): Plantillas HTML que se renderizan al usuario
- **Controladores** (`actions/`): Manejan las peticiones HTTP y coordinan modelos y vistas

---

## 4. Ejercicios

Siga la documentación oficial de Buffalo para familiarizarse con los conceptos básicos:

- https://gobuffalo.io/documentation/getting_started/new-project/
- https://gobuffalo.io/documentation/database/getting-started/
- https://gobuffalo.io/documentation/guides/routing/

---

## 5. Ejemplo de una WebApp: Buffalo Administrador

### 5.1. Modelo de datos: Diagrama E-R

El modelo de datos de esta versión está conformado por 5 tablas:

```
┌─────────────────┐         ┌─────────────────┐
│   Embarcacion   │─────────│    Posicion     │
│─────────────────│    1:N  │─────────────────│
│ id (UUID)       │         │ id (UUID)       │
│ nombre          │         │ embarcacion_id  │
│ tipo            │         │ latitud         │
│ bandera         │         │ longitud        │
│ estado          │         │ velocidad       │
│ created_at      │         │ rumbo           │
│ updated_at      │         │ timestamp       │
└─────────────────┘         │ created_at      │
        │                   │ updated_at      │
        │ 1:N               └─────────────────┘
        │
        ▼
┌─────────────────┐         ┌─────────────────┐
│     Alerta      │         │      Zona       │
│─────────────────│         │─────────────────│
│ id (UUID)       │         │ id (UUID)       │
│ embarcacion_id  │         │ nombre          │
│ tipo            │         │ tipo            │
│ descripcion     │         │ descripcion     │
│ fecha           │         │ created_at      │
│ estado          │         │ updated_at      │
│ created_at      │         └─────────────────┘
│ updated_at      │
└─────────────────┘

┌─────────────────┐
│  IncidenteSar   │
│─────────────────│
│ id (UUID)       │
│ embarcacion_id  │
│ tipo_incidente  │
│ descripcion     │
│ fecha_inicio    │
│ fecha_fin       │
│ estado          │
│ latitud         │
│ longitud        │
│ created_at      │
│ updated_at      │
└─────────────────┘
```

### 5.2. Diccionario de datos

#### Embarcacion

El modelo `Embarcacion` registra los datos de las embarcaciones.

| Campo      | Tipo         | Descripción                              |
| ---------- | ------------ | ---------------------------------------- |
| id         | UUID         | Identificador único (Primary Key)        |
| nombre     | VARCHAR(255) | Nombre de la embarcación                 |
| tipo       | VARCHAR(100) | Tipo (Pesquero, Carga, Pasajeros, Naval) |
| bandera    | VARCHAR(100) | País de registro                         |
| estado     | VARCHAR(50)  | Estado (Activo, Inactivo, Mantenimiento) |
| created_at | TIMESTAMP    | Fecha de creación del registro           |
| updated_at | TIMESTAMP    | Fecha de última actualización            |

#### Posicion

El modelo `Posicion` registra la ubicación geográfica de una embarcación.

| Campo          | Tipo          | Descripción                           |
| -------------- | ------------- | ------------------------------------- |
| id             | UUID          | Identificador único (Primary Key)     |
| embarcacion_id | UUID          | Foreign Key a Embarcacion             |
| latitud        | DECIMAL(10,8) | Latitud en grados decimales           |
| longitud       | DECIMAL(11,8) | Longitud en grados decimales          |
| velocidad      | DECIMAL(5,2)  | Velocidad en nudos                    |
| rumbo          | INTEGER       | Rumbo en grados (0-360)               |
| timestamp      | TIMESTAMP     | Fecha y hora del registro de posición |
| created_at     | TIMESTAMP     | Fecha de creación del registro        |
| updated_at     | TIMESTAMP     | Fecha de última actualización         |

#### Zona

El modelo `Zona` define áreas marítimas.

| Campo       | Tipo         | Descripción                                    |
| ----------- | ------------ | ---------------------------------------------- |
| id          | UUID         | Identificador único (Primary Key)              |
| nombre      | VARCHAR(255) | Nombre de la zona                              |
| tipo        | VARCHAR(100) | Tipo (Reserva, Pesca, Navegación, Restringida) |
| descripcion | TEXT         | Descripción detallada                          |
| created_at  | TIMESTAMP    | Fecha de creación del registro                 |
| updated_at  | TIMESTAMP    | Fecha de última actualización                  |

#### Alerta

El modelo `Alerta` gestiona alertas asociadas a embarcaciones.

| Campo          | Tipo         | Descripción                            |
| -------------- | ------------ | -------------------------------------- |
| id             | UUID         | Identificador único (Primary Key)      |
| embarcacion_id | UUID         | Foreign Key a Embarcacion              |
| tipo           | VARCHAR(100) | Tipo (Colisión, Clima, Zona, Mecánica) |
| descripcion    | TEXT         | Descripción de la alerta               |
| fecha          | TIMESTAMP    | Fecha y hora de la alerta              |
| estado         | VARCHAR(50)  | Estado (Activa, Resuelta, Cancelada)   |
| created_at     | TIMESTAMP    | Fecha de creación del registro         |
| updated_at     | TIMESTAMP    | Fecha de última actualización          |

#### IncidenteSar

El modelo `IncidenteSar` registra incidentes de búsqueda y rescate.

| Campo          | Tipo          | Descripción                                  |
| -------------- | ------------- | -------------------------------------------- |
| id             | UUID          | Identificador único (Primary Key)            |
| embarcacion_id | UUID          | Foreign Key a Embarcacion (nullable)         |
| tipo_incidente | VARCHAR(100)  | Tipo (Hundimiento, Incendio, Colisión, etc.) |
| descripcion    | TEXT          | Descripción detallada                        |
| fecha_inicio   | TIMESTAMP     | Fecha y hora de inicio                       |
| fecha_fin      | TIMESTAMP     | Fecha y hora de finalización (nullable)      |
| estado         | VARCHAR(50)   | Estado (En curso, Resuelto, Cancelado)       |
| latitud        | DECIMAL(10,8) | Latitud del incidente                        |
| longitud       | DECIMAL(11,8) | Longitud del incidente                       |
| created_at     | TIMESTAMP     | Fecha de creación del registro               |
| updated_at     | TIMESTAMP     | Fecha de última actualización                |

### 5.3. Crear base de datos PostgreSQL

Antes de crear el proyecto Buffalo, cree la base de datos PostgreSQL.

```bash
# Conectar a PostgreSQL
$ sudo -u postgres psql

# Crear base de datos y usuario
postgres=# CREATE DATABASE maritime_development;
postgres=# CREATE DATABASE maritime_test;
postgres=# CREATE DATABASE maritime_production;
postgres=# CREATE USER maritime_user WITH PASSWORD 'maritime_password';
postgres=# GRANT ALL PRIVILEGES ON DATABASE maritime_development TO maritime_user;
postgres=# GRANT ALL PRIVILEGES ON DATABASE maritime_test TO maritime_user;
postgres=# GRANT ALL PRIVILEGES ON DATABASE maritime_production TO maritime_user;
postgres=# \q
```

### 5.4. Creando un proyecto Buffalo

Diríjase al directorio de trabajo:

```bash
# Ubicándose en el directorio de trabajo
$ cd $HOME/JuanHuamaniVasquez/iw/lab04/exercises/
```

Crear un nuevo proyecto Buffalo:

```bash
# Creando proyecto Buffalo con PostgreSQL
$ buffalo new mares-system --db-type postgres
$ cd mares-system
```

### 5.5. Configurar base de datos

Edite el archivo `database.yml` para configurar la conexión a PostgreSQL:

```bash
$ vim database.yml
```

**database.yml:**

```yaml
development:
  dialect: postgres
  database: maritime_development
  user: maritime_user
  password: maritime_password
  host: 127.0.0.1
  pool: 5

test:
  dialect: postgres
  database: maritime_test
  user: maritime_user
  password: maritime_password
  host: 127.0.0.1

production:
  dialect: postgres
  database: maritime_production
  user: maritime_user
  password: maritime_password
  host: 127.0.0.1
  pool: 25
```

### 5.6. Crear base de datos desde Buffalo

```bash
# Crear la base de datos
$ buffalo pop create -a
```

### 5.7. Creando Modelos

Buffalo utiliza el ORM Pop para trabajar con bases de datos. Generaremos los modelos usando el CLI de Buffalo.

#### 5.7.1. Crear modelo Embarcacion

```bash
# Generar modelo Embarcacion
$ buffalo pop generate model embarcacion nombre:string tipo:string bandera:string estado:string
```

Edite el modelo generado en `models/embarcacion.go`:

```bash
$ vim models/embarcacion.go
```

**models/embarcacion.go:**

```go
package models

import (
	"encoding/json"
	"time"

	"github.com/gobuffalo/pop/v6"
	"github.com/gobuffalo/validate/v3"
	"github.com/gobuffalo/validate/v3/validators"
	"github.com/gofrs/uuid"
)

// Embarcacion representa una embarcación en el sistema
type Embarcacion struct {
	ID        uuid.UUID `json:"id" db:"id"`
	Nombre    string    `json:"nombre" db:"nombre"`
	Tipo      string    `json:"tipo" db:"tipo"`
	Bandera   string    `json:"bandera" db:"bandera"`
	Estado    string    `json:"estado" db:"estado"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// String convierte el modelo a string
func (e Embarcacion) String() string {
	je, _ := json.Marshal(e)
	return string(je)
}

// Embarcaciones es un slice de Embarcacion
type Embarcaciones []Embarcacion

// String convierte el slice a string
func (e Embarcaciones) String() string {
	je, _ := json.Marshal(e)
	return string(je)
}

// Validate valida los campos de Embarcacion
func (e *Embarcacion) Validate(tx *pop.Connection) (*validate.Errors, error) {
	return validate.Validate(
		&validators.StringIsPresent{Field: e.Nombre, Name: "Nombre"},
		&validators.StringIsPresent{Field: e.Tipo, Name: "Tipo"},
		&validators.StringIsPresent{Field: e.Bandera, Name: "Bandera"},
		&validators.StringIsPresent{Field: e.Estado, Name: "Estado"},
		&validators.StringInclusion{
			Field: e.Tipo,
			Name:  "Tipo",
			List:  []string{"Pesquero", "Carga", "Pasajeros", "Naval"},
		},
		&validators.StringInclusion{
			Field: e.Estado,
			Name:  "Estado",
			List:  []string{"Activo", "Inactivo", "Mantenimiento"},
		},
	), nil
}

// ValidateCreate valida al crear
func (e *Embarcacion) ValidateCreate(tx *pop.Connection) (*validate.Errors, error) {
	return validate.NewErrors(), nil
}

// ValidateUpdate valida al actualizar
func (e *Embarcacion) ValidateUpdate(tx *pop.Connection) (*validate.Errors, error) {
	return validate.NewErrors(), nil
}
```

#### 5.7.2. Crear modelo Posicion

```bash
# Generar modelo Posicion
$ buffalo pop generate model posicion embarcacion_id:uuid latitud:float longitud:float velocidad:float rumbo:int timestamp:timestamp
```

Edite el modelo generado en `models/posicion.go`:

```bash
$ vim models/posicion.go
```

**models/posicion.go:**

```go
package models

import (
	"encoding/json"
	"time"

	"github.com/gobuffalo/pop/v6"
	"github.com/gobuffalo/validate/v3"
	"github.com/gobuffalo/validate/v3/validators"
	"github.com/gofrs/uuid"
)

// Posicion representa la ubicación de una embarcación
type Posicion struct {
	ID             uuid.UUID `json:"id" db:"id"`
	EmbarcacionID  uuid.UUID `json:"embarcacion_id" db:"embarcacion_id"`
	Latitud        float64   `json:"latitud" db:"latitud"`
	Longitud       float64   `json:"longitud" db:"longitud"`
	Velocidad      float64   `json:"velocidad" db:"velocidad"`
	Rumbo          int       `json:"rumbo" db:"rumbo"`
	Timestamp      time.Time `json:"timestamp" db:"timestamp"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
	Embarcacion    *Embarcacion `belongs_to:"embarcacion" fk_id:"embarcacion_id"`
}

// String convierte el modelo a string
func (p Posicion) String() string {
	jp, _ := json.Marshal(p)
	return string(jp)
}

// Posiciones es un slice de Posicion
type Posiciones []Posicion

// String convierte el slice a string
func (p Posiciones) String() string {
	jp, _ := json.Marshal(p)
	return string(jp)
}

// Validate valida los campos de Posicion
func (p *Posicion) Validate(tx *pop.Connection) (*validate.Errors, error) {
	return validate.Validate(
		&validators.UUIDIsPresent{Field: p.EmbarcacionID, Name: "EmbarcacionID"},
		&validators.IntIsPresent{Field: p.Rumbo, Name: "Rumbo"},
		&validators.IntIsLessThan{
			Field: p.Rumbo,
			Name:  "Rumbo",
			Compared: 361,
		},
		&validators.IntIsGreaterThan{
			Field: p.Rumbo,
			Name:  "Rumbo",
			Compared: -1,
		},
	), nil
}

// ValidateCreate valida al crear
func (p *Posicion) ValidateCreate(tx *pop.Connection) (*validate.Errors, error) {
	return validate.NewErrors(), nil
}

// ValidateUpdate valida al actualizar
func (p *Posicion) ValidateUpdate(tx *pop.Connection) (*validate.Errors, error) {
	return validate.NewErrors(), nil
}
```

#### 5.7.3. Crear modelo Zona

```bash
# Generar modelo Zona
$ buffalo pop generate model zona nombre:string tipo:string descripcion:text
```

Edite el modelo generado en `models/zona.go`:

```bash
$ vim models/zona.go
```

**models/zona.go:**

```go
package models

import (
	"encoding/json"
	"time"

	"github.com/gobuffalo/pop/v6"
	"github.com/gobuffalo/validate/v3"
	"github.com/gobuffalo/validate/v3/validators"
	"github.com/gofrs/uuid"
)

// Zona representa una zona marítima
type Zona struct {
	ID          uuid.UUID `json:"id" db:"id"`
	Nombre      string    `json:"nombre" db:"nombre"`
	Tipo        string    `json:"tipo" db:"tipo"`
	Descripcion string    `json:"descripcion" db:"descripcion"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// String convierte el modelo a string
func (z Zona) String() string {
	jz, _ := json.Marshal(z)
	return string(jz)
}

// Zonas es un slice de Zona
type Zonas []Zona

// String convierte el slice a string
func (z Zonas) String() string {
	jz, _ := json.Marshal(z)
	return string(jz)
}

// Validate valida los campos de Zona
func (z *Zona) Validate(tx *pop.Connection) (*validate.Errors, error) {
	return validate.Validate(
		&validators.StringIsPresent{Field: z.Nombre, Name: "Nombre"},
		&validators.StringIsPresent{Field: z.Tipo, Name: "Tipo"},
		&validators.StringInclusion{
			Field: z.Tipo,
			Name:  "Tipo",
			List:  []string{"Reserva", "Pesca", "Navegacion", "Restringida"},
		},
	), nil
}

// ValidateCreate valida al crear
func (z *Zona) ValidateCreate(tx *pop.Connection) (*validate.Errors, error) {
	return validate.NewErrors(), nil
}

// ValidateUpdate valida al actualizar
func (z *Zona) ValidateUpdate(tx *pop.Connection) (*validate.Errors, error) {
	return validate.NewErrors(), nil
}
```

#### 5.7.4. Crear modelo Alerta

```bash
# Generar modelo Alerta
$ buffalo pop generate model alerta embarcacion_id:uuid tipo:string descripcion:text fecha:timestamp estado:string
```

Edite el modelo generado en `models/alerta.go`:

```bash
$ vim models/alerta.go
```

**models/alerta.go:**

```go
package models

import (
	"encoding/json"
	"time"

	"github.com/gobuffalo/pop/v6"
	"github.com/gobuffalo/validate/v3"
	"github.com/gobuffalo/validate/v3/validators"
	"github.com/gofrs/uuid"
)

// Alerta representa una alerta del sistema
type Alerta struct {
	ID             uuid.UUID `json:"id" db:"id"`
	EmbarcacionID  uuid.UUID `json:"embarcacion_id" db:"embarcacion_id"`
	Tipo           string    `json:"tipo" db:"tipo"`
	Descripcion    string    `json:"descripcion" db:"descripcion"`
	Fecha          time.Time `json:"fecha" db:"fecha"`
	Estado         string    `json:"estado" db:"estado"`
	CreatedAt      time.Time `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time `json:"updated_at" db:"updated_at"`
	Embarcacion    *Embarcacion `belongs_to:"embarcacion" fk_id:"embarcacion_id"`
}

// String convierte el modelo a string
func (a Alerta) String() string {
	ja, _ := json.Marshal(a)
	return string(ja)
}

// Alertas es un slice de Alerta
type Alertas []Alerta

// String convierte el slice a string
func (a Alertas) String() string {
	ja, _ := json.Marshal(a)
	return string(ja)
}

// Validate valida los campos de Alerta
func (a *Alerta) Validate(tx *pop.Connection) (*validate.Errors, error) {
	return validate.Validate(
		&validators.UUIDIsPresent{Field: a.EmbarcacionID, Name: "EmbarcacionID"},
		&validators.StringIsPresent{Field: a.Tipo, Name: "Tipo"},
		&validators.StringIsPresent{Field: a.Estado, Name: "Estado"},
		&validators.StringInclusion{
			Field: a.Tipo,
			Name:  "Tipo",
			List:  []string{"Colision", "Clima", "Zona", "Mecanica"},
		},
		&validators.StringInclusion{
			Field: a.Estado,
			Name:  "Estado",
			List:  []string{"Activa", "Resuelta", "Cancelada"},
		},
	), nil
}

// ValidateCreate valida al crear
func (a *Alerta) ValidateCreate(tx *pop.Connection) (*validate.Errors, error) {
	return validate.NewErrors(), nil
}

// ValidateUpdate valida al actualizar
func (a *Alerta) ValidateUpdate(tx *pop.Connection) (*validate.Errors, error) {
	return validate.NewErrors(), nil
}
```

#### 5.7.5. Crear modelo IncidenteSar

```bash
# Generar modelo IncidenteSar
$ buffalo pop generate model incidente_sar embarcacion_id:nulls.UUID tipo_incidente:string descripcion:text fecha_inicio:timestamp fecha_fin:nulls.Time estado:string latitud:float longitud:float
```

Edite el modelo generado en `models/incidente_sar.go`:

```bash
$ vim models/incidente_sar.go
```

**models/incidente_sar.go:**

```go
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

// IncidenteSar representa un incidente de búsqueda y rescate
type IncidenteSar struct {
	ID             uuid.UUID    `json:"id" db:"id"`
	EmbarcacionID  nulls.UUID   `json:"embarcacion_id" db:"embarcacion_id"`
	TipoIncidente  string       `json:"tipo_incidente" db:"tipo_incidente"`
	Descripcion    string       `json:"descripcion" db:"descripcion"`
	FechaInicio    time.Time    `json:"fecha_inicio" db:"fecha_inicio"`
	FechaFin       nulls.Time   `json:"fecha_fin" db:"fecha_fin"`
	Estado         string       `json:"estado" db:"estado"`
	Latitud        float64      `json:"latitud" db:"latitud"`
	Longitud       float64      `json:"longitud" db:"longitud"`
	CreatedAt      time.Time    `json:"created_at" db:"created_at"`
	UpdatedAt      time.Time    `json:"updated_at" db:"updated_at"`
	Embarcacion    *Embarcacion `belongs_to:"embarcacion" fk_id:"embarcacion_id"`
}

// String convierte el modelo a string
func (i IncidenteSar) String() string {
	ji, _ := json.Marshal(i)
	return string(ji)
}

// IncidentesSar es un slice de IncidenteSar
type IncidentesSar []IncidenteSar

// String convierte el slice a string
func (i IncidentesSar) String() string {
	ji, _ := json.Marshal(i)
	return string(ji)
}

// Validate valida los campos de IncidenteSar
func (i *IncidenteSar) Validate(tx *pop.Connection) (*validate.Errors, error) {
	return validate.Validate(
		&validators.StringIsPresent{Field: i.TipoIncidente, Name: "TipoIncidente"},
		&validators.StringIsPresent{Field: i.Estado, Name: "Estado"},
		&validators.StringInclusion{
			Field: i.Estado,
			Name:  "Estado",
			List:  []string{"En curso", "Resuelto", "Cancelado"},
		},
	), nil
}

// ValidateCreate valida al crear
func (i *IncidenteSar) ValidateCreate(tx *pop.Connection) (*validate.Errors, error) {
	return validate.NewErrors(), nil
}

// ValidateUpdate valida al actualizar
func (i *IncidenteSar) ValidateUpdate(tx *pop.Connection) (*validate.Errors, error) {
	return validate.NewErrors(), nil
}
```

### 5.8. Ejecutar Migraciones

Las migraciones fueron generadas automáticamente al crear los modelos. Ahora ejecutamos las migraciones para crear las tablas en la base de datos.

```bash
# Ejecutar migraciones
$ buffalo pop migrate
```

### 5.9. Generar recursos completos (CRUD)

Buffalo puede generar automáticamente todo el código necesario para un CRUD completo.

#### 5.9.1. Generar recurso Embarcacion

```bash
# Generar recurso completo para Embarcacion
$ buffalo generate resource embarcacion nombre:string tipo:string bandera:string estado:string --skip-model
```

Este comando genera:

- Actions (controladores) en `actions/embarcaciones.go`
- Templates (vistas) en `templates/embarcaciones/`
- Rutas automáticas en `actions/app.go`

#### 5.9.2. Generar recurso Posicion

```bash
$ buffalo generate resource posicion embarcacion_id:uuid latitud:float longitud:float velocidad:float rumbo:int timestamp:timestamp --skip-model
```

#### 5.9.3. Generar recurso Zona

```bash
$ buffalo generate resource zona nombre:string tipo:string descripcion:text --skip-model
```

#### 5.9.4. Generar recurso Alerta

```bash
$ buffalo generate resource alerta embarcacion_id:uuid tipo:string descripcion:text fecha:timestamp estado:string --skip-model
```

#### 5.9.5. Generar recurso IncidenteSar

```bash
$ buffalo generate resource incidente_sar embarcacion_id:nulls.UUID tipo_incidente:string descripcion:text fecha_inicio:timestamp fecha_fin:nulls.Time estado:string latitud:float longitud:float --skip-model
```

### 5.10. Configurar las rutas

Edite el archivo `actions/app.go` para verificar las rutas generadas:

```bash
$ vim actions/app.go
```

**actions/app.go** (fragmento relevante):

```go
package actions

import (
	"github.com/gobuffalo/buffalo"
	"github.com/gobuffalo/envy"
	forcessl "github.com/gobuffalo/mw-forcessl"
	paramlogger "github.com/gobuffalo/mw-paramlogger"
	"github.com/unrolled/secure"

	"mares-system/models"

	"github.com/gobuffalo/buffalo-pop/v3/pop/popmw"
	csrf "github.com/gobuffalo/mw-csrf"
	i18n "github.com/gobuffalo/mw-i18n/v2"
	"github.com/gobuffalo/packr/v2"
)

// ENV is used to help switch settings based on where the
// application is being run. Default is "development".
var ENV = envy.Get("GO_ENV", "development")

var (
	app *buffalo.App
	T   *i18n.Translator
)

// App is where all routes and middleware for buffalo
// should be defined. This is the nerve center of your
// application.
func App() *buffalo.App {
	if app == nil {
		app = buffalo.New(buffalo.Options{
			Env:         ENV,
			SessionName: "_maritime_system_session",
		})

		// Automatically redirect to SSL
		app.Use(forceSSL())

		// Log request parameters (filters apply).
		app.Use(paramlogger.ParameterLogger)

		// Protect against CSRF attacks.
		app.Use(csrf.New)

		// Wraps each request in a transaction.
		app.Use(popmw.Transaction(models.DB))

		// Setup and use translations:
		app.Use(translations())

		app.GET("/", HomeHandler)

		// Rutas para Embarcaciones
		app.Resource("/embarcaciones", EmbarcacionesResource{})

		// Rutas para Posiciones
		app.Resource("/posiciones", PosicionesResource{})

		// Rutas para Zonas
		app.Resource("/zonas", ZonasResource{})

		// Rutas para Alertas
		app.Resource("/alertas", AlertasResource{})

		// Rutas para Incidentes SAR
		app.Resource("/incidente_sars", IncidenteSarsResource{})

		app.ServeFiles("/", http.Dir("../public"))
	}

	return app
}

// translations will load locale files, set up the translator `actions.T`,
// and will return a middleware to use to load the correct locale for each
// request.
func translations() buffalo.MiddlewareFunc {
	var err error
	if T, err = i18n.New(packr.New("app:locales", "../locales"), "en-US"); err != nil {
		app.Stop(err)
	}
	return T.Middleware()
}

// forceSSL will return a middleware that will redirect an incoming request
// if it is not HTTPS. "http://example.com" => "https://example.com".
func forceSSL() buffalo.MiddlewareFunc {
	return forcessl.Middleware(secure.Options{
		SSLRedirect:     ENV == "production",
		SSLProxyHeaders: map[string]string{"X-Forwarded-Proto": "https"},
	})
}
```

### 5.11. Personalizar el Home

Edite el handler del home para mostrar estadísticas:

```bash
$ vim actions/home.go
```

**actions/home.go:**

```go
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
```

### 5.12. Personalizar templates

#### 5.12.1. Template principal (Layout)

Edite el layout principal:

```bash
$ vim templates/application.html
```

**templates/application.html:**

```html
<!DOCTYPE html>
<html>
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <title>Sistema de Gestión de Embarcaciones</title>

    <%= stylesheetTag("application.css") %>
    <meta name="csrf-param" content="authenticity_token" />
    <meta name="csrf-token" content="<%= authenticity_token %>" />

    <style>
      * {
        margin: 0;
        padding: 0;
        box-sizing: border-box;
      }

      body {
        font-family: "Segoe UI", Tahoma, Geneva, Verdana, sans-serif;
        line-height: 1.6;
        color: #333;
        background-color: #f4f4f4;
      }

      .container {
        max-width: 1200px;
        margin: 0 auto;
        padding: 20px;
      }

      header {
        background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
        color: white;
        padding: 2rem 0;
        box-shadow: 0 2px 5px rgba(0, 0, 0, 0.1);
      }

      header h1 {
        margin-bottom: 0.5rem;
        text-align: center;
      }

      nav {
        background: #2c3e50;
        padding: 1rem 0;
      }

      nav ul {
        list-style: none;
        display: flex;
        justify-content: center;
        flex-wrap: wrap;
      }

      nav li {
        margin: 0 15px;
      }

      nav a {
        color: white;
        text-decoration: none;
        font-weight: 500;
        transition: color 0.3s;
      }

      nav a:hover {
        color: #3498db;
      }

      main {
        background: white;
        padding: 2rem;
        margin: 2rem 0;
        border-radius: 8px;
        box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
      }

      footer {
        background: #2c3e50;
        color: white;
        text-align: center;
        padding: 1rem 0;
        margin-top: 2rem;
      }

      table {
        width: 100%;
        border-collapse: collapse;
        margin: 20px 0;
      }

      th,
      td {
        padding: 12px;
        text-align: left;
        border-bottom: 1px solid #ddd;
      }

      th {
        background-color: #667eea;
        color: white;
        font-weight: bold;
      }

      tr:hover {
        background-color: #f5f5f5;
      }

      .btn {
        display: inline-block;
        padding: 8px 16px;
        margin: 4px 2px;
        border: none;
        border-radius: 4px;
        cursor: pointer;
        text-decoration: none;
        font-size: 14px;
        transition: all 0.3s;
      }

      .btn-primary {
        background-color: #667eea;
        color: white;
      }

      .btn-primary:hover {
        background-color: #5568d3;
      }

      .btn-success {
        background-color: #28a745;
        color: white;
      }

      .btn-danger {
        background-color: #dc3545;
        color: white;
      }

      .btn-warning {
        background-color: #ffc107;
        color: #333;
      }

      .badge {
        display: inline-block;
        padding: 0.25rem 0.75rem;
        border-radius: 12px;
        font-size: 0.875rem;
        font-weight: 600;
      }

      .badge-active {
        background: #d4edda;
        color: #155724;
      }

      .badge-inactive {
        background: #f8d7da;
        color: #721c24;
      }

      .badge-maintenance {
        background: #fff3cd;
        color: #856404;
      }

      .card {
        background: white;
        border-radius: 8px;
        padding: 1.5rem;
        margin-bottom: 1.5rem;
        box-shadow: 0 2px 5px rgba(0, 0, 0, 0.1);
      }

      .form-group {
        margin-bottom: 1rem;
      }

      .form-group label {
        display: block;
        margin-bottom: 0.5rem;
        font-weight: 500;
      }

      .form-group input,
      .form-group select,
      .form-group textarea {
        width: 100%;
        padding: 8px 12px;
        border: 1px solid #ddd;
        border-radius: 4px;
        font-size: 14px;
      }

      .alert {
        padding: 12px 20px;
        margin-bottom: 20px;
        border-radius: 4px;
      }

      .alert-success {
        background-color: #d4edda;
        color: #155724;
        border: 1px solid #c3e6cb;
      }

      .alert-danger {
        background-color: #f8d7da;
        color: #721c24;
        border: 1px solid #f5c6cb;
      }
    </style>
  </head>

  <body>
    <header>
      <div class="container">
        <h1>Sistema de Gestión de Embarcaciones</h1>
        <p>Sistema de monitoreo marítimo</p>
      </div>
    </header>

    <nav>
      <ul>
        <li><a href="/">Inicio</a></li>
        <li><a href="/embarcaciones">Embarcaciones</a></li>
        <li><a href="/posiciones">Posiciones</a></li>
        <li><a href="/zonas">Zonas</a></li>
        <li><a href="/alertas">Alertas</a></li>
        <li><a href="/incidente_sars">Incidentes SAR</a></li>
      </ul>
    </nav>

    <div class="container">
      <main><%= partial("flash.html") %> <%= yield %></main>
    </div>

    <footer>
      <div class="container">
        <p>
          &copy; 2025 Sistema de Gestión de Embarcaciones - Universidad La Salle
        </p>
      </div>
    </footer>

    <%= javascriptTag("application.js") %>
  </body>
</html>
```

#### 5.12.2. Template del Home

Edite el template del home:

```bash
$ vim templates/index.html
```

**templates/index.html:**

```html
<h1>Bienvenido al Sistema de Gestión Marítima</h1>

<p>Este sistema permite monitorear y gestionar:</p>

<ul>
  <li><strong>Embarcaciones</strong> registradas en el sistema</li>
  <li><strong>Posiciones</strong> en tiempo real de las embarcaciones</li>
  <li><strong>Zonas</strong> marítimas definidas</li>
  <li><strong>Alertas</strong> de seguridad y operacionales</li>
  <li><strong>Incidentes SAR</strong> (Búsqueda y Rescate)</li>
</ul>

<div class="card">
  <h2>Estadísticas del Sistema</h2>
  <ul>
    <li><strong>Total de Embarcaciones:</strong> <%= totalEmbarcaciones %></li>
    <li><strong>Total de Zonas:</strong> <%= totalZonas %></li>
    <li><strong>Alertas Activas:</strong> <%= alertasActivas %></li>
    <li><strong>Incidentes SAR en Curso:</strong> <%= incidentesEnCurso %></li>
  </ul>
</div>

<div class="card">
  <h2>Acciones Rápidas</h2>
  <a href="/embarcaciones/new" class="btn btn-primary">Nueva Embarcación</a>
  <a href="/alertas/new" class="btn btn-warning">Registrar Alerta</a>
  <a href="/incidente_sars/new" class="btn btn-danger"
    >Registrar Incidente SAR</a
  >
</div>
```

### 5.13. Personalizar template de lista de Embarcaciones

```bash
$ vim templates/embarcaciones/index.html
```

**templates/embarcaciones/index.html:**

```html
<div class="page-header">
  <h1>Embarcaciones Registradas</h1>
</div>

<a href="/embarcaciones/new" class="btn btn-primary">Nueva Embarcación</a>

<table>
  <thead>
    <tr>
      <th>Nombre</th>
      <th>Tipo</th>
      <th>Bandera</th>
      <th>Estado</th>
      <th>Fecha Creación</th>
      <th>Acciones</th>
    </tr>
  </thead>
  <tbody>
    <%= for (embarcacion) in embarcaciones { %>
    <tr>
      <td><strong><%= embarcacion.Nombre %></strong></td>
      <td><%= embarcacion.Tipo %></td>
      <td><%= embarcacion.Bandera %></td>
      <td>
        <%= if (embarcacion.Estado == "Activo") { %>
        <span class="badge badge-active"><%= embarcacion.Estado %></span>
        <% } else if (embarcacion.Estado == "Inactivo") { %>
        <span class="badge badge-inactive"><%= embarcacion.Estado %></span>
        <% } else { %>
        <span class="badge badge-maintenance"><%= embarcacion.Estado %></span>
        <% } %>
      </td>
      <td><%= embarcacion.CreatedAt.Format("02/01/2006") %></td>
      <td>
        <a href="/embarcaciones/<%= embarcacion.ID %>" class="btn btn-primary"
          >Ver</a
        >
        <a
          href="/embarcaciones/<%= embarcacion.ID %>/edit"
          class="btn btn-warning"
          >Editar</a
        >
      </td>
    </tr>
    <% } %>
  </tbody>
</table>
```

### 5.14. Crear datos de prueba (Seeds)

Cree un archivo de seeds para poblar la base de datos con datos de prueba:

```bash
$ vim grifts/db.go
```

**grifts/db.go:**

```go
package grifts

import (
	"mares-system/models"
	"time"

	"github.com/gobuffalo/grift/grift"
	"github.com/gofrs/uuid"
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
				EmbarcacionID: uuid.NullUUID{UUID: embarcaciones[4].ID, Valid: true},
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
```

### 5.15. Ejecutar seeds

```bash
# Ejecutar seeds
$ buffalo task db:seed
```

### 5.16. Ejecutar servidor de desarrollo

```bash
# Iniciar servidor Buffalo
$ buffalo dev
```

Acceda desde un navegador web a la dirección: `http://127.0.0.1:3000/`

### 5.17. Estructura del Proyecto Buffalo

```
mares_system/
├── actions/
│   ├── app.go
│   ├── home.go
│   ├── embarcaciones.go
│   ├── posiciones.go
│   ├── zonas.go
│   ├── alertas.go
│   └── incidente_sars.go
├── assets/
│   ├── css/
│   └── js/
├── grifts/
│   └── db.go
├── locales/
├── migrations/
│   ├── [timestamp]_create_embarcaciones.up.sql
│   ├── [timestamp]_create_posiciones.up.sql
│   ├── [timestamp]_create_zonas.up.sql
│   ├── [timestamp]_create_alertas.up.sql
│   └── [timestamp]_create_incidente_sars.up.sql
├── models/
│   ├── embarcacion.go
│   ├── posicion.go
│   ├── zona.go
│   ├── alerta.go
│   ├── incidente_sar.go
│   └── models.go
├── public/
├── templates/
│   ├── application.html
│   ├── index.html
│   ├── embarcaciones/
│   │   ├── index.html
│   │   ├── show.html
│   │   ├── new.html
│   │   └── edit.html
│   ├── posiciones/
│   ├── zonas/
│   ├── alertas/
│   └── incidente_sars/
├── .gitignore
├── database.yml
├── go.mod
├── go.sum
└── main.go
```

---

**© 2026 Universidad La Salle - Ingeniería de Software**
