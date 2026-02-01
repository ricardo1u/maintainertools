<!-- src/App.vue -->
<template>
  <div class="app">
    <h1>🌐 远程服务可用性遥测工具</h1>

    <div class="input-area">
      <textarea
        v-model="urls"
        placeholder="请输入要检测的 URL，每行一个（支持 https/http）&#10;例如：&#10;https://api.example.com/health&#10;http://192.168.1.10:8080/status"
        rows="8"
        cols="60"
        :disabled="isRunning" <!-- 检测中时禁止编辑 -->
      ></textarea>
      <br />

      <!-- 动态按钮 -->
      <button v-if="!isRunning" @click="startProbing" :disabled="!urls.trim()">
        开始检测
      </button>
      <button v-else @click="stopProbing">
        停止检测
      </button>

      <button @click="clearResults" :disabled="isRunning">清空结果</button>

      <span v-if="isRunning" style="margin-left: 12px; color: #28a745;">
        🔄 实时检测中...
      </span>
    </div>

    <ProbeResult :results="results" />
  </div>
  
</template>

<script setup>
import { useProbe } from './composables/useProbe'
import ProbeResult from './components/ProbeResult.vue'

const { urls, results, isRunning, startProbing, stopProbing, clearResults } = useProbe()
</script>

<style scoped>
/* 保持你的原有样式 */
body {
  font-family: Arial, sans-serif;
  padding: 20px;
  background-color: #f9f9f9;
}
.app {
  max-width: 1000px;
  margin: 0 auto;
}
.input-area textarea {
  width: 100%;
  padding: 8px;
  margin-bottom: 12px;
  border: 1px solid #ccc;
  border-radius: 4px;
}
button {
  padding: 6px 12px;
  margin-right: 8px;
  border: none;
  border-radius: 4px;
  background: #007bff;
  color: white;
  cursor: pointer;
}
button:disabled {
  background: #ccc;
  cursor: not-allowed;
}
</style>
