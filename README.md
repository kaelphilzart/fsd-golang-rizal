# System Monitoring Agent (`fsd-golang-rizal`)

Daemon ringan berbasis Golang untuk mengumpulkan metrik resource server Linux (`CPU`, `RAM`, `Disk`) dan mengirimkannya ke backend API (`fsd-laravel-rizal`).

## Konfigurasi Environment

Salin `.env.example` menjadi `.env` dan sesuaikan nilainya:

```bash
cp .env.example .env
```

## Menjalankan Secara Lokal / Sekali Jalan (`-mode=once`)

```bash
go mod tidy
go run . -mode=once
```

## Build & Setup sebagai `systemd` Service di Linux

1. **Build binary Linux (`amd64`):**
   ```bash
   GOOS=linux GOARCH=amd64 go build -o sysmon-agent .
   ```

2. **Deploy ke `/opt/sysmon-agent`:**
   ```bash
   sudo mkdir -p /opt/sysmon-agent
   sudo cp sysmon-agent /opt/sysmon-agent/
   sudo cp .env.example /opt/sysmon-agent/.env
   sudo nano /opt/sysmon-agent/.env
   ```

3. **Aktifkan `systemctl`:**
   ```bash
   sudo cp deploy/sysmon-agent.service /etc/systemd/system/sysmon-agent.service
   sudo systemctl daemon-reload
   sudo systemctl enable --now sysmon-agent
   sudo systemctl status sysmon-agent
   ```