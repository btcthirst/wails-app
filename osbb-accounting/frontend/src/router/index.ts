import { createRouter, createWebHashHistory } from 'vue-router'
import Home from '../views/Home.vue'
import Settings from '../views/Settings.vue'
import About from '../views/About.vue'
import Import from '../views/Import.vue'

const routes = [
    {
        path: '/',
        name: 'Home',
        component: Home
    },
    {
        path: '/settings',
        name: 'Settings',
        component: Settings
    },
    {
        path: '/about',
        name: 'About',
        component: About
    },
    {
        path: '/import',
        name: 'Import',
        component: Import
    }
]

const router = createRouter({
    history: createWebHashHistory(),
    routes
})

export default router
