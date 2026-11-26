interface Student {
  id: string
  name: string
}

export interface SchoolClass {
  id: string
  name: string
  inviteCode: string
  studentIds: string[]
}

interface Criterion {
  id: string
  title: string
  levels: string[]
}

export interface Submission {
  id: string
  classId: string
  studentId: string
  title: string
  prompt: string
  answer: string
  criteria: Criterion[]
  grade: Record<string, number> | null
}

export interface TeacherData {
  classes: SchoolClass[]
  students: Student[]
  submissions: Submission[]
}

const storageKey = 'niko-hub.teacher-demo.v1'
const inviteAlphabet = 'ABCDEFGHJKLMNPQRSTUVWXYZ23456789'

const initialData: TeacherData = {
  classes: [
    { id: '6a', name: '6А', inviteCode: 'T4NY7HAB', studentIds: ['student-1', 'student-2'] },
    { id: '6b', name: '6Б', inviteCode: 'P8K3DJMQ', studentIds: ['student-3'] },
    { id: '6v', name: '6В', inviteCode: 'V6HB2NRT', studentIds: [] },
  ],
  students: [
    { id: 'student-1', name: 'Анна Соколова' },
    { id: 'student-2', name: 'Павел Волков' },
    { id: 'student-3', name: 'Ирина Морозова' },
  ],
  submissions: [
    {
      id: 'work-1',
      classId: '6a',
      studentId: 'student-1',
      title: 'Покупка абонемента',
      prompt:
        'Одно посещение бассейна стоит 280 рублей. Абонемент на восемь посещений стоит 1 920 рублей. ' +
        'Аня планирует сходить в бассейн восемь раз. Какой вариант выгоднее и сколько она сэкономит? Запишите расчёт.',
      answer:
        'Если платить за каждое посещение, получится 280 × 8 = 2 240 рублей. ' +
        'Абонемент дешевле на 2 240 − 1 920 = 320 рублей. Значит, выгоднее купить абонемент.',
      criteria: [
        {
          id: 'calculation',
          title: 'Расчёт стоимости',
          levels: ['Расчёта нет или он неверный.', 'Верно найдена стоимость восьми посещений: 2 240 ₽.'],
        },
        {
          id: 'conclusion',
          title: 'Вывод и экономия',
          levels: [
            'Вывод отсутствует или неверный.',
            'Верно выбран абонемент, но экономия не найдена.',
            'Верно выбран абонемент и рассчитана экономия: 320 ₽.',
          ],
        },
      ],
      grade: null,
    },
    {
      id: 'work-2',
      classId: '6a',
      studentId: 'student-2',
      title: 'Расход воды',
      prompt:
        'Из неисправного крана вытекает 3 литра воды за 15 минут. Сколько литров воды вытечет за один час? Объясните расчёт.',
      answer: 'За час вытечет 12 литров, потому что 60 минут — это четыре раза по 15 минут.',
      criteria: [
        {
          id: 'reasoning',
          title: 'Расчёт и объяснение',
          levels: [
            'Ответ неверный или отсутствует.',
            'Верный ответ без объяснения.',
            'Верный ответ (12 л) с объяснением, что за час проходит четыре периода по 15 минут.',
          ],
        },
      ],
      grade: { reasoning: 2 },
    },
    {
      id: 'work-3',
      classId: '6b',
      studentId: 'student-3',
      title: 'План школьного двора',
      prompt:
        'На плане школьного двора 1 сантиметр соответствует 4 метрам. ' +
        'Расстояние от входа до спортивной площадки на плане — 6 сантиметров. Найдите расстояние в метрах и объясните ответ.',
      answer: '24 метра. Каждый сантиметр означает 4 метра, поэтому умножаем 6 на 4.',
      criteria: [
        {
          id: 'reasoning',
          title: 'Расчёт по масштабу',
          levels: [
            'Ответ неверный или отсутствует.',
            'Правильное расстояние указано без объяснения.',
            'Правильное расстояние (24 м) объяснено с помощью масштаба.',
          ],
        },
      ],
      grade: null,
    },
  ],
}

export function loadDemoData(): TeacherData {
  try {
    const saved = localStorage.getItem(storageKey)
    if (saved) {
      const data = JSON.parse(saved) as TeacherData | null
      if (data && Array.isArray(data.classes) && Array.isArray(data.students) && Array.isArray(data.submissions)) {
        return data
      }
    }
  } catch {
    // A browser may block local storage or contain an invalid saved copy.
  }
  return structuredClone(initialData)
}

export function saveDemoData(data: TeacherData): void {
  localStorage.setItem(storageKey, JSON.stringify(data))
}

export function createInviteCode(classes: SchoolClass[]): string {
  let code: string
  do {
    const digits = crypto.getRandomValues(new Uint8Array(8))
    code = Array.from(digits, (digit) => inviteAlphabet[digit % inviteAlphabet.length]).join('')
  } while (classes.some((schoolClass) => schoolClass.inviteCode === code))
  return code
}
