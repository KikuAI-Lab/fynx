# Installation

## Requirements

- Go 1.21 or higher (for building from source)
- Docker (for containerized deployment)

## From Source

### 1. Clone Repository

```bash
git clone https://github.com/fynx-ai/fynx.git
cd fynx
```

### 2. Build

```bash
# Build both server and CLI
make build

# Or build individually
go build -o bin/fynx-server ./cmd/fynx-server
go build -o bin/fynx ./cmd/fynx
```

### 3. Verify Installation

```bash
./bin/fynx version
./bin/fynx-server --help
```

## Using Docker

### Pull Image

```bash
docker pull ghcr.io/fynx-ai/fynx-server:latest
```

### Build Locally

```bash
docker build -t fynx-server:latest .
```

### Run Container

```bash
docker run -p 8080:8080 \
  -v ./packs:/packs \
  -e FYNX_PACKS_DIR=/packs \
  fynx-server:latest
```

## Using Homebrew (macOS)

```bash
# Coming soon
brew install fynx-ai/tap/fynx
```

## Binary Releases

Download pre-built binaries from [GitHub Releases](https://github.com/fynx-ai/fynx/releases):

| Platform | Architecture | Download |
|----------|--------------|----------|
| Linux | amd64 | `fynx-linux-amd64.tar.gz` |
| Linux | arm64 | `fynx-linux-arm64.tar.gz` |
| macOS | amd64 | `fynx-darwin-amd64.tar.gz` |
| macOS | arm64 | `fynx-darwin-arm64.tar.gz` |
| Windows | amd64 | `fynx-windows-amd64.zip` |

## First Run

### 1. Generate Signing Keys

```bash
./bin/fynx keygen --out keys/fynx
```

This creates:
- `keys/fynx.key` - Private key (keep secure!)
- `keys/fynx.pub` - Public key (distribute to servers)

### 2. Compile Example Packs

```bash
./bin/fynx pack build examples/packs/spam.yaml -o packs/spam --key keys/fynx.key
./bin/fynx pack build examples/packs/abuse.yaml -o packs/abuse --key keys/fynx.key
./bin/fynx pack build examples/packs/quality.yaml -o packs/quality --key keys/fynx.key
```

### 3. Start Server

```bash
FYNX_PACKS_DIR=./packs ./bin/fynx-server
```

### 4. Test

```bash
curl http://localhost:8080/health
# {"status":"ok"}

curl -X POST http://localhost:8080/v1/classify \
  -H "Content-Type: application/json" \
  -d '{"text": "Buy now! Limited offer!"}'
```

## Quick Demo

Run everything with one command:

```bash
make demo
```

This will:
1. Build server and CLI
2. Generate signing keys
3. Compile example packs
4. Start the server

## Next Steps

- [Quick Start Guide](./quickstart.md)
- [API Reference](./api-reference.md)
- [Configuration](./configuration.md)
