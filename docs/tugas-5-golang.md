# fsd-laravel-rizal
## BUILD Project
1. go init 
2. create main ( function - function)


## DEPLOY Project

1. push github 
2. install depedency kebutuhan deploy di linux ( php, composer)
3. clone
4. go build -sysmon-agent
---
go build -o sysmon-agent .
chmod +x sysmon-agent
---

## Activasi
-- 
sudo nano /etc/systemd/system/sysmon-agent.service
---
[Unit]
Description=Sysmon Agent (CPU, RAM, Disk every 1m)
After=network.target nginx.service mariadb.service

[Service]
Type=simple
User=rizalf
WorkingDirectory=/home/rizalf/fsd-golang-rizal
Environment=API_ENDPOINT=http://127.0.0.1/api/metrics
Environment=API_TOKEN=fsd-rizal
Environment=NODE_ID=vps-gas-01
Environment=DISK_MOUNT_PATH=/
ExecStart=/home/rizalf/fsd-golang-rizal/sysmon-agent
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target


--
sudo systemctl daemon-reload
sudo systemctl enable --now sysmon-agent
--
sudo systemctl restart sysmon-agent