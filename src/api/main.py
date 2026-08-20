
from fastapi import FastAPI, HTTPException, BackgroundTasks
from fastapi.middleware.cors import CORSMiddleware
from pydantic import BaseModel
import sqlite3, os, uuid, requests
from datetime import datetime
from pathlib import Path

app = FastAPI(title="Competitor Intel API", version="1.0.0")
app.add_middleware(CORSMiddleware, allow_origins=["*"], allow_methods=["*"], allow_headers=["*"])

DATABASE_PATH = os.getenv("DATABASE_PATH", "/app/data/intel.db")
Path(DATABASE_PATH).parent.mkdir(parents=True, exist_ok=True)

def init_db():
    conn = sqlite3.connect(DATABASE_PATH)
    c = conn.cursor()
    c.execute("CREATE TABLE IF NOT EXISTS competitors (id TEXT PRIMARY KEY, name TEXT, website TEXT, created_at TEXT)")
    c.execute("CREATE TABLE IF NOT EXISTS clients (id TEXT PRIMARY KEY, name TEXT, created_at TEXT)")
    c.execute("CREATE TABLE IF NOT EXISTS monitored_changes (id TEXT PRIMARY KEY, competitor_id TEXT, change_type TEXT, description TEXT, detected_at TEXT)")
    c.execute("CREATE TABLE IF NOT EXISTS reports (id TEXT PRIMARY KEY, client_id TEXT, content TEXT, created_at TEXT)")
    conn.commit(); conn.close()

def get_db():
    conn = sqlite3.connect(DATABASE_PATH); conn.row_factory = sqlite3.Row; return conn

class CompetitorReq(BaseModel):
    name: str
    website: str = ""

class ClientReq(BaseModel):
    name: str

@app.get("/health")
async def health(): return {"status": "healthy"}

@app.get("/")
async def root(): return {"service": "Competitor Intel API", "version": "1.0.0"}

@app.post("/competitors")
async def add_competitor(req: CompetitorReq):
    cid = str(uuid.uuid4())
    conn = get_db()
    c = conn.cursor()
    c.execute("INSERT INTO competitors (id,name,website,created_at) VALUES (?,?,?,?)",
        (cid, req.name, req.website, datetime.utcnow().isoformat()))
    conn.commit(); conn.close()
    return {"competitor_id": cid, "message": f"Tracking {req.name}"}

@app.get("/competitors")
async def list_competitors():
    conn = get_db()
    comps = [dict(r) for r in conn.execute("SELECT * FROM competitors ORDER BY created_at DESC").fetchall()]
    conn.close(); return {"competitors": comps}

@app.post("/clients")
async def add_client(req: ClientReq):
    cid = str(uuid.uuid4())
    conn = get_db()
    c = conn.cursor()
    c.execute("INSERT INTO clients (id,name,created_at) VALUES (?,?,?)",
        (cid, req.name, datetime.utcnow().isoformat()))
    conn.commit(); conn.close()
    return {"client_id": cid}

@app.get("/clients")
async def list_clients():
    conn = get_db()
    clients = [dict(r) for r in conn.execute("SELECT * FROM clients ORDER BY created_at DESC").fetchall()]
    conn.close(); return {"clients": clients}

@app.get("/clients/{cid}/reports")
async def get_reports(cid: str):
    conn = get_db()
    reports = [dict(r) for r in conn.execute("SELECT * FROM reports WHERE client_id=? ORDER BY created_at DESC", (cid,)).fetchall()]
    conn.close(); return {"reports": reports}

@app.post("/reports")
async def create_report(cid: str):
    conn = get_db()
    c = conn.cursor()
    c.execute("SELECT COUNT(*) FROM competitors")
    comp_count = c.fetchone()[0]
    c.execute("SELECT COUNT(*) FROM monitored_changes")
    change_count = c.fetchone()[0]
    content = f"""# Competitor Intelligence Report
Generated: {datetime.utcnow().strftime("%Y-%m-%d %H:%M UTC")}

## Summary
- Competitors tracked: {comp_count}
- Changes detected this period: {change_count}

## Key Findings
- No significant changes detected this period.
- Recommend increasing monitoring frequency for faster detection.

## Recommendations
1. Add more competitors for broader coverage
2. Set up Slack alerts for real-time notifications
3. Schedule weekly report delivery
"""
    rid = str(uuid.uuid4())
    c.execute("INSERT INTO reports (id,client_id,content,created_at) VALUES (?,?,?,?)",
        (rid, cid, content, datetime.utcnow().isoformat()))
    conn.commit(); conn.close()
    return {"report_id": rid, "content": content}

@app.get("/competitors/{cid}/changes")
async def get_changes(cid: str):
    conn = get_db()
    changes = [dict(r) for r in conn.execute("SELECT * FROM monitored_changes WHERE competitor_id=? ORDER BY detected_at DESC", (cid,)).fetchall()]
    conn.close(); return {"changes": changes}

@app.on_event("startup")
async def startup(): init_db()
