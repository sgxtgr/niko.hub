import { createRouter, createWebHistory } from 'vue-router'
import LandingView from './views/LandingView.vue'
import LoginView from './views/LoginView.vue'
import StudentHomeView from './views/StudentHomeView.vue'
import StudentResultsView from './views/StudentResultsView.vue'
import SimulationInstructionView from './views/SimulationInstructionView.vue'
import SimulationQuestionnaireView from './views/SimulationQuestionnaireView.vue'
import TestView from './views/TestView.vue'
import TeacherHomeView from './views/TeacherHomeView.vue'
import TeacherClassView from './views/TeacherClassView.vue'
import TeacherCheckView from './views/TeacherCheckView.vue'
import AdminHomeView from './views/AdminHomeView.vue'
import TeacherPage from './teacher/TeacherPage.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'landing', component: LandingView },
    { path: '/login', name: 'login', component: LoginView },
    { path: '/student', name: 'student-home', component: StudentHomeView },
    { path: '/student/results', name: 'student-results', component: StudentResultsView },
    { path: '/simulation/instruction', name: 'simulation-instruction', component: SimulationInstructionView },
    { path: '/simulation/questionnaire', name: 'simulation-questionnaire', component: SimulationQuestionnaireView },
    { path: '/test', name: 'test', component: TestView },
    { path: '/teacher', name: 'teacher-home', component: TeacherHomeView },
    { path: '/teacher/class/:id', name: 'teacher-class', component: TeacherClassView },
    { path: '/teacher/check/:id', name: 'teacher-check', component: TeacherCheckView },
    { path: '/teacher/cabinet', name: 'teacher-cabinet', component: TeacherPage },
    { path: '/admin', name: 'admin-home', component: AdminHomeView }
  ]
})

export default router
