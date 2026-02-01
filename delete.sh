#!/bin/bash
echo "🔍 正在查找并强制终止所有相关进程..."

# 杀前端
for keyword in "vite" "vue-cli-service" "npm.*dev"; do
  pids=$(ps aux | grep -E "$keyword" | grep -v grep | awk '{print $2}')
  if [ -n "$pids" ]; then
    echo "💀 Killing PIDs for '$keyword': $pids"
    kill -9 $pids
  fi
done

# 杀后端
pids=$(pgrep -f maintainer)
if [ -n "$pids" ]; then
  echo "💀 Killing maintainer PIDs: $pids"
  kill -9 $pids
fi

echo "✅ 清理完成！"
echo "🧪 请运行: curl -I http://localhost:3000 验证是否停止"