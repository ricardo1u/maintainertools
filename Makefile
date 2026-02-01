# 隐藏所有命令回显
.SILENT:

# 默认目标
.DEFAULT_GOAL := help

# PID 文件路径（可按需修改）
MAINTAINER_PID = .maintainer.pid
DEV_SERVER_PID  = .dev.pid

# ———————— 构建 maintainer（Go 项目） ————————
.PHONY: build-maintainer
build-maintainer:
	@echo "📦 正在构建 maintainer..."
	@go build -o maintainer . > /dev/null 2>&1
	@echo "✅ maintainer 构建成功"

# ———————— 安装前端依赖 ————————
.PHONY: npm-install
npm-install:
	@echo "📥 正在安装前端依赖..."
	@npm install > /dev/null 2>&1
	@echo "✅ 前端依赖安装完成"

# ———————— 启动 maintainer（记录 PID） ————————
.PHONY: run
run:
	@echo "🚀 启动 maintainer..."
	@./maintainer > /dev/null 2>&1 & echo $! > $(MAINTAINER_PID)
	@echo "✅ maintainer 已在后台运行 (PID: $(cat $(MAINTAINER_PID)))"

# ———————— 启动开发服务器（记录 PID） ————————
.PHONY: dev
dev:
	@echo "🔥 启动开发服务器..."
	@npm run dev > /dev/null 2>&1 & echo $! > $(DEV_SERVER_PID)
	@echo "✅ 开发服务器已在后台运行 (PID: $(cat $(DEV_SERVER_PID)))"
# ———————— 一键安装并启动全部服务 ————————
.PHONY: install
install: build-maintainer npm-install run dev
	@echo ""
	@echo "🎉 一键启动完成！所有服务已在后台运行。"

# ———————— 停止所有服务（通过 PID 文件） ————————
.PHONY: stop
stop:
	./delete.sh

# ———————— 帮助信息 ————————
.PHONY: help
help:
	@echo "可用命令："
	@echo "  make install     - 一键构建、安装依赖并启动所有服务"
	@echo "  make run         - 仅启动 ./maintainer"
	@echo "  make dev         - 仅启动 npm run dev"
	@echo "  make build-maintainer - 重新编译 maintainer"
	@echo "  make npm-install - 重新安装前端依赖"
	@echo "  make stop        - 停止所有已启动的服务"