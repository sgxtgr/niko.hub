<template>
  <div class="results-page">
    <header class="top-bar">
      <div class="top-left">
        <div class="logo-ring" @click="router.push('/student')">
          <div class="logo-inner"></div>
          <div class="logo-notch"></div>
        </div>
        <button class="btn-back" @click="router.push('/student')">
          ← Главная
        </button>
      </div>

      <div class="user-profile">
        <span class="user-name">Фамилия Имя</span>
        <div class="user-avatar">👤</div>
      </div>
    </header>

    <main class="content">
      <div class="content-inner">
        <h1 class="page-title">Мои результаты</h1>

        <div class="results-table">
          <div class="table-head">
            <span>Дата</span>
            <span>Работа</span>
            <span>Статус</span>
            <span>Балл</span>
          </div>

          <div v-for="item in results" :key="item.id" class="table-row">
            <span class="cell-date">{{ item.date }}</span>
            <span>{{ item.title }}</span>
            <span>{{ item.status }}</span>
            <span>{{ item.score }}</span>
          </div>
        </div>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'

const router = useRouter()

const results = [
  { id: 1, date: '13.11.2026', title: 'Пробная работа НИКО', status: 'На проверке', score: '—' },
  { id: 2, date: '06.11.2026', title: 'Пробная работа НИКО', status: 'Проверена', score: '14 из 19' }
]
</script>

<style scoped>
.results-page {
  min-height: 100vh;
  background: #ffffff;
  color: #111111;
  font-family: 'Inter', system-ui, -apple-system, sans-serif;
}

.top-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 12px 24px;
  border-bottom: 1.5px solid #222222;
}

.top-left,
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
  display: flex;
  justify-content: center;
  padding: 48px 24px;
}

.content-inner {
  width: 100%;
  max-width: 780px;
}

.page-title {
  font-size: 32px;
  font-weight: 700;
  margin: 0 0 24px;
}

.table-head,
.table-row {
  display: grid;
  grid-template-columns: 160px 1fr 160px 140px;
  align-items: center;
  gap: 12px;
}

.table-head {
  font-size: 13px;
  color: #333333;
  padding: 0 12px 8px;
}

.table-row {
  background: #dcdac8;
  border-radius: 6px;
  margin-bottom: 8px;
  font-size: 15px;
  overflow: hidden;
}

.cell-date {
  background: #d0cebc;
  padding: 10px 14px;
  font-size: 18px;
  font-weight: 600;
}
</style>