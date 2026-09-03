# competitor-intel

## System Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                      competitor-intel                        │
├─────────────────────────────────────────────────────────────┤
│                                                             │
│  ┌─────────────┐    ┌─────────────┐    ┌─────────────┐     │
│  │   Client     │───▶│   FastAPI   │───▶│  Services   │     │
│  │  (HTTP/REST) │    │   (8099)    │    │  (Business) │     │
│  └─────────────┘    └─────────────┘    └─────────────┘     │
│                              │                    │         │
│                              ▼                    ▼         │
│                       ┌─────────────┐    ┌─────────────┐   │
│                       │   SQLite    │    │  External   │   │
│                       │   (db)      │    │   APIs      │   │
│                       └─────────────┘    └─────────────┘   │
│                                                             │
└─────────────────────────────────────────────────────────────┘
```

## Tech Stack

| Layer | Technology |
|-------|------------|
| Language | Python 3.11+ |
| Framework | FastAPI |
| Server | Uvicorn |
| Database | SQLite |
| ORM | SQLAlchemy |
| Validation | Pydantic |
| AI | OpenAI API |
| Testing | pytest |
| Containerization | Docker |

## Design Decisions

- **FastAPI**: Async support, automatic OpenAPI docs, Pydantic validation
- **SQLite**: Lightweight storage for competitor data and intelligence
- **OpenAI Integration**: AI-powered analysis and summarization
- **Service Layer**: Separates intelligence logic from API routes
- **Scheduled Updates**: Configurable interval for data refresh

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