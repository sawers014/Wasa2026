<script>
import Avatar from './components/Avatar.vue'
import ConversationList from './components/ConversationList.vue'
import NewChatModal from './components/NewChatModal.vue'
import NewGroupModal from './components/NewGroupModal.vue'
import Offcanvas from 'bootstrap/js/dist/offcanvas'
import {api} from './services/api.js'
import {clearSession, getToken, getName} from './services/session.js'

export default {
	components: {Avatar, ConversationList, NewChatModal, NewGroupModal},
	data() {
		return {
			theme: localStorage.getItem('theme') ||
				(window.matchMedia('(prefers-color-scheme: dark)').matches ? 'dark' : 'light'),
			self: {name: getName(), photoUrl: ''},
			newChatOpen: false,
			newGroupOpen: false,
		}
	},
	watch: {
		theme: {
			immediate: true,
			handler(value) {
				document.documentElement.setAttribute('data-bs-theme', value)
				localStorage.setItem('theme', value)
			},
		},
		'$route.path'(path) {
			if (path !== '/login') this.loadSelf()
			this.closeSidebar()
		},
	},
	mounted() {
		window.addEventListener('session-expired', this.onSessionExpired)
		window.addEventListener('profile-updated', this.loadSelf)
		this.loadSelf()
	},
	beforeUnmount() {
		window.removeEventListener('session-expired', this.onSessionExpired)
		window.removeEventListener('profile-updated', this.loadSelf)
	},
	methods: {
		toggleTheme() {
			this.theme = this.theme === 'dark' ? 'light' : 'dark'
		},
		// The sidebar is an offcanvas below md; close it after navigating to a chat.
		closeSidebar() {
			const sidebar = document.getElementById('sidebarMenu')
			Offcanvas.getInstance(sidebar)?.hide()
		},
		onSessionExpired() {
			if (this.$route.path !== '/login') {
				this.$router.push('/login')
			}
		},
		async loadSelf() {
			if (!getToken()) return
			try {
				const users = await api.searchUsers()
				const me = users.find((user) => user.identifier === getToken())
				if (me) {
					this.self = {name: me.name, photoUrl: me.photoUrl || ''}
				} else {
					this.self = {name: getName(), photoUrl: ''}
				}
			} catch {
				this.self = {name: getName(), photoUrl: ''}
			}
		},
		logout() {
			clearSession()
			this.$router.push('/login')
		},
		onCreated(conversation) {
			this.newChatOpen = false
			this.newGroupOpen = false
			this.$refs.conversationList?.load()
			this.$router.push(`/c/${conversation.id}`)
		},
	},
}
</script>

<template>
	<div v-if="$route.path === '/login'" class="login-shell">
		<RouterView/>
	</div>

	<div v-else class="app-body">
		<aside id="sidebarMenu" class="sidebar offcanvas-md offcanvas-start" tabindex="-1"
			aria-labelledby="sidebarMenuLabel">
			<div class="sidebar-inner">
				<div class="offcanvas-header border-bottom">
					<span id="sidebarMenuLabel" class="offcanvas-title fw-bold">
						<i class="bi bi-chat-dots-fill me-1 text-primary"></i> WASATextPlus
					</span>
					<button type="button" class="btn-close" data-bs-dismiss="offcanvas"
						data-bs-target="#sidebarMenu" aria-label="Close"></button>
				</div>

				<div class="sidebar-brand d-none d-md-flex">
					<i class="bi bi-chat-dots-fill text-primary"></i> WASATextPlus
				</div>

				<div class="user-card">
					<Avatar :name="self.name" :photo-url="self.photoUrl" :size="38"/>
					<RouterLink to="/profile" class="user-card-name text-decoration-none">
						{{ self.name }}
					</RouterLink>
					<button class="btn btn-sm btn-outline-secondary" type="button" title="Log out"
						@click="logout">
						<i class="bi bi-box-arrow-right"></i>
					</button>
				</div>

				<ConversationList ref="conversationList" class="flex-grow-1"
					@new-chat="newChatOpen = true" @new-group="newGroupOpen = true"/>
			</div>
		</aside>

		<div class="app-content d-flex flex-grow-1 flex-column">
			<header class="topbar sticky-top d-flex align-items-center gap-2 border-bottom bg-body px-3 px-md-4 py-2">
				<button class="btn btn-sm btn-outline-secondary d-md-none" type="button"
					data-bs-toggle="offcanvas" data-bs-target="#sidebarMenu" aria-controls="sidebarMenu"
					aria-label="Toggle navigation">
					<i class="bi bi-list"></i>
				</button>
				<span class="fw-semibold d-md-none">WASATextPlus</span>

				<div class="ms-auto">
					<button class="btn btn-sm btn-outline-secondary" type="button"
						:title="theme === 'dark' ? 'Switch to light mode' : 'Switch to dark mode'"
						@click="toggleTheme">
						<i :class="theme === 'dark' ? 'bi bi-sun' : 'bi bi-moon-stars'"></i>
					</button>
				</div>
			</header>

			<main class="flex-grow-1 chat-main">
				<RouterView/>
			</main>
		</div>

		<NewChatModal v-if="newChatOpen" @close="newChatOpen = false" @created="onCreated"/>
		<NewGroupModal v-if="newGroupOpen" @close="newGroupOpen = false" @created="onCreated"/>
	</div>
</template>

<style>
</style>
