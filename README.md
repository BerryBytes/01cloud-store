# 01cloud-store

`01cloud-store` is a Go library that provides a single storage-facing API for platform metadata, workflow records, events, services, and related operational data across Firestore and MongoDB backends.

![Build](https://github.com/berrybytes/01cloud-store/actions/workflows/pre-commit.yaml/badge.svg)
![License](https://img.shields.io/badge/license-Apache--2.0-green)
![Go Version](https://img.shields.io/badge/go-1.13%2B-blue)

## Why this project exists

Applications that need to persist CI/CD workflow data, cluster activity, service records, or environment state often end up tightly coupled to a single database implementation. This package keeps that persistence layer behind a consistent interface so consumers can switch between Firestore and MongoDB with environment-driven configuration.

## Features

- Unified `StoreInterface` for Firestore and MongoDB backends
- Domain collections for CI workflows, cluster workflows, events, services, storage, cron jobs, release metadata, and more
- `fake` package for tests and local development
- Environment-based backend selection
- Apache 2.0 licensed and ready for community contributions

## Installation

### Prerequisites

- Go `1.13` or later
- One configured backend:
  - Firestore with access to a Google Cloud project
  - MongoDB with a reachable connection URI

### Add the dependency

```bash
go get github.com/berrybytes/01cloud-store@latest
```

## Quick start

The package loads configuration from environment variables using `.env` support out of the box. Copy the example file and set values for the backend you want to use.

```bash
cp .env.example .env
```

### Firestore configuration

```bash
export STORE_TYPE=firestore
export GCLOUD_PROJECT="your-gcp-project-id"
export GCLOUD_NAMESPACE="your-namespace"
```

### MongoDB configuration

```bash
export STORE_TYPE=mongo
export MONGO_URL="mongodb://localhost:27017"
export MONGO_DB="cloud_store"
```

### Example usage

```go
package main

import (
	"log"

	store "github.com/berrybytes/01cloud-store"
)

func main() {
	s := store.NewStore()

	workflow, err := s.CIWOrkflow().GetWorkflow("example-workflow")
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("workflow: %#v", workflow)
}
```

Note: the current public API includes legacy method names such as `CIWOrkflow()` and `ClusterWOrkflow()`. They are documented here as-is to reflect the current exported surface.

## Configuration

| Variable | Required | Description |
|---|---|---|
| `STORE_TYPE` | No | Backend selector: `firestore` by default, or `mongo` |
| `GCLOUD_PROJECT` | Firestore only | Google Cloud project ID used to initialize the Firestore client |
| `GCLOUD_NAMESPACE` | Firestore only | Namespace or tenant scope used by Firestore queries |
| `MONGO_URL` | Mongo only | MongoDB connection URI |
| `MONGO_DB` | Mongo only | MongoDB database name |

See [.env.example](.env.example) for a working template.

## Package layout

- `firestore/`: Firestore-backed implementations
- `mongodb/`: MongoDB-backed implementations
- `fake/`: in-memory and fake helpers for tests
- `model/`: shared domain models
- `constant/`: collection names and constants

## Development

### Run tests

```bash
go test ./...
```

### Run pre-commit checks

```bash
pip install pre-commit
pre-commit install
pre-commit run --all-files
```

To run a single hook:

```bash
pre-commit run gitleaks --all-files
```

## Community

- Contributing guide: [CONTRIBUTING.md](CONTRIBUTING.md)
- Code of conduct: [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md)
- Security policy: [SECURITY.md](SECURITY.md)
- Changelog: [CHANGELOG.md](CHANGELOG.md)

## License

This project is licensed under the Apache License 2.0. See [LICENSE](LICENSE).
