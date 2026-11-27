<script setup lang="ts">
import { computed, nextTick, ref } from 'vue'
import {
  createInviteCode,
  loadDemoData,
  saveDemoData,
  type SchoolClass,
  type Submission,
  type TeacherData,
} from './demoData'

const data = ref(loadDemoData())
const section = ref<'classes' | 'queue'>('classes')
const classId = ref<string | null>(null)
const work = ref<Submission | null>(null)
const scores = ref<Record<string, number | null>>({})
const dialog = ref<HTMLDialogElement | null>(null)
const modal = ref<'create' | 'created' | 'remove'>('create')
const newClassName = ref('')
const newClassCode = ref('')
const copyButton = ref<HTMLButtonElement | null>(null)
const copyNotice = ref('')
const classNameError = ref('')
const removalId = ref('')
const notice = ref('')
const warning = ref('')

const selectedClass = computed(() => data.value.classes.find((item) => item.id === classId.value))
const members = computed(() =>
  data.value.students.filter((student) => selectedClass.value?.studentIds.includes(student.id)),
)
const pending = computed(() =>
  data.value.submissions.filter(
    (item) =>
      item.grade === null &&
      data.value.classes.some(
        (schoolClass) => schoolClass.id === item.classId && schoolClass.studentIds.includes(item.studentId),
      ),
  ),
)
const studentName = (id: string) => data.value.students.find((student) => student.id === id)?.name ?? ''
const className = (id: string) => data.value.classes.find((item) => item.id === id)?.name ?? ''
const total = computed(() => Object.values(scores.value).reduce<number>((sum, score) => sum + (score ?? 0), 0))
const maximum = (submission: Submission) =>
  submission.criteria.reduce((sum, criterion) => sum + criterion.levels.length - 1, 0)

function save(next: TeacherData, message: string) {
  warning.value = ''
  try {
    saveDemoData(next)
  } catch {
    warning.value = 'Браузер не сохранил данные. После перезагрузки изменения пропадут.'
  }
  data.value = next
  notice.value = message
}

async function focusTitle() {
  await nextTick()
  document.getElementById('page-title')?.focus()
}

function navigate(target: 'classes' | 'queue', id: string | null = null) {
  section.value = target
  classId.value = id
  work.value = null
  notice.value = ''
  void focusTitle()
}

async function showNewClass() {
  modal.value = 'create'
  newClassName.value = ''
  classNameError.value = ''
  copyNotice.value = ''
  await nextTick()
  dialog.value?.showModal()
}

async function addClass() {
  const name = newClassName.value.trim().replace(/\s+/g, ' ').toLocaleUpperCase('ru')
  if (!name || data.value.classes.some((item) => item.name === name)) {
    classNameError.value = name ? 'Класс с таким названием уже есть.' : 'Введите название класса.'
    document.getElementById('class-name')?.focus()
    return
  }

  const inviteCode = createInviteCode(data.value.classes)
  const newClass = { id: inviteCode, name, inviteCode, studentIds: [] }
  save({ ...data.value, classes: [...data.value.classes, newClass] }, '')
  newClassName.value = name
  newClassCode.value = inviteCode
  modal.value = 'created'
  await nextTick()
  copyButton.value?.focus()
}

async function copyCode(code: string) {
  let message: string
  try {
    await navigator.clipboard.writeText(code)
    message = `Код ${code} скопирован.`
  } catch {
    message = `Не удалось скопировать. Выделите код ${code} и скопируйте вручную.`
  }
  if (dialog.value?.open && modal.value === 'created') {
    copyNotice.value = message
  } else {
    notice.value = message
  }
}

async function showRemoval(studentId: string) {
  modal.value = 'remove'
  removalId.value = studentId
  await nextTick()
  dialog.value?.showModal()
}

function removeStudent() {
  const currentClass = selectedClass.value
  if (!currentClass?.studentIds.includes(removalId.value)) return

  const classes = data.value.classes.map((item) =>
    item.id === currentClass.id
      ? { ...item, studentIds: item.studentIds.filter((id) => id !== removalId.value) }
      : item,
  )
  dialog.value?.close()
  save({ ...data.value, classes }, 'Ученик исключён из класса.')
  void focusTitle()
}

function scoreLabel(schoolClass: SchoolClass, studentId: string) {
  const submission = data.value.submissions.find(
    (item) => item.classId === schoolClass.id && item.studentId === studentId,
  )
  if (!submission) return 'Работ пока нет'
  if (!submission.grade) return 'На проверке'

  const score = Object.values(submission.grade).reduce((sum, value) => sum + value, 0)
  return `${score} из ${maximum(submission)}`
}

function openReview(submission: Submission) {
  scores.value = Object.fromEntries(submission.criteria.map((criterion) => [criterion.id, null]))
  notice.value = ''
  work.value = submission
  void focusTitle()
}

