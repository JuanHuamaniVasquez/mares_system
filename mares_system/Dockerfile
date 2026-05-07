# Usa una imagen oficial de Go
FROM golang:1.25

# Instala dependencias del sistema
RUN apt-get update && apt-get install -y \
    git \
    build-essential \
    curl \
    nodejs \
    npm \
    && rm -rf /var/lib/apt/lists/*

# Instala Buffalo CLI
RUN go install github.com/gobuffalo/cli/cmd/buffalo@v0.18.14

# Agrega GOPATH/bin al PATH
ENV PATH="/go/bin:${PATH}"

# Directorio de trabajo
WORKDIR /app

# Copia archivos del proyecto
COPY . .

# Descarga dependencias Go
RUN go mod tidy

# Expone el puerto típico de Buffalo
EXPOSE 3000

# Ejecuta Buffalo
CMD ["buffalo", "dev"]