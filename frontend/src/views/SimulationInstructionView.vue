<template>
  <div class="instruction-page">
    <header class="top-bar">
      <div class="top-left">
        <div class="logo-ring" @click="router.push('/student')">
          <div class="logo-inner"></div>
          <div class="logo-notch"></div>
        </div>
        <button class="btn-back" @click="router.push('/student')">
          ← На главную
        </button>
      </div>

      <div class="top-right">
        <button class="btn-results" @click="router.push('/student/results')">
          Мои результаты
        </button>
        <div class="user-profile">
          <span class="user-name">Фамилия Имя</span>
          <div class="user-avatar">👤</div>
        </div>
      </div>
    </header>

    <main class="content">
      <h1>Симуляция НИКО</h1>
      <p class="instruction-text">
        Работа состоит из трёх блоков. На каждый блок отводится до 20 минут.<br />
        После второго блока будет перерыв, после третьего — анкета.<br />
        Внутри блока можно пропускать вопросы и возвращаться к ним.<br />
        Когда время закончится, ответы отправятся автоматически.
      </p>
      <button class="btn-start" @click="startSimulation">
        Начать симуляцию
      </button>
    </main>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import { useTestStore } from '../stores/testStore'

const router = useRouter()
const store = useTestStore()

function startSimulation() {
  store.setMode('simulation')
  router.push('/test')
}
</script>

<style scoped>
.instruction-page {
  min-height: 100vh;
  background: #ffffff;
  color: #111111;
  font-family: 'Inter', system-ui, -apple-system, sans-serif;
  display: flex;
  flex-direction: column;
}

.top-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 24px;
  border-bottom: 1.5px solid #222222;
}

.top-left,
.top-right,
.user-profile {
  display: flex;
  align-items: center;
  gap: 14px;
}

.logo-ring {
  position: relative;
  width: 34px;
  height: 34px;
  border-radius: 50%;
  background: linear-gradient(135deg, #666666, #2b2b2b);
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
}

.logo-inner {
  width: 20px;
  height: 20px;
  border-radius: 50%;
  background: #ffffff;
}

.logo-notch {
  position: absolute;
  top: 5px;
  right: 5px;
  width: 0;
  height: 0;
  border-left: 5px solid transparent;
  border-right: 5px solid transparent;
  border-bottom: 8px solid #ffffff;
  transform: rotate(45deg);
}

.btn-back {
  background: #dfdcca;
  border: 1px solid #666666;
  border-radius: 6px;
  padding: 6px 16px;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
}

.btn-results {
  background: #f5f4ee;
  border: 1px solid #888888;
  border-radius: 6px;
  padding: 7px 18px;
  font-size: 14px;
  cursor: pointer;
}

.user-avatar {
  width: 34px;
  height: 34px;
  border-radius: 50%;
  background: #777777;
  color: #ffffff;
  display: flex;
  align-items: center;
  justify-content: center;
}

.content {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  padding-top: 72px;
  text-align: center;
}

.content h1 {
  font-size: 32px;
  font-weight: 700;
  margin: 0 0 24px;
}

.instruction-text {
  font-size: 15px;
  line-height: 1.55;
  margin: 0 0 36px;
}

.btn-start {
  background: #ceccb6;
  border: 1.5px solid #222222;
  border-radius: 6px;
  padding: 12px 44px;
  font-size: 18px;
  font-weight: 500;
  cursor: pointer;
}

.btn-start:hover {
  background: #c0beaa;
}
</style>