HOSTS ?= root@clawview
_SELECTED_HOST := $(if $(HOST),$(HOST),\
	$(if $(word 2,$(HOSTS)),\
		$(shell bash -c 'PS3="Select host: "; select h in $(HOSTS); do echo $$h; break; done'),\
		$(HOSTS)))
HOST = $(_SELECTED_HOST)
REMOTE_DIR ?= /var/www/clawview
BINARY ?= clawview

.PHONY: frontend

production: frontend build

build:
	cd backend && GOOS=linux GOARCH=amd64 go build -v -o ../$(BINARY) ./cmd/server

frontend:
	cd frontend && npm install && npm run build

setup-service:
	@echo "Creating systemd service file..."
	@echo "[Unit]" > clawview.service
	@echo "Description=ClawView - OpenClaw Session Viewer" >> clawview.service
	@echo "After=network.target" >> clawview.service
	@echo "" >> clawview.service
	@echo "[Service]" >> clawview.service
	@echo "Type=simple" >> clawview.service
	@echo "User=root" >> clawview.service
	@echo "WorkingDirectory=$(REMOTE_DIR)" >> clawview.service
	@echo "ExecStart=$(REMOTE_DIR)/$(BINARY)" >> clawview.service
	@echo "Restart=on-failure" >> clawview.service
	@echo "Environment=\"JSONL_DIR=/root/.openclaw\"" >> clawview.service
	@echo "Environment=\"PORT=7878\"" >> clawview.service
	@echo "" >> clawview.service
	@echo "[Install]" >> clawview.service
	@echo "WantedBy=multi-user.target" >> clawview.service
	scp clawview.service $(HOST):/etc/systemd/system/
	rm clawview.service
	ssh $(HOST) "systemctl daemon-reload && systemctl enable clawview"
	@echo "Service installed and enabled!"

deploy:
	@file $(BINARY) | grep -q "ELF 64-bit" || (echo "Error: Not a Linux binary! Run 'make production' first!" && exit 1)
	ssh $(HOST) "mkdir -p $(REMOTE_DIR)/static"
	rsync -rlptvPz --chown=caddy:caddy $(BINARY) $(HOST):$(REMOTE_DIR)/
	rsync -rlptvPz --chown=caddy:caddy frontend/dist/ $(HOST):$(REMOTE_DIR)/static/
	ssh $(HOST) "systemctl restart clawview"

restart:
	ssh $(HOST) "systemctl restart clawview"

logs:
	ssh $(HOST) "journalctl -u clawview -f"

status:
	ssh $(HOST) "systemctl status clawview"

setup-caddy:
	@echo "Appending Caddy configuration..."
	@echo "" > caddy.conf
	@echo "clawview.example.com {" >> caddy.conf
	@echo "	handle /clawview-assets/* {" >> caddy.conf
	@echo "		root * $(REMOTE_DIR)/static" >> caddy.conf
	@echo "		uri strip_prefix /clawview-assets" >> caddy.conf
	@echo "		file_server" >> caddy.conf
	@echo "	}" >> caddy.conf
	@echo "	reverse_proxy localhost:7878" >> caddy.conf
	@echo "}" >> caddy.conf
	scp caddy.conf $(HOST):/tmp/
	rm caddy.conf
	ssh $(HOST) "cat /tmp/caddy.conf >> /etc/caddy/Caddyfile && rm /tmp/caddy.conf"
	ssh $(HOST) "systemctl reload caddy"
	@echo "Caddy configuration updated!"
