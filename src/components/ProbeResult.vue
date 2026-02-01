<!-- src/components/ProbeResult.vue -->
<template>
  <div v-if="results.length > 0" class="results">
    <h2>探测结果</h2>
    <div v-for="(item, index) in results" :key="item.url" class="result-item">
      <div class="url">{{ item.url }}</div>
      
      <!-- 状态 -->
      <div class="status" :class="{ success: item.success, failed: !item.success }">
        {{ item.success ? '✅ 正常' : '❌ 异常' }}
      </div>

      <!-- 耗时 & 时间戳 -->
      <div class="duration">耗时: {{ item.duration }} ms</div>
      <div class="timestamp">最后探测: {{ item.timestamp }}</div>

      <!-- ✅ 新增：证书有效期（仅 HTTPS 且有 tlstime 时显示） -->
      <div v-if="isHttps(item.url) && item.tlstime" class="cert-info">
        证书有效期: {{ item.tlstime }}
      </div>

      <!-- 错误信息 -->
      <div v-if="item.error" class="error">{{ item.error }}</div>
    </div>
  </div>
</template>

<script setup>
defineProps({
  results: {
    type: Array,
    required: true
  }
})

// 👇 新增：判断是否为 HTTPS URL
function isHttps(url) {
  return url.startsWith('https://')
}
</script>

<style scoped>
.results {
  margin-top: 20px;
}
.result-item {
  padding: 12px;
  margin-bottom: 10px;
  border: 1px solid #ddd;
  border-radius: 6px;
  background: white;
}
.url {
  font-weight: bold;
  word-break: break-all;
}
.status.success { color: green; }
.status.failed { color: red; }
.duration, .timestamp { 
  font-size: 0.9em; 
  color: #555; 
}
.cert-info {
  font-size: 0.9em;
  color: #4a5568;
  margin-top: 4px;
  display: flex;
  align-items: center;
}
.cert-info::before {
  content: "📜 ";
  margin-right: 4px;
}
.error { 
  color: red; 
  font-size: 0.9em; 
  margin-top: 4px; 
}
</style>