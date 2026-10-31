<script setup lang="ts">
import { RouterLink } from 'vue-router'
</script>

<template>
  <div class="page">
    <h1>Нет доступа</h1>
    <p>Ваша роль не допускает просмотра этого раздела. <RouterLink to="/">Вернуться на главную</RouterLink></p>
  </div>
</template>
