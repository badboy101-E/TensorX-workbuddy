#!/bin/bash
# API Gateway 启动脚本

set -e

# 创建数据目录
mkdir -p data

# 设置环境变量（可根据需要修改）
export SERVER_PORT=${SERVER_PORT:-"8080"}
export GIN_MODE=${GIN_MODE:-"debug"}
export DB_PATH=${DB_PATH:-"./data/api-gateway.db"}
export JWT_SECRET=${JWT_SECRET:-"your-secret-key-change-in-production"}

# 启动服务
echo "🚀 启动 API Gateway..."
echo "   端口: $SERVER_PORT"
echo "   模式: $GIN_MODE"
echo "   数据库: $DB_PATH"
echo ""

./api-gateway
