# competitor-intel

API service for tracking and analyzing competitor intelligence with AI-powered insights.

## Quick Start

```bash
# Development
make dev

# Docker
make up

# View logs
make logs
```

## Features

- Competitor tracking and management
- AI-powered competitive analysis
- Automated intelligence collection
- Scheduled data refresh
- RESTful API with OpenAPI documentation

## API Endpoints

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Health check |
| GET | `/competitors` | List all competitors |
| GET | `/competitors/{id}` | Get competitor by ID |
| POST | `/competitors` | Add competitor to track |
| PUT | `/competitors/{id}` | Update competitor |
| DELETE | `/competitors/{id}` | Remove competitor |
| GET | `/intel` | Get latest intelligence |
| POST | `/intel/refresh` | Trigger intelligence refresh |
| GET | `/reports` | List reports |
| POST | `/reports/generate` | Generate report |

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `OPENAI_API_KEY` | OpenAI API key | - |
| `DATABASE_PATH` | SQLite database file path | `./data/intel.db` |
| `OUTPUT_DIR` | Output directory | `./output` |
| `SCHEDULER_INTERVAL_MINUTES` | Data refresh interval | `60` |
| `API_KEY` | Service API authentication key | - |

## Deployment

```bash
# Build and deploy with Docker Compose
make deploy

# Or manually
docker compose -f docker-compose.yml -f docker-compose.prod.yml up -d --build
```

## API Documentation

Once running, visit:
- Swagger UI: http://localhost:8099/docs
- ReDoc: http://localhost:8099/redoc