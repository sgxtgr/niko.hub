<template>
  <div class="landing-page">
    <!-- Жёлтые уголки по краям экрана -->
    <div class="corner corner-tl"></div>
    <div class="corner corner-tr"></div>
    <div class="corner corner-bl"></div>
    <div class="corner corner-br"></div>

    <main class="landing-container">
      <div class="landing-left">
        <h1 class="brand-title">NIKO.hub</h1>

        <p class="brand-subtitle">
          Система подготовки<br />
          к Национальным исследованиям<br />
          качества образования
        </p>

        <p class="team-caption">Команда разработки 3.1 “NIKO.hub”</p>

        <button class="btn-enter" @click="router.push('/login')">
          Войти
        </button>
      </div>

      <div class="landing-right">
        <!-- Крупный фирменный логотип-кольцо -->
        <div class="big-logo-ring" aria-hidden="true">
          <div class="big-logo-inner"></div>
          <div class="big-logo-notch"></div>
        </div>
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'

const router = useRouter()
</script>

<style scoped>
.landing-page {
  position: relative;
  min-height: 100vh;
  width: 100%;
  background: #ffffff;
  color: #111111;
  font-family: 'Inter', system-ui, -apple-system, sans-serif;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
}

/* Жёлтые треугольники в углах */
.corner {
  position: absolute;
  width: 34px;
  height: 34px;
  background: #fff200;
  border: 2px solid #111111;
}

.corner-tl {
  top: 24px;
  left: 24px;
  clip-path: polygon(0 0, 100% 0, 0 100%);
  border: none;
  background: #111111;
}
.corner-tl::after {
  content: '';
  position: absolute;
  inset: 2px;
  background: #fff200;
  clip-path: polygon(0 0, 88% 0, 0 88%);
}

.corner-tr {
  top: 24px;
  right: 24px;
  clip-path: polygon(0 0, 100% 0, 100% 100%);
  border: none;
  background: #111111;
}
.corner-tr::after {
  content: '';
  position: absolute;
  inset: 2px;
  background: #fff200;
  clip-path: polygon(12% 0, 100% 0, 100% 88%);
}

.corner-bl {
  bottom: 24px;
  left: 24px;
  clip-path: polygon(0 0, 0 100%, 100% 100%);
  border: none;
  background: #111111;
}
.corner-bl::after {
  content: '';
  position: absolute;
  inset: 2px;
  background: #fff200;
  clip-path: polygon(0 12%, 0 100%, 88% 100%);
}

.corner-br {
  bottom: 24px;
  right: 24px;
  clip-path: polygon(100% 0, 0 100%, 100% 100%);
  border: none;
  background: #111111;
}
.corner-br::after {
  content: '';
  position: absolute;
  inset: 2px;
  background: #fff200;
  clip-path: polygon(100% 12%, 12% 100%, 100% 100%);
}

/* Центральный контейнер */
.landing-container {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 80px;
  width: 100%;
  max-width: 1020px;
  padding: 40px 64px;
}

.landing-left {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
}

.brand-title {
  font-size: 72px;
  font-weight: 800;
  letter-spacing: -0.02em;
  line-height: 1;
  margin: 0 0 28px;
}

.brand-subtitle {
  font-size: 28px;
  line-height: 1.3;
  font-weight: 400;
  margin: 0 0 22px;
}

.team-caption {
  font-size: 16px;
  color: #6b6b6b;
  margin: 0 0 36px;
}

.btn-enter {
  background: #fff200;
  color: #111111;
  border: 1.5px solid #111111;
  border-radius: 8px;
  padding: 12px 36px;
  font-size: 24px;
  font-weight: 500;
  cursor: pointer;
  transition: transform 0.1s ease, background 0.15s ease;
}

.btn-enter:hover {
  background: #f5e600;
}

.btn-enter:active {
  transform: scale(0.98);
}

/* Большой логотип справа */
.big-logo-ring {
  position: relative;
  width: 260px;
  height: 260px;
  border-radius: 50%;
  background: linear-gradient(135deg, #7a7a7a 0%, #3a3a3a 100%);
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
}

.big-logo-inner {
  width: 164px;
  height: 164px;
  border-radius: 50%;
  background: #ffffff;
}

.big-logo-notch {
  position: absolute;
  top: 40px;
  right: 40px;
  width: 0;
  height: 0;
  border-left: 22px solid transparent;
  border-right: 22px solid transparent;
  border-bottom: 38px solid #ffffff;
  transform: rotate(45deg);
}

@media (max-width: 820px) {
  .landing-container {
    flex-direction: column;
    text-align: center;
    gap: 40px;
  }
  .landing-left {
    align-items: center;
  }
  .brand-title {
    font-size: 52px;
  }
}
</style>