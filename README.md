# 📱 Phone Compare API - Backend en Go

API REST para comparar teléfonos celulares desarrollada con **Gin** y **MongoDB**.

## 🚀 Características

- ✅ CRUD completo de teléfonos
- ✅ Comparación detallada entre dos teléfonos
- ✅ Base de datos MongoDB con características completas
- ✅ Estructura modular y escalable
- ✅ Endpoints listos para consumo desde Android/Kotlin

## 📋 Requisitos

- Go 1.18+
- MongoDB instalado y ejecutándose (local o remoto)

## ⚙️ Configuración

### 1. Variables de Entorno (Opcional)

```bash
# Windows PowerShell
$env:MONGODB_URI="mongodb://localhost:27017"
$env:DB_NAME="phone_compare"

# Linux/Mac
export MONGODB_URI="mongodb://localhost:27017"
export DB_NAME="phone_compare"
```

Si no defines las variables, usará:
- `MONGODB_URI`: `mongodb://localhost:27017`
- `DB_NAME`: `phone_compare`

### 2. Instalar Dependencias

```bash
go mod tidy
```

### 3. Ejecutar el Servidor

```bash
go run main.go
```

El servidor estará disponible en `http://localhost:8080`

## 📡 Endpoints

### Health Check
```
GET /health
```

### Teléfonos

#### Obtener todos los teléfonos
```
GET /phones
```

#### Obtener un teléfono por ID
```
GET /phones/:id
```

#### Crear un nuevo teléfono
```
POST /phones
Content-Type: application/json

{
  "brand": "Samsung",
  "model": "Galaxy S25",
  "price": 999.99,
  "battery": 5000,
  "camera": 200,
  "processor": "Snapdragon 8 Gen 4",
  "ram": 12,
  "storage": 256,
  "screen_size": 6.8,
  "resolution": "1440x3120",
  "os": "Android 15",
  "score": 9.5,
  "release_year": 2025,
  "image_url": "https://example.com/image.jpg"
}
```

#### Actualizar un teléfono
```
PUT /phones/:id
Content-Type: application/json

{
  "brand": "Samsung",
  "model": "Galaxy S25",
  "price": 899.99,
  ...
}
```

#### Eliminar un teléfono
```
DELETE /phones/:id
```

### Comparación

#### Comparar dos teléfonos
```
GET /phones/compare?id1={id1}&id2={id2}
```

Respuesta:
```json
{
  "phone1": { ... },
  "phone2": { ... },
  "category_winners": {
    "battery": "id1",
    "camera": "id2",
    "performance": "id1",
    "price": "id2",
    "ram": "id1",
    "storage": "id2",
    "screen": "id1"
  },
  "recommendation": "Samsung Galaxy S24 Ultra es más recomendable..."
}
```

## 📦 Estructura del Proyecto

```
repo_compare/
├── main.go                 # Punto de entrada
├── controllers/            # Controladores HTTP
│   └── phone_controller.go
├── models/                 # Modelos de datos
│   └── phone.go
├── services/               # Lógica de negocio
│   └── phone_service.go
├── repositories/           # Acceso a datos
│   └── phone_repository.go
├── database/               # Configuración de BD
│   └── database.go
├── routes/                 # Definición de rutas
│   └── routes.go
└── seed/                   # Datos iniciales
    └── seed.go
```

## 🔧 Modelo de Datos

El modelo `Phone` incluye:

- `id` (ObjectID de MongoDB)
- `brand` (marca)
- `model` (modelo)
- `price` (precio)
- `battery` (mAh)
- `camera` (MP)
- `processor` (procesador)
- `ram` (GB)
- `storage` (GB)
- `screen_size` (pulgadas)
- `resolution` (ej: "1440x3120")
- `os` (sistema operativo)
- `score` (puntuación general)
- `release_year` (año)
- `image_url` (URL de imagen)

## 🌐 Despliegue en Servidor

Para desplegar en un servidor y que tu app Android lo consuma:

1. **Desplegar el backend** en un VPS/Cloud (AWS, DigitalOcean, etc.)
2. **MongoDB en producción**: Usa MongoDB Atlas (gratis) o instálalo en el servidor
3. **Configurar variables de entorno**:
   ```bash
   MONGODB_URI="mongodb+srv://usuario:password@cluster.mongodb.net/"
   DB_NAME="phone_compare"
   ```
4. **URL en tu app Android**: Cambiar `http://localhost:8080` por `https://tu-dominio.com`

## 📝 Notas

- El seeder carga datos iniciales automáticamente solo si la colección está vacía
- Los IDs en MongoDB son ObjectIDs, no strings simples
- Para producción, ajusta CORS en `main.go` para permitir solo tu dominio

## 🔄 Migración a PostgreSQL (Futuro)

Si más adelante quieres cambiar a PostgreSQL, solo necesitas:
1. Cambiar el driver en `database/database.go`
2. Ajustar los tipos en `models/phone.go` (usar `uint` en lugar de `primitive.ObjectID`)
3. Actualizar las consultas en `repositories/phone_repository.go`

