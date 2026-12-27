import time
from datetime import datetime, timezone
from kubernetes import client, config

history = []

def restart_app():
    now = time.time()
    recent = [t for t in history if now - t < 3600]
    if recent and now - recent[-1] < 300:
        return "skip: baru saja restart"
    if len(recent) >= 3:
        return "skip: sudah 3x sejam, cek manual"
    config.load_incluster_config()
    stamp = datetime.now(timezone.utc).isoformat()
    body = {"spec": {"template": {"metadata": {"annotations": {"ai-ops/restartedAt": stamp}}}}}
    client.AppsV1Api().patch_namespaced_deployment("ai-ops-app", "default", body)
    history[:] = recent + [now]
    return "app di-restart"
