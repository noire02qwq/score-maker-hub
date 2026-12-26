import { createRouter, createWebHistory } from 'vue-router'
import DashboardView from '../views/DashboardView.vue'
import ManageView from '../views/ManageView.vue'
import SettingsView from '../views/SettingsView.vue'
import StudioView from '../views/StudioView.vue'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'dashboard', component: DashboardView, meta: { title: '主页看板' } },
    { path: '/studio', name: 'studio', component: StudioView, meta: { title: '制作工作台' } },
    { path: '/manage', name: 'manage', component: ManageView, meta: { title: '任务管理' } },
    { path: '/settings', name: 'settings', component: SettingsView, meta: { title: '系统设置' } },
  ],
})
