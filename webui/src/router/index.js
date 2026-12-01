import {createRouter, createWebHashHistory} from 'vue-router'
import LoginView from '../views/LoginView.vue'
import ChatView from '../views/ChatView.vue'
import ProfileView from '../views/ProfileView.vue'
import {getToken} from '../services/session.js'

const router = createRouter({
	history: createWebHashHistory(import.meta.env.BASE_URL),
	routes: [
		{path: '/login', component: LoginView},
		{path: '/', component: ChatView},
		{path: '/c/:id', component: ChatView},
		{path: '/profile', component: ProfileView},
	]
})

router.beforeEach((to) => {
	if (to.path !== '/login' && !getToken()) {
		return '/login'
	}
	if (to.path === '/login' && getToken()) {
		return '/'
	}
})

export default router