function saveReview() {
  const submission = work.value
  if (!submission) return

  const grade: Record<string, number> = {}
  for (const criterion of submission.criteria) {
    const score = scores.value[criterion.id]
    if (score == null || !Number.isInteger(score) || score < 0 || score >= criterion.levels.length) return
    grade[criterion.id] = score
  }

  const submissions = data.value.submissions.map((item) =>
    item.id === submission.id ? { ...item, grade } : item,
  )
  const message = `Оценка сохранена: ${total.value} из ${maximum(submission)}.`
  work.value = null
  save({ ...data.value, submissions }, message)
  void focusTitle()
}
</script>

<template>
  <a class="skip-link" href="#main">К содержанию</a>
  <header class="site-header">
    <div class="header-content">
      <div class="header-navigation">
        <span class="wordmark"><span class="brand-mark" aria-hidden="true"></span>NIKO.hub</span>
        <button v-if="work" class="button" type="button" @click="navigate(section, classId)">
          ← К работам на проверку
        </button>
        <button v-else-if="selectedClass" class="button" type="button" @click="navigate('classes')">
          ← Мои классы
        </button>
      </div>
      <span class="account">Учитель <span class="avatar" aria-hidden="true"></span></span>
    </div>
  </header>

  <main id="main" class="page" :class="{ 'review-page': work }" tabindex="-1">
    <p class="status" role="status" :class="{ 'has-message': notice }">{{ notice }}</p>
    <p v-if="warning" class="warning" role="alert">{{ warning }}</p>

    <template v-if="work">
      <h1 id="page-title" tabindex="-1">Проверка работы</h1>
      <p class="subtitle">{{ studentName(work.studentId) }} · {{ className(work.classId) }} класс</p>

      <form class="review-layout" @submit.prevent="saveReview">
        <section class="review-panel" aria-labelledby="assignment-title">
          <h2 id="assignment-title">{{ work.title }}</h2>
          <p>{{ work.prompt }}</p>
          <h3>Ответ ученика</h3>
          <p class="student-answer">{{ work.answer }}</p>
        </section>

        <section class="review-panel" aria-labelledby="criteria-title">
          <h2 id="criteria-title">Критерии оценивания</h2>
          <fieldset v-for="criterion in work.criteria" :key="criterion.id">
            <legend>{{ criterion.title }}</legend>
            <dl class="rubric" :id="`rubric-${criterion.id}`">
              <div v-for="(level, points) in criterion.levels" :key="points">
                <dt>{{ points }}</dt>
                <dd>{{ level }}</dd>
              </div>
            </dl>
            <label class="score-label" :for="`score-${criterion.id}`">
              Балл за критерий «{{ criterion.title }}»
            </label>
            <select
              :id="`score-${criterion.id}`"
              v-model="scores[criterion.id]"
              :aria-describedby="`rubric-${criterion.id}`"
              required
            >
              <option :value="null" disabled>Выберите балл</option>
              <option v-for="(_, points) in criterion.levels" :key="points" :value="points">
                {{ points }}
              </option>
            </select>
          </fieldset>

          <div class="review-actions">
            <p class="total">Итого: {{ total }} из {{ maximum(work) }}</p>
            <button class="button button-primary" type="submit">Сохранить оценку</button>
          </div>
        </section>
      </form>
    </template>

    <template v-else-if="selectedClass">
      <div class="page-heading">
        <h1 id="page-title" tabindex="-1">{{ selectedClass.name }} класс</h1>
        <div class="invite">
          <span>Код класса</span>
          <code>{{ selectedClass.inviteCode }}</code>
          <button class="button" type="button" @click="copyCode(selectedClass.inviteCode)">
            Скопировать
          </button>
        </div>
      </div>
      <h2>Ученики</h2>
      <div v-if="members.length" class="table-frame">
        <table aria-label="Ученики класса">
          <thead>
            <tr><th scope="col">Ученик</th><th scope="col">Результат</th><th scope="col">Действия</th></tr>
          </thead>
          <tbody>
            <tr v-for="student in members" :key="student.id">
              <th scope="row">{{ student.name }}</th>
              <td>{{ scoreLabel(selectedClass, student.id) }}</td>
              <td>
                <button
                  class="button button-danger"
                  type="button"
                  :aria-label="`Удалить из класса: ${student.name}`"
                  @click="showRemoval(student.id)"
                >
                  Удалить из класса
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <p v-else class="empty">В классе пока нет учеников. Передайте им код для вступления.</p>
    </template>

    <template v-else>
      <div class="section-header">
        <nav class="section-nav" aria-label="Разделы кабинета учителя">
          <button
            class="section-link"
            type="button"
            :aria-current="section === 'classes' ? 'page' : undefined"
            @click="navigate('classes')"
          >
            Мои классы
          </button>
          <button
            class="section-link"
            type="button"
            :aria-current="section === 'queue' ? 'page' : undefined"
            @click="navigate('queue')"
          >
            На проверку
          </button>
        </nav>
        <button class="button button-primary" type="button" @click="showNewClass">
          <span aria-hidden="true">+</span> Создать класс
        </button>
      </div>

      <template v-if="section === 'classes'">
        <h1 id="page-title" class="visually-hidden" tabindex="-1">Мои классы</h1>
        <div class="table-frame class-overview">
          <table aria-label="Мои классы">
            <thead>
              <tr>
                <th scope="col">Класс</th>
                <th scope="col">Ученики</th>
                <th scope="col">Работы на проверку</th>
                <th scope="col"><span class="visually-hidden">Действия</span></th>
                <th scope="col">Код класса</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="schoolClass in data.classes" :key="schoolClass.id">
                <th scope="row">{{ schoolClass.name }}</th>
                <td>{{ schoolClass.studentIds.length }}</td>
                <td>{{ pending.filter((item) => item.classId === schoolClass.id).length }}</td>
                <td>
                  <button
                    class="button"
                    type="button"
                    :aria-label="`Открыть класс ${schoolClass.name}`"
                    @click="navigate('classes', schoolClass.id)"
                  >
                    Открыть класс
                  </button>
                </td>
                <td>
                  <div class="invite">
                    <code>{{ schoolClass.inviteCode }}</code>
                    <button
                      class="button"
                      type="button"
                      :aria-label="`Скопировать код класса ${schoolClass.name}`"
                      @click="copyCode(schoolClass.inviteCode)"
                    >
                      Скопировать
                    </button>
                  </div>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </template>
      <template v-else>
        <h1 id="page-title" class="visually-hidden" tabindex="-1">Работы на проверку</h1>
        <div v-if="pending.length" class="table-frame">
          <table aria-label="Работы на проверку">
            <thead>
              <tr>
                <th scope="col">Задание</th><th scope="col">Ученик</th>
                <th scope="col">Класс</th><th scope="col">Действия</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="submission in pending" :key="submission.id">
                <th scope="row">{{ submission.title }}</th>
                <td>{{ studentName(submission.studentId) }}</td>
                <td>{{ className(submission.classId) }}</td>
                <td>
                  <button
                    class="button button-primary"
                    type="button"
                    :aria-label="`Проверить работу «${submission.title}»`"
                    @click="openReview(submission)"
                  >
                    Проверить
                  </button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <p v-else class="empty">Все работы проверены.</p>
      </template>
    </template>

    <p class="demo-note">Демонстрационные данные хранятся в этом браузере.</p>
  </main>

  <dialog ref="dialog" aria-labelledby="dialog-title">
    <form v-if="modal === 'create'" @submit.prevent="addClass">
      <h2 id="dialog-title">Создать класс</h2>
      <label for="class-name">Название класса</label>
      <input
        id="class-name"
        v-model="newClassName"
        autocomplete="off"
        placeholder="Например, 6Г"
        maxlength="30"
        required
        autofocus
        :aria-invalid="classNameError ? 'true' : undefined"
        :aria-describedby="classNameError ? 'class-name-error' : undefined"
        @input="classNameError = ''"
      />
      <p class="dialog-hint">После создания класса вы получите код, которым можно поделиться с учениками.</p>
      <p v-if="classNameError" id="class-name-error" class="warning" role="alert">{{ classNameError }}</p>
      <div class="dialog-actions">
        <button class="button" type="button" @click="dialog?.close()">Отмена</button>
        <button class="button button-primary" type="submit">Создать и получить код</button>
      </div>
    </form>
    <div v-else-if="modal === 'created'">
      <h2 id="dialog-title">Класс «{{ newClassName }}» создан</h2>
      <p>Скопируйте код класса для учеников.</p>
      <div class="invite issued-code">
        <code>{{ newClassCode }}</code>
        <button ref="copyButton" class="button button-primary" type="button" @click="copyCode(newClassCode)">
          Скопировать код
        </button>
      </div>
      <p class="status" role="status" :class="{ 'has-message': copyNotice }">{{ copyNotice }}</p>
      <p v-if="warning" class="warning" role="alert">{{ warning }}</p>
      <div class="dialog-actions">
        <button class="button" type="button" @click="dialog?.close()">Готово</button>
      </div>
    </div>
    <form v-else @submit.prevent="removeStudent">
      <h2 id="dialog-title">Удалить ученика из класса?</h2>
      <p>
        Ученик {{ studentName(removalId) }} будет исключён из класса {{ selectedClass?.name }}.
        Результаты его прошлых работ сохранятся.
      </p>
      <div class="dialog-actions">
        <button class="button" type="button" autofocus @click="dialog?.close()">Отмена</button>
        <button class="button button-danger" type="submit">Подтвердить удаление</button>
      </div>
    </form>
  </dialog>
</template>
