from fastapi import FastAPI, Request
from remediator import restart_app

app = FastAPI()

@app.post("/alert")
async def alert(request: Request):
    data = await request.json()
    for a in data.get("alerts", []):
        name = a["labels"]["alertname"]
        print(f"ALARM {a['status']}: {name}", flush=True)
        if a["status"] == "firing" and name == "AppErrorTinggi":
            print(f"AKSI: {restart_app()}", flush=True)
    return {"ok": True}
