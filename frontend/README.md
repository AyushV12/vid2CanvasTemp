# For Local Development

## Playwright browser tests

See the [Playwright module](../playwright/README.md) for the repository catalog, static page checks and workflow tests.

## Frontend Setup

### Go to frontend directory

```bash
cd frontend
```

### Make the following changes in Common.js

#### For local Dev
```javascript
// const API_ADDRESS = "https://test02.cognivea.com/dzi"
const API_ADDRESS = "http://localhost:8081"
```

#### For live Prod
```javascript
const API_ADDRESS = "https://test02.cognivea.com/dzi"
// const API_ADDRESS = "http://localhost:8081"
```

### Make the following changes in package.json

#### For local Dev
```json
"homepage": "/"
```

#### For live Prod
```json
"homepage": "/dzi"
```

### Create build

```bash
npm run build
```

## Backend Setup

### Go to backend directory

```bash
cd backend
```

### Check Installer Mode in dzi.go

#### For Installer build
```go
INSTALLER_MODE = true
```

#### For Normal build
```go
INSTALLER_MODE = false
```

### Create build

#### For linux build
```bash
SET GOOS=linux
go build -o dzi-server .\cmd\main.go
```

#### For windows build
```bash
SET GOOS=
go build -o t.exe .\cmd\main.go
```
