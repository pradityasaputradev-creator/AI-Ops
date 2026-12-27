<div align="center">

<img src="docs/logo.svg" alt="AI-Ops" width="300">

**Deteksi gangguan dan pemulihan otomatis untuk aplikasi di Kubernetes.**

![Go](https://img.shields.io/badge/Go-00ADD8?logo=go&logoColor=white)
![Python](https://img.shields.io/badge/Python-3.13-3776AB?logo=python&logoColor=white)
![Kubernetes](https://img.shields.io/badge/Kubernetes-k3d-326CE5?logo=kubernetes&logoColor=white)
![Prometheus](https://img.shields.io/badge/Prometheus-E6522C?logo=prometheus&logoColor=white)
![Status](https://img.shields.io/badge/status-dalam%20pengembangan-yellow)

</div>

Saat error aplikasi melonjak, Prometheus mendeteksinya, Alertmanager mengirim alarm, dan service `triage` me-restart aplikasi tanpa campur tangan manusia.

## Fitur

- **Deteksi otomatis:** alarm menyala jika ada lebih dari 3 error dalam 1 menit.
- **Self-healing:** rolling restart lewat Kubernetes API.
- **Pengaman:** jeda minimal 5 menit dan maksimal 3 restart per jam.
- **Izin minimal:** `triage` hanya boleh `patch` deployment `ai-ops-app`.

## Cara kerja

```mermaid
flowchart LR
    U([Pengguna]) --> A[App Go]
    A -- /metrics --> P[Prometheus]
    P -- alarm --> M[Alertmanager]
    M -- webhook --> T[Triage Python]
    T -- rolling restart --> A
```

## Mulai cepat

Butuh Docker, k3d, dan kubectl.

```bash
k3d cluster create ai-ops --agents 0
docker build -t ai-ops-app:v1 ./app
docker build -t ai-ops-triage:v2 ./triage
k3d image import ai-ops-app:v1 ai-ops-triage:v2 -c ai-ops
kubectl apply -f k8s/app.yaml -f k8s/triage.yaml -f k8s/monitoring/
```

## Demo

```bash
kubectl port-forward service/ai-ops-app 8080:8080
```

Buka `http://localhost:8080`, klik **Bikin error** minimal 5 kali, tunggu 30 detik, lalu jalankan `kubectl logs deployment/triage`:

```text
ALARM firing: AppErrorTinggi
AKSI: app di-restart
```

## Batasan

- Endpoint `/slow` belum punya aturan alarm.
- Riwayat restart disimpan di memori.
- Error pada demo ini disimulasikan.

## Roadmap

- [x] Aplikasi target di Kubernetes
- [x] Deteksi dengan Prometheus dan Alertmanager
- [x] Restart otomatis dengan batas percobaan
- [ ] Notifikasi Telegram atau Discord
- [ ] Ringkasan akar masalah dengan LLM
- [ ] Terraform drift detector


